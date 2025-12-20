package proxy

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/llm-dialect-proxy/internal/client"
	"github.com/llm-dialect-proxy/internal/config"
)

// handleMessages handles message completion requests (chat completions, completions, etc.)
func (s *Server) handleMessages(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read request body
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		s.logger.Printf("Failed to read request body: %v", err)
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Extract model name to determine routing
	model, err := s.extractModelFromBody(bodyBytes)
	if err != nil || model == "" {
		// Try to extract from messages array
		model = s.extractModelFromMessages(bodyBytes)
		if model == "" {
			s.logger.Printf("Failed to extract model from request: %v", err)
			http.Error(w, "Model not specified in request", http.StatusBadRequest)
			return
		}
	}

	// Find matching route
	route, err := s.findRoute(model)
	if err != nil {
		s.logger.Printf("No route found for model %s: %v", model, err)
		http.Error(w, fmt.Sprintf("No route found for model: %s", model), http.StatusNotFound)
		return
	}

	s.logger.Printf("Routing model %s to %s (format: %s -> %s)",
		model, route.DestinationURL, route.DownstreamFormat, route.UpstreamFormat)

	// Detect incoming format
	incomingFormat := s.detectFormatFromHeaders(r)
	if route.DownstreamFormat != "auto" {
		incomingFormat = route.DownstreamFormat
	}

	// Parse incoming request
	s.logger.Printf("Parsing request: incomingFormat=%s, destination=%s, upstreamFormat=%s", incomingFormat, route.DestinationURL, route.UpstreamFormat)
	request, err := s.parseIncomingRequest(bodyBytes, incomingFormat, route.DestinationURL)
	if err != nil {
		s.logger.Printf("Failed to parse incoming request: %v", err)
		http.Error(w, fmt.Sprintf("Failed to parse request: %v", err), http.StatusBadRequest)
		return
	}

	// Convert to upstream format if needed
	upstreamReq, err := s.convertToUpstreamFormat(
		request,
		incomingFormat,
		route.UpstreamFormat,
	)
	if err != nil {
		s.logger.Printf("Failed to convert request format: %v", err)
		http.Error(w, fmt.Sprintf("Failed to convert request: %v", err), http.StatusBadRequest)
		return
	}

	// Convert upstream request to JSON
	upstreamBody, err := json.Marshal(upstreamReq)
	if err != nil {
		s.logger.Printf("Failed to marshal upstream request: %v", err)
		http.Error(w, "Failed to process request", http.StatusInternalServerError)
		return
	}

	// Update model name based on mapping
	if route.ModelMapping != "{model}" {
		var upstreamMap map[string]interface{}
		if err := json.Unmarshal(upstreamBody, &upstreamMap); err == nil {
			if modelField, ok := upstreamMap["model"]; ok {
				if modelStr, ok := modelField.(string); ok {
					transformedModel := s.transformModel(modelStr, route.ModelMapping, route)
					upstreamMap["model"] = transformedModel
					upstreamBody, _ = json.Marshal(upstreamMap)
					s.logger.Printf("Transformed model: %s -> %s", modelStr, transformedModel)
				}
			}
		}
	}

	// Get provider client
	providerClient, exists := s.clients[route.DestinationURL]
	if !exists {
		s.logger.Printf("No client found for destination: %s", route.DestinationURL)
		http.Error(w, "Provider not available", http.StatusServiceUnavailable)
		return
	}

	// Prepare headers for upstream request
	upstreamHeaders := make(map[string]string)
	if incomingKey := r.Header.Get("Authorization"); incomingKey != "" {
		resolvedKey := s.resolveAPIKey(route, incomingKey)
		if resolvedKey != "" {
			upstreamHeaders["Authorization"] = resolvedKey
		}
	}

	// Determine if this is a streaming request
	isStreaming := false
	if reqMap, ok := upstreamReq.(map[string]interface{}); ok {
		if stream, ok := reqMap["stream"].(bool); ok {
			isStreaming = stream
		}
	}

	if isStreaming {
		s.handleStreamingRequest(w, r, providerClient, upstreamBody, upstreamHeaders, route)
	} else {
		s.handleNonStreamingRequest(w, r, providerClient, upstreamBody, upstreamHeaders, route)
	}
}

// handleStreamingRequest handles streaming completion requests
func (s *Server) handleStreamingRequest(
	w http.ResponseWriter,
	r *http.Request,
	providerClient *client.ProviderClient,
	body []byte,
	headers map[string]string,
	route *config.RouteConfig,
) {
	// Set streaming headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Flush headers to client
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}

	// Send streaming request to provider
	reader, err := providerClient.SendStreamRequest(r.Context(), "chat/completions", body, headers)
	if err != nil {
		s.logger.Printf("Failed to send streaming request: %v", err)
		fmt.Fprintf(w, "data: {\"error\": \"Failed to connect to provider\"}\n\n")
		return
	}
	defer reader.Close()

	// Stream response back to client
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()

		// Convert chunk format if needed
		if route.UpstreamFormat != route.DownstreamFormat {
			if strings.HasPrefix(line, "data: ") && line != "data: [DONE]" {
				chunkData := strings.TrimPrefix(line, "data: ")
				convertedChunk, err := s.converter.ConvertStreamChunk(
					[]byte(chunkData),
					route.UpstreamFormat,
					route.DownstreamFormat,
				)
				if err != nil {
					s.logger.Printf("Failed to convert stream chunk: %v", err)
					continue
				}
				line = "data: " + string(convertedChunk)
			}
		}

		// Send line to client
		fmt.Fprint(w, line+"\n")

		// Flush immediately
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}

	// Send final [DONE] marker
	fmt.Fprint(w, "data: [DONE]\n\n")
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}
}

