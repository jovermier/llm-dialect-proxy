package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// Anthropic Request/Response structures
type AnthropicRequest struct {
	Model       string        `json:"model"`
	MaxTokens   int           `json:"max_tokens"`
	Messages    []AnthropicMessage `json:"messages"`
	Temperature *float64      `json:"temperature,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
}

type AnthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AnthropicResponse struct {
	ID      string           `json:"id"`
	Type    string           `json:"type"`
	Role    string           `json:"role"`
	Content []AnthropicContent `json:"content"`
	Model   string           `json:"model"`
	StopReason   string     `json:"stop_reason"`
	StopSequence *int       `json:"stop_sequence,omitempty"`
}

type AnthropicContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// OpenAI Request/Response structures
type OpenAIRequest struct {
	Model       string             `json:"model"`
	Messages    []OpenAIMessage    `json:"messages"`
	MaxTokens   int                `json:"max_tokens,omitempty"`
	Temperature *float64           `json:"temperature,omitempty"`
	Stream      bool              `json:"stream,omitempty"`
}

type OpenAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenAIResponse struct {
	ID      string           `json:"id"`
	Object  string           `json:"object"`
	Created int64            `json:"created"`
	Model   string           `json:"model"`
	Choices []OpenAIChoice   `json:"choices"`
	Usage   OpenAIUsage     `json:"usage"`
}

type OpenAIChoice struct {
	Index        int              `json:"index"`
	Message      OpenAIMessage    `json:"message"`
	FinishReason string          `json:"finish_reason"`
}

type OpenAIUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// Embedding Request/Response structures
type OpenAIEmbeddingRequest struct {
	Model string   `json:"model"`
	Input string   `json:"input"`
}

type OpenAIEmbeddingResponse struct {
	Object string      `json:"object"`
	Model  string      `json:"model"`
	Data   []Embedding `json:"data"`
	Usage  EmbedUsage  `json:"usage"`
}

type Embedding struct {
	Object    string    `json:"object"`
	Embedding []float64 `json:"embedding"`
	Index     int       `json:"index"`
}

type EmbedUsage struct {
	PromptTokens int `json:"prompt_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

type ModelsResponse struct {
	Object string `json:"object"`
	Data   []Model `json:"data"`
}

type Model struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

func main() {
	// Configuration
	defaultProvider := "openai"
	defaultOutputFormat := "anthropic" // Default response format
	port := "8080"
	if p := os.Getenv("PROXY_PORT"); p != "" {
		port = p
	}
	if f := os.Getenv("DEFAULT_OUTPUT_FORMAT"); f != "" {
		defaultOutputFormat = f
	}

	// Create mux
	mux := http.NewServeMux()

	// Health endpoints
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "healthy",
			"service": "llm-dialect-proxy",
			"version": "2.0.0",
			"features": []string{"format-translation", "anthropic-response"},
			"default_provider": defaultProvider,
		})
	})

	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		// Check upstream health
		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Get("https://llm-gateway.hahomelabs.com/health")
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"status":   "not ready",
				"error":    err.Error(),
				"upstream": "llm-gateway.hahomelabs.com",
			})
			return
		}
		defer resp.Body.Close()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":   "ready",
			"upstream": "llm-gateway.hahomelabs.com",
			"code":     resp.StatusCode,
		})
	})

	// Models endpoint - list available models with Anthropic names
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		// Return some standard Anthropic model names and map to actual provider models
		models := ModelsResponse{
			Object: "list",
			Data: []Model{
				{ID: "claude-3-opus-20240229", Object: "model", Created: 1234567890, OwnedBy: "anthropic"},
				{ID: "claude-3-sonnet-20240229", Object: "model", Created: 1234567890, OwnedBy: "anthropic"},
				{ID: "claude-3-haiku-20240307", Object: "model", Created: 1234567890, OwnedBy: "anthropic"},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(models)
	})

	// Messages endpoint - uses default output format
	mux.HandleFunc("/v1/messages", func(w http.ResponseWriter, r *http.Request) {
		handleMessages(w, r, defaultProvider, true, defaultOutputFormat)
	})

	// Chat completions endpoint - OpenAI format
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		handleMessages(w, r, defaultProvider, false, defaultOutputFormat)
	})

	// Embeddings endpoint
	mux.HandleFunc("/v1/embeddings", func(w http.ResponseWriter, r *http.Request) {
		handleEmbeddings(w, r, defaultProvider)
	})

	// Format-specific endpoints with URL slugs
	mux.HandleFunc("/anthropic/v1/messages", func(w http.ResponseWriter, r *http.Request) {
		handleMessages(w, r, defaultProvider, true, "anthropic")
	})
	mux.HandleFunc("/anthropic/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		handleMessages(w, r, defaultProvider, true, "anthropic")
	})

	mux.HandleFunc("/openai/v1/messages", func(w http.ResponseWriter, r *http.Request) {
		handleMessages(w, r, defaultProvider, true, "openai")
	})
	mux.HandleFunc("/openai/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		handleMessages(w, r, defaultProvider, false, "openai")
	})

	// Metrics endpoint for Prometheus
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		// Simple metrics
		fmt.Fprintf(w, "# HELP proxy_requests_total Total number of proxied requests\n")
		fmt.Fprintf(w, "# TYPE proxy_requests_total counter\n")
		fmt.Fprintf(w, "proxy_requests_total 0\n")
		fmt.Fprintf(w, "# HELP proxy_up_connection Current connection status to upstream\n")
		fmt.Fprintf(w, "# TYPE proxy_up_connection gauge\n")
		fmt.Fprintf(w, "proxy_up_connection 1\n")
		fmt.Fprintf(w, "# HELP proxy_default_output_format Default output format\n")
		fmt.Fprintf(w, "# TYPE proxy_default_output_format gauge\n")
		fmt.Fprintf(w, "proxy_default_output_format{format=\"%s\"} 1\n", defaultOutputFormat)
	})

	// Additional endpoints
	// Responses endpoint (OpenAI compatible)
	mux.HandleFunc("/v1/responses", func(w http.ResponseWriter, r *http.Request) {
		handleMessages(w, r, defaultProvider, false, defaultOutputFormat)
	})

	// Generic forward handler for non-translation endpoints
	handleGenericForward := func(w http.ResponseWriter, r *http.Request) {
		// Read request body
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read request body", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		forwardRequest(w, r, "https://llm-gateway.hahomelabs.com", body, "openai", true, "openai", "openai")
	}

	// Images endpoints
	mux.HandleFunc("/v1/images/generations", handleGenericForward)
	mux.HandleFunc("/v1/images/edits", handleGenericForward)

	// Audio endpoints
	mux.HandleFunc("/v1/audio/speech", handleGenericForward)
	mux.HandleFunc("/v1/audio/transcriptions", handleGenericForward)

	// A2A (Agent-to-Agent) endpoint
	mux.HandleFunc("/v1/a2a/message/send", handleGenericForward)

	// Universal handler for all other LLM endpoints
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" && (r.URL.Path == "/" || r.URL.Path == "") {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"message":  "LLM Dialect Proxy v2.0 - Translates all LLM API formats seamlessly",
				"features": []string{"format-translation", "anthropic-response", "url-slug-selection"},
				"endpoints": []string{
					"/v1/messages", "/v1/chat/completions", "/v1/responses",
					"/v1/embeddings", "/v1/models", "/health",
					"/v1/images/generations", "/v1/images/edits",
					"/v1/audio/speech", "/v1/audio/transcriptions",
					"/v1/a2a/message/send",
					"/anthropic/*", "/openai/*",
				},
				"default_provider": defaultProvider,
				"default_output_format": defaultOutputFormat,
			})
			return
		}

		// For unknown paths, try to handle as messages
		if r.Method == "POST" {
			handleMessages(w, r, defaultProvider, false, defaultOutputFormat)
		} else {
			http.NotFound(w, r)
		}
	})

	log.Printf("Starting LLM Dialect Proxy v2.0 on port %s", port)
	log.Printf("Default provider: %s", defaultProvider)
	log.Printf("All responses will be translated to Anthropic format")

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	log.Fatal(server.ListenAndServe())
}

