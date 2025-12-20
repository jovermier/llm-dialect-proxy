package converter

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"github.com/llm-dialect-proxy/internal/cache"
)

// GeminiConverter handles Google Gemini API format
type GeminiConverter struct {
	*BaseConverter
	tsCache cache.ThoughtSignatureCache // Optional cache for thought_signatures
}

// GeminiRequest represents a Gemini API request
type GeminiRequest struct {
	Contents         []GeminiContent        `json:"contents"`
	GenerationConfig GeminiGenerationConfig `json:"generationConfig,omitempty"`
	Tools            []GeminiTool           `json:"tools,omitempty"`
	ToolConfig       GeminiToolConfig       `json:"toolConfig,omitempty"`
	SafetySettings   []GeminiSafetySetting  `json:"safetySettings,omitempty"`
	SystemInstruction *GeminiContent        `json:"systemInstruction,omitempty"`
}

// GeminiContent represents content in Gemini format
type GeminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []GeminiPart `json:"parts"`
}

// GeminiPart represents a part of content
type GeminiPart struct {
	Text            string                 `json:"text,omitempty"`
	FunctionCall    map[string]interface{} `json:"functionCall,omitempty"`
	FunctionResponse map[string]interface{} `json:"functionResponse,omitempty"`
	InlineData      map[string]interface{} `json:"inlineData,omitempty"`
}

// GeminiGenerationConfig represents generation configuration
type GeminiGenerationConfig struct {
	Temperature     *float64 `json:"temperature,omitempty"`
	TopP            *float64 `json:"topP,omitempty"`
	TopK            *int     `json:"topK,omitempty"`
	MaxOutputTokens *int     `json:"maxOutputTokens,omitempty"`
	StopSequences   []string `json:"stopSequences,omitempty"`
}

// GeminiTool represents a tool definition
type GeminiTool struct {
	FunctionDeclarations []GeminiFunctionDeclaration `json:"functionDeclarations"`
}

// GeminiFunctionDeclaration represents a function declaration
type GeminiFunctionDeclaration struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
}

// GeminiToolConfig represents tool configuration
type GeminiToolConfig struct {
	FunctionCallingConfig GeminiFunctionCallingConfig `json:"functionCallingConfig,omitempty"`
}

// GeminiFunctionCallingConfig represents function calling configuration
type GeminiFunctionCallingConfig struct {
	Mode                string   `json:"mode,omitempty"`
	AllowedFunctionNames []string `json:"allowedFunctionNames,omitempty"`
}

// GeminiSafetySetting represents a safety setting
type GeminiSafetySetting struct {
	Category  string `json:"category"`
	Threshold string `json:"threshold"`
}

// GeminiResponse represents a Gemini API response
type GeminiResponse struct {
	Candidates         []GeminiCandidate `json:"candidates"`
	PromptFeedback     *GeminiPromptFeedback `json:"promptFeedback,omitempty"`
	UsageMetadata      *GeminiUsageMetadata `json:"usageMetadata,omitempty"`
	ModelVersion       string `json:"modelVersion,omitempty"`
}

// GeminiCandidate represents a response candidate
type GeminiCandidate struct {
	Content   GeminiContent            `json:"content"`
	FinishReason string                `json:"finishReason,omitempty"`
	Index     int                     `json:"index"`
	SafetyRatings []GeminiSafetyRating `json:"safetyRatings,omitempty"`
}

// GeminiSafetyRating represents a safety rating
type GeminiSafetyRating struct {
	Category    string `json:"category"`
	Probability string `json:"probability"`
	Blocked     bool   `json:"blocked,omitempty"`
}

// GeminiPromptFeedback represents prompt feedback
type GeminiPromptFeedback struct {
	BlockReason   string               `json:"blockReason,omitempty"`
	SafetyRatings []GeminiSafetyRating `json:"safetyRatings,omitempty"`
}