// handleNonStreamingRequest handles non-streaming completion requests
func (s *Server) handleNonStreamingRequest(
	w http.ResponseWriter,
	r *http.Request,
	providerClient *client.ProviderClient,
	body []byte,
	headers map[string]string,
	route *config.RouteConfig,
) {
	// Send request to provider
	resp, err := providerClient.SendRequest(r.Context(), "chat/completions", body, headers)
	if err != nil {
		s.logger.Printf("Failed to send request: %v", err)
		http.Error(w, fmt.Sprintf("Provider error: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Read response body
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		s.logger.Printf("Failed to read response body: %v", err)
		http.Error(w, "Failed to read response", http.StatusInternalServerError)
		return
	}

	// Parse the response based on upstream format
	var upstreamResponse interface{}
	if err := json.Unmarshal(responseBody, &upstreamResponse); err != nil {
		s.logger.Printf("Failed to parse upstream response: %v", err)
		// If parsing fails, just return the raw response
		s.formatResponse(w, json.RawMessage(responseBody), resp.StatusCode)
		return
	}

	
	// Convert response to downstream format if needed
	var finalResponse interface{}
	if route.UpstreamFormat != route.DownstreamFormat {
		convertedResp, err := s.convertFromUpstreamFormat(
			upstreamResponse,
			route.UpstreamFormat,
			route.DownstreamFormat,
		)
		if err != nil {
			s.logger.Printf("Failed to convert response format: %v", err)
			// If conversion fails, return original response
			finalResponse = upstreamResponse
		} else {
			finalResponse = convertedResp
		}
	} else {
		finalResponse = upstreamResponse
	}

	// Send response to client
	s.formatResponse(w, finalResponse, resp.StatusCode)
}

// handleModels handles model list requests
func (s *Server) handleModels(w http.ResponseWriter, r *http.Request) {
	// Only accept GET requests
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Create a generic models response that works for most providers
	modelsResponse := map[string]interface{}{
		"object": "list",
		"data": []map[string]interface{}{
			{
				"id":      "*",
				"object":  "model",
				"created": 1234567890,
				"owned_by": "proxy",
			},
		},
	}

	// Add common model patterns based on configured routes
	for _, route := range s.config.Routes {
		if route.ModelPattern != "*" {
			modelsResponse["data"] = append(modelsResponse["data"].([]map[string]interface{}), map[string]interface{}{
				"id":      route.ModelPattern,
				"object":  "model",
				"created": 1234567890,
				"owned_by": "proxy",
			})
		}
	}

	s.formatResponse(w, modelsResponse, http.StatusOK)
}

// handleHealth handles health check requests
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	// Simple health check - always return OK if server is running
	healthResponse := map[string]interface{}{
		"status":    "healthy",
		"timestamp": fmt.Sprintf("%d", 0), // Use actual timestamp
		"version":   "1.0.0",
	}

	s.formatResponse(w, healthResponse, http.StatusOK)
}

// handleReady handles readiness check requests
func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	// Check if all provider clients are ready
	allReady := true
	healthStatus := make(map[string]string)

	for destination, client := range s.clients {
		if err := client.HealthCheck(r.Context()); err != nil {
			allReady = false
			healthStatus[destination] = "unhealthy: " + err.Error()
		} else {
			healthStatus[destination] = "healthy"
		}
	}

	readyResponse := map[string]interface{}{
		"ready":   allReady,
		"clients": healthStatus,
	}

	statusCode := http.StatusOK
	if !allReady {
		statusCode = http.StatusServiceUnavailable
	}

	s.formatResponse(w, readyResponse, statusCode)
}

// Helper function to extract value from nested map
func getNestedValue(m map[string]interface{}, keys ...string) interface{} {
	current := m
	for _, key := range keys {
		if value, ok := current[key]; ok {
			if nextMap, ok := value.(map[string]interface{}); ok {
				current = nextMap
			} else {
				return value
			}
		} else {
			return nil
		}
	}
	return current
}

// Helper function to detect if response contains streaming format
func isStreamingResponse(responseBody []byte) bool {
	responseStr := string(responseBody)
	return strings.Contains(responseStr, "data: ") ||
		   strings.Contains(responseStr, "\"stream\":true") ||
		   strings.Contains(responseStr, "\"finish_reason\"")
}