func detectProvider(model string) string {
	// Check model name patterns to determine provider
	model = strings.ToLower(model)

	// Split by first slash to check for exact provider prefix
	parts := strings.SplitN(model, "/", 2)
	if len(parts) > 1 {
		prefix := parts[0]
		switch prefix {
		case "anthropic":
			return "anthropic"
		case "openai":
			return "openai"
		case "google":
			return "google"
		case "cohere":
			return "cohere"
		case "openrouter":
			// Check if openrouter model has google prefix
			if len(parts) > 1 {
				openrouterParts := strings.SplitN(parts[1], "/", 2)
				if len(openrouterParts) > 1 && openrouterParts[0] == "google" {
					return "google"
				}
			}
			return "openrouter"
		}
	}

	// Fallback to substring matching for model names without provider prefix
	if strings.Contains(model, "claude") || strings.Contains(model, "anthropic-") {
		return "anthropic"
	} else if strings.Contains(model, "gpt") || strings.Contains(model, "text-embedding-") {
		return "openai"
	} else if strings.Contains(model, "cohere") {
		return "cohere"
	}

	// Default fallback
	return "openai"
}

func handleMessages(w http.ResponseWriter, r *http.Request, defaultProvider string, isAnthropic bool, outputFormat string) {
	// Only accept POST requests
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Determine source format and target provider
	var requestFormat string
	if isAnthropic {
		requestFormat = "anthropic"
	} else {
		requestFormat = "openai"
	}

	// Parse the request based on format
	var targetProvider string
	var upstreamURL string
	var upstreamReq []byte

	if requestFormat == "anthropic" {
		var anthropicReq AnthropicRequest
		if err := json.Unmarshal(body, &anthropicReq); err != nil {
			http.Error(w, "Invalid Anthropic request format", http.StatusBadRequest)
			return
		}
		targetProvider = detectProvider(anthropicReq.Model)
		upstreamReq = body
	} else {
		var openaiReq OpenAIRequest
		if err := json.Unmarshal(body, &openaiReq); err != nil {
			http.Error(w, "Invalid OpenAI request format", http.StatusBadRequest)
			return
		}
		targetProvider = detectProvider(openaiReq.Model)
		upstreamReq = body
	}

	// Set upstream URL based on provider
	switch targetProvider {
	case "anthropic":
		upstreamURL = "https://api.anthropic.com/v1"
	case "openai":
		upstreamURL = "https://llm-gateway.hahomelabs.com"
	case "google":
		upstreamURL = "https://generativelanguage.googleapis.com/v1"
	case "cohere":
		upstreamURL = "https://api.cohere.ai/v1"
	default:
		upstreamURL = "https://llm-gateway.hahomelabs.com"
		targetProvider = defaultProvider
	}

	// If we're already targeting the right provider and in the right format, forward directly
	if requestFormat == providerToFormat(targetProvider) && requestFormat == outputFormat {
		// Direct forwarding - no translation needed
		forwardRequest(w, r, upstreamURL, upstreamReq, targetProvider, true, outputFormat, requestFormat)
		return
	}

	// Otherwise, translate the request
	var translatedReq []byte
	var translateErr error

	if requestFormat == "anthropic" && targetProvider == "openai" {
		translatedReq, translateErr = anthropicToOpenAI(body)
	} else if requestFormat == "openai" && targetProvider == "anthropic" {
		translatedReq, translateErr = openaiToAnthropic(body)
	} else {
		// Unsupported translation, just forward
		translatedReq = upstreamReq
	}

	if translateErr != nil {
		http.Error(w, fmt.Sprintf("Failed to translate request: %v", translateErr), http.StatusInternalServerError)
		return
	}

	// Forward the translated request
	forwardRequest(w, r, upstreamURL, translatedReq, targetProvider, false, outputFormat, requestFormat)
}