// GeminiUsageMetadata represents usage metadata
type GeminiUsageMetadata struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}

// NewGeminiConverter creates a new Gemini format converter
func NewGeminiConverter() *GeminiConverter {
	return &GeminiConverter{
		BaseConverter: NewBaseConverter(),
	}
}


// ParseRequest parses a raw request body into a Gemini request structure
func (c *GeminiConverter) ParseRequest(body []byte) (interface{}, error) {
	var req GeminiRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, fmt.Errorf("failed to parse Gemini request: %w", err)
	}
	return req, nil
}

// ConvertRequest converts a request to Gemini format
func (c *GeminiConverter) ConvertRequest(req interface{}, targetFormat string) (interface{}, error) {
	// If the request is already in Gemini format, return as-is
	if geminiReq, ok := req.(GeminiRequest); ok {
		return geminiReq, nil
	}

	// Convert from other formats to Gemini
	switch targetFormat {
	case "openai":
		return c.convertFromOpenAI(req)
	case "anthropic":
		return c.convertFromAnthropic(req)
	case "cohere":
		return c.convertFromCohere(req)
	default:
		return nil, fmt.Errorf("conversion to Gemini from %s not implemented", targetFormat)
	}
}

// ConvertResponse converts a response from Gemini format to another format
func (c *GeminiConverter) ConvertResponse(resp interface{}, sourceFormat, targetFormat string) (interface{}, error) {
	// If response is already in the target format, return as-is
	if targetFormat == "gemini" {
		return resp, nil
	}

	// Convert from Gemini to other formats
	switch targetFormat {
	case "openai":
		return c.convertToOpenAI(resp)
	case "anthropic":
		return c.convertToAnthropic(resp)
	case "cohere":
		return c.convertToCohere(resp)
	default:
		return nil, fmt.Errorf("conversion from Gemini to %s not implemented", targetFormat)
	}
}

// ConvertStreamChunk converts streaming chunks between formats
func (c *GeminiConverter) ConvertStreamChunk(chunk []byte, sourceFormat, targetFormat string) ([]byte, error) {
	if sourceFormat == targetFormat {
		return chunk, nil
	}

	// Parse Gemini streaming event
	var event map[string]interface{}
	if err := json.Unmarshal(chunk, &event); err != nil {
		return nil, err
	}

	// Convert to target format
	switch targetFormat {
	case "openai":
		convertedEvent := c.convertStreamEventToOpenAI(event)
		return json.Marshal(convertedEvent)
	case "anthropic":
		convertedEvent := c.convertStreamEventToAnthropic(event)
		return json.Marshal(convertedEvent)
	default:
		return chunk, nil
	}
}

// DetectFormat attempts to detect if the request is in Gemini format
func (c *GeminiConverter) DetectFormat(body []byte) (string, error) {
	var req map[string]interface{}
	if err := json.Unmarshal(body, &req); err != nil {
		return "", err
	}

	// Check for Gemini-specific fields
	if _, ok := req["contents"]; ok {
		return "gemini", nil
	}

	return "", fmt.Errorf("not a Gemini format request")
}

// Helper methods for format conversions