func handleEmbeddings(w http.ResponseWriter, r *http.Request, defaultProvider string) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	 defer r.Body.Close()

	var embeddingReq OpenAIEmbeddingRequest
	if err := json.Unmarshal(body, &embeddingReq); err != nil {
		http.Error(w, "Invalid embedding request format", http.StatusBadRequest)
		return
	}

	targetProvider := detectProvider(embeddingReq.Model)
	upstreamURL := "https://llm-gateway.hahomelabs.com"

	// Convert to provider format if needed
	var reqBody []byte = body
	if targetProvider == "anthropic" {
		// Translate OpenAI embedding to Anthropic format
		reqBody, err = openaiEmbeddingToAnthropic(body)
		if err != nil {
			http.Error(w, "Failed to translate embedding request", http.StatusInternalServerError)
			return
		}
	}

	forwardRequest(w, r, upstreamURL, reqBody, targetProvider, true, "openai", "openai")
}

func forwardRequest(w http.ResponseWriter, r *http.Request, upstreamURL string, reqBody []byte, targetProvider string, isEmbedding bool, outputFormat string, requestFormat string) {
	// Log the request
	log.Printf("Forwarding %s %s to %s (provider: %s)", r.Method, r.URL.Path, upstreamURL, targetProvider)

	// Strip format prefix from path if present
	path := r.URL.Path
	if strings.HasPrefix(path, "/anthropic/") {
		path = strings.TrimPrefix(path, "/anthropic")
	} else if strings.HasPrefix(path, "/openai/") {
		path = strings.TrimPrefix(path, "/openai")
	}

	// Create new request
	req, err := http.NewRequest(r.Method, upstreamURL+path, bytes.NewReader(reqBody))
	if err != nil {
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}

	// Copy headers
	for name, values := range r.Header {
		// Skip hop-by-hop headers
		if strings.ToLower(name) == "connection" ||
			strings.ToLower(name) == "keep-alive" ||
			strings.ToLower(name) == "proxy-authenticate" ||
			strings.ToLower(name) == "proxy-authorization" ||
			strings.ToLower(name) == "te" ||
			strings.ToLower(name) == "trailers" ||
			strings.ToLower(name) == "transfer-encoding" ||
			strings.ToLower(name) == "upgrade" {
			continue
		}
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}

	// Make the request
	client := &http.Client{
		Timeout: 60 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("Error forwarding request: %v", err)
		http.Error(w, fmt.Sprintf("Upstream error: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Check if streaming is requested
	var isStreaming bool
	if requestFormat == "anthropic" {
		var anthropicReq AnthropicRequest
		if err := json.Unmarshal(reqBody, &anthropicReq); err == nil {
			isStreaming = anthropicReq.Stream
		}
	} else if requestFormat == "openai" {
		var openaiReq OpenAIRequest
		if err := json.Unmarshal(reqBody, &openaiReq); err == nil {
			isStreaming = openaiReq.Stream
		}
	}

	// Handle streaming response
	if isStreaming {
		// For streaming requests, just pipe through directly for now
		// Translation of streaming responses is more complex and would require SSE parsing
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		// Copy response headers
		for name, values := range resp.Header {
			// Skip content-length as we're streaming
			if strings.ToLower(name) == "content-length" {
				continue
			}
			for _, value := range values {
				w.Header().Add(name, value)
			}
		}

		w.WriteHeader(resp.StatusCode)
		_, err = io.Copy(w, resp.Body)
		if err != nil {
			log.Printf("Error streaming response: %v", err)
		}
		return
	}

	// Read non-streaming response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error reading response: %v", err)
		http.Error(w, "Failed to read response", http.StatusInternalServerError)
		return
	}

	// Translate response if needed
	var finalResp []byte = respBody

	if !isEmbedding && resp.StatusCode == 200 && outputFormat == "anthropic" {
		// Try to parse as JSON to determine response format
		var openaiResp OpenAIResponse
		if err := json.Unmarshal(respBody, &openaiResp); err == nil {
			// It's an OpenAI response, convert to Anthropic
			finalResp, err = openaiToAnthropicResponse(respBody)
			if err != nil {
				log.Printf("Failed to translate response: %v", err)
				finalResp = respBody // Fallback to original
			}
		} else {
			// Already in correct format or unparseable, use as-is
			finalResp = respBody
		}
	} else if !isEmbedding && resp.StatusCode == 200 && outputFormat == "openai" {
		// Try to parse as JSON to determine response format
		var anthropicResp AnthropicResponse
		if err := json.Unmarshal(respBody, &anthropicResp); err == nil {
			// It's an Anthropic response, convert to OpenAI
			finalResp, err = anthropicToOpenAIResponse(respBody)
			if err != nil {
				log.Printf("Failed to translate response: %v", err)
				finalResp = respBody // Fallback to original
			}
		} else {
			// Already in correct format or unparseable, use as-is
			finalResp = respBody
		}
	}

	// Copy response headers
	for name, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}

	// Copy status code
	w.WriteHeader(resp.StatusCode)

	// Copy response body
	_, err = w.Write(finalResp)
	if err != nil {
		log.Printf("Error writing response: %v", err)
	}

	log.Printf("Response: %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
}

func providerToFormat(provider string) string {
	switch provider {
	case "anthropic":
		return "anthropic"
	case "openai", "google", "cohere":
		return "openai"
	default:
		return "openai"
	}
}

func anthropicToOpenAI(anthropicBody []byte) ([]byte, error) {
	var anthropicReq AnthropicRequest
	if err := json.Unmarshal(anthropicBody, &anthropicReq); err != nil {
		return nil, err
	}

	// Convert to OpenAI format
	openaiReq := OpenAIRequest{
		Model:       anthropicReq.Model,
		MaxTokens:   anthropicReq.MaxTokens,
		Temperature: anthropicReq.Temperature,
		Stream:      anthropicReq.Stream,
		Messages:    make([]OpenAIMessage, len(anthropicReq.Messages)),
	}

	for i, msg := range anthropicReq.Messages {
		openaiReq.Messages[i] = OpenAIMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	return json.Marshal(openaiReq)
}

func openaiToAnthropic(openaiBody []byte) ([]byte, error) {
	var openaiReq OpenAIRequest
	if err := json.Unmarshal(openaiBody, &openaiReq); err != nil {
		return nil, err
	}

	// Convert to Anthropic format
	anthropicReq := AnthropicRequest{
		Model:       openaiReq.Model,
		MaxTokens:   openaiReq.MaxTokens,
		Temperature: openaiReq.Temperature,
	Stream:      openaiReq.Stream,
		Messages:    make([]AnthropicMessage, len(openaiReq.Messages)),
	}

	for i, msg := range openaiReq.Messages {
		anthropicReq.Messages[i] = AnthropicMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	return json.Marshal(anthropicReq)
}

func openaiToAnthropicResponse(openaiBody []byte) ([]byte, error) {
	var openaiResp OpenAIResponse
	if err := json.Unmarshal(openaiBody, &openaiResp); err != nil {
		return nil, err
	}

	if len(openaiResp.Choices) == 0 {
		return openaiBody, nil
	}

	// Convert OpenAI response to Anthropic format
	choice := openaiResp.Choices[0]
	anthropicResp := AnthropicResponse{
		ID:      openaiResp.ID,
		Type:    "message",
		Role:    "assistant",
		Model:   openaiResp.Model,
		Content: []AnthropicContent{
			{
				Type: "text",
				Text: choice.Message.Content,
			},
		},
	}

	if choice.FinishReason != "" {
		anthropicResp.StopReason = "end_turn"
	}

	return json.Marshal(anthropicResp)
}

func anthropicToOpenAIResponse(anthropicBody []byte) ([]byte, error) {
	var anthropicResp AnthropicResponse
	if err := json.Unmarshal(anthropicBody, &anthropicResp); err != nil {
		return nil, err
	}

	// Extract content text
	var contentText string
	if len(anthropicResp.Content) > 0 {
		contentText = anthropicResp.Content[0].Text
	}

	// Convert Anthropic response to OpenAI format
	openaiResp := OpenAIResponse{
		ID:      anthropicResp.ID,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   anthropicResp.Model,
		Choices: []OpenAIChoice{
			{
				Index: 0,
				Message: OpenAIMessage{
					Role:    anthropicResp.Role,
					Content: contentText,
				},
				FinishReason: anthropicResp.StopReason,
			},
		},
	}

	return json.Marshal(openaiResp)
}

func openaiEmbeddingToAnthropic(embeddingBody []byte) ([]byte, error) {
	// For now, just return the body as-is since embedding format conversion is complex
	// In a real implementation, you'd need to handle the specific embedding format differences
	return embeddingBody, nil
}