func (c *GeminiConverter) convertFromOpenAI(req interface{}) (GeminiRequest, error) {
	// Implementation for converting OpenAI format to Gemini
	openaiReq, ok := req.(OpenAIRequest)
	if !ok {
		return GeminiRequest{}, fmt.Errorf("invalid OpenAI request format")
	}

	geminiReq := GeminiRequest{
		Contents:         []GeminiContent{},
		GenerationConfig: GeminiGenerationConfig{},
	}

	// Copy generation config
	geminiReq.GenerationConfig.Temperature = openaiReq.Temperature
	geminiReq.GenerationConfig.TopP = openaiReq.TopP

	if openaiReq.MaxTokens != nil {
		geminiReq.GenerationConfig.MaxOutputTokens = openaiReq.MaxTokens
	}

	// Convert stop sequences
	if stop, ok := openaiReq.Stop.([]string); ok {
		geminiReq.GenerationConfig.StopSequences = stop
	} else if stop, ok := openaiReq.Stop.(string); ok {
		geminiReq.GenerationConfig.StopSequences = []string{stop}
	}

	// Convert messages
	for _, msg := range openaiReq.Messages {
		role := "user"
		if msg.Role == "assistant" {
			role = "model"
		}

		var parts []GeminiPart

		// Handle text content
		if msg.Content != nil && msg.Content != "" {
			if contentStr, ok := msg.Content.(string); ok {
				parts = append(parts, GeminiPart{
					Text: contentStr,
				})
			}
		}

		// Handle tool calls (assistant messages with function calls)
		if len(msg.ToolCalls) > 0 {
			for _, toolCall := range msg.ToolCalls {
				// Parse arguments JSON string to map
				var argsMap map[string]interface{}
				if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &argsMap); err != nil {
					argsMap = map[string]interface{}{}
				}

				functionCall := map[string]interface{}{
					"name": toolCall.Function.Name,
					"args": argsMap,
				}

				// Check if args already has a thought_signature
				if ts, exists := argsMap["thought_signature"]; exists {
					if tsStr, ok := ts.(string); ok {
						functionCall["thought_signature"] = tsStr
					}
				} else if c.tsCache != nil {
					// Try to get thought_signature from cache
					cacheKey := c.tsCache.GenerateKey("google", toolCall.Function.Name, argsMap)
					if cachedTS, found := c.tsCache.Get(cacheKey); found {
						functionCall["thought_signature"] = cachedTS
					} else {
						// Generate new thought_signature and cache it
						ts := c.generateThoughtSignature(toolCall.Function.Name, argsMap)
						functionCall["thought_signature"] = ts
						c.tsCache.Store(cacheKey, ts)
					}
				} else {
					// Generate new thought_signature without caching
					functionCall["thought_signature"] = c.generateThoughtSignature(toolCall.Function.Name, argsMap)
				}

				parts = append(parts, GeminiPart{
					FunctionCall: functionCall,
				})
			}
		}

		// Handle tool responses (function results)
		if msg.ToolCallID != "" {
			parts = append(parts, GeminiPart{
				FunctionResponse: map[string]interface{}{
					"name": msg.ToolCallID,
					"response": map[string]interface{}{
						"result": msg.Content,
					},
				},
			})
		}

		content := GeminiContent{
			Role:  role,
			Parts: parts,
		}

		geminiReq.Contents = append(geminiReq.Contents, content)
	}

	// Convert tools
	if len(openaiReq.Tools) > 0 {
		var toolDecls []GeminiFunctionDeclaration
		for _, tool := range openaiReq.Tools {
			decl := GeminiFunctionDeclaration{
				Name:        tool.Function.Name,
				Description: tool.Function.Description,
				Parameters:  tool.Function.Parameters,
			}
			toolDecls = append(toolDecls, decl)
		}

		geminiReq.Tools = []GeminiTool{
			{
				FunctionDeclarations: toolDecls,
			},
		}
	}

	return geminiReq, nil
}

func (c *GeminiConverter) convertFromAnthropic(req interface{}) (GeminiRequest, error) {
	// Implementation for converting Anthropic format to Gemini
	anthropicReq, ok := req.(AnthropicRequest)
	if !ok {
		return GeminiRequest{}, fmt.Errorf("invalid Anthropic request format")
	}

	geminiReq := GeminiRequest{
		Contents:         []GeminiContent{},
		GenerationConfig: GeminiGenerationConfig{},
	}

	// Copy generation config
	geminiReq.GenerationConfig.Temperature = anthropicReq.Temperature
	geminiReq.GenerationConfig.TopP = anthropicReq.TopP
	geminiReq.GenerationConfig.TopK = anthropicReq.TopK

	// Convert max tokens
	if anthropicReq.MaxTokens > 0 {
		geminiReq.GenerationConfig.MaxOutputTokens = &anthropicReq.MaxTokens
	}

	// Convert stop sequences
	geminiReq.GenerationConfig.StopSequences = anthropicReq.StopSequences

	// Convert messages
	for _, msg := range anthropicReq.Messages {
		role := "user"
		if msg.Role == "assistant" {
			role = "model"
		}

		var parts []GeminiPart
		if contentStr, ok := msg.Content.(string); ok {
			parts = append(parts, GeminiPart{
				Text: contentStr,
			})
		} else if contentList, ok := msg.Content.([]interface{}); ok {
			for _, content := range contentList {
				if contentMap, ok := content.(map[string]interface{}); ok {
					if contentType, ok := contentMap["type"].(string); ok {
						switch contentType {
						case "text":
							if text, ok := contentMap["text"].(string); ok {
								parts = append(parts, GeminiPart{
									Text: text,
								})
							}
						case "tool_use":
							if _, ok := contentMap["id"].(string); ok {
								if name, ok := contentMap["name"].(string); ok {
									if input, ok := contentMap["input"].(map[string]interface{}); ok {
										// Add thought_signature for OpenRouter Gemini function calls
										functionCall := map[string]interface{}{
											"name": name,
											"args": input,
										}

										// Check if there's already a thought_signature in the original content
										if ts, exists := contentMap["thought_signature"]; exists {
											if tsStr, ok := ts.(string); ok {
												functionCall["thought_signature"] = tsStr
											}
										} else if c.tsCache != nil {
											// Try to get thought_signature from cache
											cacheKey := c.tsCache.GenerateKey("google", name, input)
											if cachedTS, found := c.tsCache.Get(cacheKey); found {
												functionCall["thought_signature"] = cachedTS
											} else {
												// Generate new thought_signature and cache it
												ts := c.generateThoughtSignature(name, input)
												functionCall["thought_signature"] = ts
												c.tsCache.Store(cacheKey, ts)
											}
										} else {
											// Generate new thought_signature without caching
											functionCall["thought_signature"] = c.generateThoughtSignature(name, input)
										}

										parts = append(parts, GeminiPart{
											FunctionCall: functionCall,
										})
									}
								}
							}
						case "tool_result":
							if toolResult, ok := contentMap["tool_use_id"].(string); ok {
								if result, ok := contentMap["content"].(string); ok {
									parts = append(parts, GeminiPart{
										FunctionResponse: map[string]interface{}{
											"name": toolResult,
											"response": map[string]interface{}{
												"result": result,
											},
										},
									})
								}
							}
						}
					}
				}
			}
		}

		content := GeminiContent{
			Role:  role,
			Parts: parts,
		}

		geminiReq.Contents = append(geminiReq.Contents, content)
	}

	// Convert tools
	if len(anthropicReq.Tools) > 0 {
		var toolDecls []GeminiFunctionDeclaration
		for _, tool := range anthropicReq.Tools {
			decl := GeminiFunctionDeclaration{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  tool.InputSchema,
			}
			toolDecls = append(toolDecls, decl)
		}

		geminiReq.Tools = []GeminiTool{
			{
				FunctionDeclarations: toolDecls,
			},
		}
	}

	return geminiReq, nil
}

func (c *GeminiConverter) convertFromCohere(req interface{}) (GeminiRequest, error) {
	// Implementation for converting Cohere format to Gemini
	return GeminiRequest{}, fmt.Errorf("Cohere to Gemini conversion not yet implemented")
}

func (c *GeminiConverter) convertToOpenAI(resp interface{}) (interface{}, error) {
	// Implementation for converting Gemini response to OpenAI format
	geminiResp, ok := resp.(GeminiResponse)
	if !ok {
		return nil, fmt.Errorf("invalid Gemini response format")
	}

	if len(geminiResp.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates in Gemini response")
	}

	candidate := geminiResp.Candidates[0]

	// Extract content and handle function calls
	var content strings.Builder
	var toolCalls []OpenAIToolCall

	for _, part := range candidate.Content.Parts {
		if part.Text != "" {
			content.WriteString(part.Text)
		}
		if part.FunctionCall != nil {
			// Extract function call details
			name, _ := part.FunctionCall["name"].(string)
			args, _ := part.FunctionCall["args"].(map[string]interface{})

			// Convert args back to JSON string
			argsStr, _ := json.Marshal(args)

			// Check for thought_signature and cache it if cache is available
			if c.tsCache != nil {
				if ts, exists := part.FunctionCall["thought_signature"]; exists {
					if tsStr, ok := ts.(string); ok {
						cacheKey := c.tsCache.GenerateKey("google", name, args)
						c.tsCache.Store(cacheKey, tsStr)
					}
				}
			}

			toolCall := OpenAIToolCall{
				ID:   fmt.Sprintf("call_%s", name),
				Type: "function",
				Function: OpenAIToolCallFunc{
					Name:      name,
					Arguments: string(argsStr),
				},
			}
			toolCalls = append(toolCalls, toolCall)
		}
	}

	// Convert finish reason
	finishReason := "stop"
	switch candidate.FinishReason {
	case "MAX_TOKENS":
		finishReason = "length"
	case "STOP":
		finishReason = "stop"
	case "RECITATION":
		finishReason = "content_filter"
	case "OTHER":
		finishReason = "stop"
	case "SAFETY":
		finishReason = "content_filter"
	}

	var promptTokens, completionTokens int
	if geminiResp.UsageMetadata != nil {
		promptTokens = geminiResp.UsageMetadata.PromptTokenCount
		completionTokens = geminiResp.UsageMetadata.CandidatesTokenCount
	}

	message := OpenAIMessage{
		Role:       "assistant",
		Content:    content.String(),
		ToolCalls:  toolCalls,
	}

	openaiResp := OpenAIResponse{
		ID:      "gemini-" + geminiResp.ModelVersion,
		Object:  "chat.completion",
		Created: 0, // Gemini doesn't provide timestamp
		Model:   geminiResp.ModelVersion,
		Choices: []OpenAIChoice{
			{
				Index:        0,
				Message:     message,
				FinishReason: &finishReason,
			},
		},
		Usage: OpenAIUsage{
			PromptTokens:     promptTokens,
			CompletionTokens: completionTokens,
			TotalTokens:      promptTokens + completionTokens,
		},
	}

	return openaiResp, nil
}

func (c *GeminiConverter) convertToAnthropic(resp interface{}) (interface{}, error) {
	// Implementation for converting Gemini response to Anthropic format
	geminiResp, ok := resp.(GeminiResponse)
	if !ok {
		return nil, fmt.Errorf("invalid Gemini response format")
	}

	if len(geminiResp.Candidates) == 0 {
		return nil, fmt.Errorf("no candidates in Gemini response")
	}

	candidate := geminiResp.Candidates[0]

	// Extract text from parts
	var content strings.Builder
	for _, part := range candidate.Content.Parts {
		if part.Text != "" {
			content.WriteString(part.Text)
		}
	}

	// Convert finish reason
	stopReason := "end_turn"
	switch candidate.FinishReason {
	case "MAX_TOKENS":
		stopReason = "max_tokens"
	case "STOP":
		stopReason = "end_turn"
	case "RECITATION":
		stopReason = "stop_sequence"
	case "OTHER":
		stopReason = "end_turn"
	case "SAFETY":
		stopReason = "stop_sequence"
	}

	var inputTokens, outputTokens int
	if geminiResp.UsageMetadata != nil {
		inputTokens = geminiResp.UsageMetadata.PromptTokenCount
		outputTokens = geminiResp.UsageMetadata.CandidatesTokenCount
	}

	anthropicResp := AnthropicResponse{
		ID:      "gemini-" + geminiResp.ModelVersion,
		Type:    "message",
		Role:    "assistant",
		Content: []AnthropicContent{
			{
				Type: "text",
				Text: content.String(),
			},
		},
		Model:       geminiResp.ModelVersion,
		StopReason:  &stopReason,
		Usage: AnthropicUsage{
			InputTokens:  inputTokens,
			OutputTokens: outputTokens,
		},
	}

	return anthropicResp, nil
}

func (c *GeminiConverter) convertToCohere(resp interface{}) (interface{}, error) {
	return nil, fmt.Errorf("Gemini to Cohere conversion not yet implemented")
}

func (c *GeminiConverter) convertStreamEventToOpenAI(event map[string]interface{}) map[string]interface{} {
	// Convert Gemini streaming event to OpenAI format
	openaiEvent := map[string]interface{}{
		"id":      "gemini-stream",
		"object":  "chat.completion.chunk",
		"created": 0,
		"model":   "gemini-pro",
		"choices": []map[string]interface{}{
			{
				"index": 0,
				"delta": map[string]interface{}{
					"role": "assistant",
				},
				"finish_reason": nil,
			},
		},
	}

	// Extract content from candidates
	if candidates, ok := event["candidates"].([]interface{}); ok && len(candidates) > 0 {
		if candidate, ok := candidates[0].(map[string]interface{}); ok {
			if content, ok := candidate["content"].(map[string]interface{}); ok {
				if parts, ok := content["parts"].([]interface{}); ok && len(parts) > 0 {
					if part, ok := parts[0].(map[string]interface{}); ok {
						if text, ok := part["text"].(string); ok {
							openaiEvent["choices"].([]map[string]interface{})[0]["delta"].(map[string]interface{})["content"] = text
						}
					}
				}
			}

			// Check for finish reason
			if finishReason, ok := candidate["finishReason"].(string); ok && finishReason != "" {
				var reason *string
				switch finishReason {
				case "STOP":
					r := "stop"
					reason = &r
				case "MAX_TOKENS":
					r := "length"
					reason = &r
				}
				if reason != nil {
					openaiEvent["choices"].([]map[string]interface{})[0]["finish_reason"] = reason
				}
			}
		}
	}

	return openaiEvent
}

func (c *GeminiConverter) convertStreamEventToAnthropic(event map[string]interface{}) map[string]interface{} {
	// Convert Gemini streaming event to Anthropic format
	anthropicEvent := map[string]interface{}{
		"type":  "content_block_delta",
		"index": 0,
		"delta": map[string]interface{}{
			"type": "text_delta",
		},
	}

	// Extract content from candidates
	if candidates, ok := event["candidates"].([]interface{}); ok && len(candidates) > 0 {
		if candidate, ok := candidates[0].(map[string]interface{}); ok {
			if content, ok := candidate["content"].(map[string]interface{}); ok {
				if parts, ok := content["parts"].([]interface{}); ok && len(parts) > 0 {
					if part, ok := parts[0].(map[string]interface{}); ok {
						if text, ok := part["text"].(string); ok {
							anthropicEvent["delta"].(map[string]interface{})["text"] = text
						}
					}
				}
			}
		}
	}

	return anthropicEvent
}

// generateThoughtSignature generates a thought_signature for OpenRouter Gemini function calls
// This is required by OpenRouter when making function calls to Google Gemini models
func (c *GeminiConverter) generateThoughtSignature(functionName string, args map[string]interface{}) string {
	// Create a consistent signature based on function name and args
	data := map[string]interface{}{
		"name": functionName,
		"args": args,
	}

	// Convert to JSON for consistent hashing
	jsonBytes, _ := json.Marshal(data)

	// Create SHA256 hash
	hash := sha256.Sum256(jsonBytes)

	// Return base64 encoded signature
	return base64.StdEncoding.EncodeToString(hash[:])
}