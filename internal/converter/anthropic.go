package converter

import (
	"encoding/json"
	"fmt"
	"strings"
)

// AnthropicConverter handles Anthropic Claude API format
type AnthropicConverter struct {
	*BaseConverter
}

// AnthropicRequest represents an Anthropic API request
type AnthropicRequest struct {
	Model         string              `json:"model"`
	MaxTokens     int                 `json:"max_tokens"`
	Messages      []AnthropicMessage  `json:"messages"`
	System        interface{}         `json:"system,omitempty"`
	Temperature   *float64            `json:"temperature,omitempty"`
	TopP          *float64            `json:"top_p,omitempty"`
	TopK          *int                `json:"top_k,omitempty"`
	StopSequences []string            `json:"stop_sequences,omitempty"`
	Stream        bool                `json:"stream,omitempty"`
	Tools         []AnthropicTool     `json:"tools,omitempty"`
	ToolChoice    interface{}         `json:"tool_choice,omitempty"`
	Metadata      *AnthropicMetadata  `json:"metadata,omitempty"`
}

// AnthropicMessage represents a message in Anthropic format
type AnthropicMessage struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

// AnthropicTool represents a tool definition
type AnthropicTool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	InputSchema map[string]interface{} `json:"input_schema"`
}

// AnthropicMetadata represents metadata for Anthropic requests
type AnthropicMetadata struct {
	UserID string `json:"user_id,omitempty"`
}

// AnthropicResponse represents an Anthropic API response
type AnthropicResponse struct {
	ID      string              `json:"id"`
	Type    string              `json:"type"`
	Role    string              `json:"role"`
	Content []AnthropicContent  `json:"content"`
	Model   string              `json:"model"`
	StopReason *string          `json:"stop_reason,omitempty"`
	StopSequence *string        `json:"stop_sequence,omitempty"`
	Usage   AnthropicUsage      `json:"usage"`
}

// AnthropicContent represents content in Anthropic responses
type AnthropicContent struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// AnthropicUsage represents token usage information
type AnthropicUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// NewAnthropicConverter creates a new Anthropic format converter
func NewAnthropicConverter() *AnthropicConverter {
	return &AnthropicConverter{
		BaseConverter: NewBaseConverter(),
	}
}

// ParseRequest parses a raw request body into an Anthropic request structure
func (c *AnthropicConverter) ParseRequest(body []byte) (interface{}, error) {
	var req AnthropicRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, fmt.Errorf("failed to parse Anthropic request: %w", err)
	}
	return req, nil
}

// ConvertRequest converts a request to Anthropic format
func (c *AnthropicConverter) ConvertRequest(req interface{}, targetFormat string) (interface{}, error) {
	// If the request is already in Anthropic format, return as-is
	if anthropicReq, ok := req.(AnthropicRequest); ok {
		return anthropicReq, nil
	}

	// Convert from other formats to Anthropic
	switch targetFormat {
	case "openai":
		return c.convertFromOpenAI(req)
	case "gemini":
		return c.convertFromGemini(req)
	case "cohere":
		return c.convertFromCohere(req)
	default:
		return nil, fmt.Errorf("conversion to Anthropic from %s not implemented", targetFormat)
	}
}

// ConvertResponse converts a response from Anthropic format to another format
func (c *AnthropicConverter) ConvertResponse(resp interface{}, sourceFormat, targetFormat string) (interface{}, error) {
	// If response is already in the target format, return as-is
	if targetFormat == "anthropic" {
		return resp, nil
	}

	// Convert from Anthropic to other formats
	switch targetFormat {
	case "openai":
		return c.convertToOpenAI(resp)
	case "gemini":
		return c.convertToGemini(resp)
	case "cohere":
		return c.convertToCohere(resp)
	default:
		return nil, fmt.Errorf("conversion from Anthropic to %s not implemented", targetFormat)
	}
}

// ConvertStreamChunk converts streaming chunks between formats
func (c *AnthropicConverter) ConvertStreamChunk(chunk []byte, sourceFormat, targetFormat string) ([]byte, error) {
	if sourceFormat == targetFormat {
		return chunk, nil
	}

	// Parse Anthropic streaming event
	lines := strings.Split(string(chunk), "\n")
	var convertedLines []string

	for _, line := range lines {
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				convertedLines = append(convertedLines, "data: [DONE]")
				continue
			}

			var event map[string]interface{}
			if err := json.Unmarshal([]byte(data), &event); err != nil {
				continue
			}

			// Convert to target format
			switch targetFormat {
			case "openai":
				convertedEvent := c.convertStreamEventToOpenAI(event)
				if convertedData, err := json.Marshal(convertedEvent); err == nil {
					convertedLines = append(convertedLines, "data: "+string(convertedData))
				}
			default:
				convertedLines = append(convertedLines, line)
			}
		} else if line != "" {
			convertedLines = append(convertedLines, line)
		}
	}

	return []byte(strings.Join(convertedLines, "\n")), nil
}

// DetectFormat attempts to detect if the request is in Anthropic format
func (c *AnthropicConverter) DetectFormat(body []byte) (string, error) {
	var req map[string]interface{}
	if err := json.Unmarshal(body, &req); err != nil {
		return "", err
	}

	// Check for Anthropic-specific fields
	if _, ok := req["max_tokens"]; ok {
		if _, ok := req["messages"]; ok {
			return "anthropic", nil
		}
	}

	return "", fmt.Errorf("not an Anthropic format request")
}

// Helper methods for format conversions

func (c *AnthropicConverter) convertFromOpenAI(req interface{}) (AnthropicRequest, error) {
	// Implementation for converting OpenAI format to Anthropic
	// This is a simplified version - full implementation would handle all fields
	openaiReq, ok := req.(map[string]interface{})
	if !ok {
		return AnthropicRequest{}, fmt.Errorf("invalid OpenAI request format")
	}

	anthropicReq := AnthropicRequest{
		Model:     getString(openaiReq, "model"),
		MaxTokens: getInt(openaiReq, "max_tokens", 4096),
		Stream:    getBool(openaiReq, "stream", false),
	}

	if temp, ok := openaiReq["temperature"].(float64); ok {
		anthropicReq.Temperature = &temp
	}

	// Convert messages
	if messages, ok := openaiReq["messages"].([]interface{}); ok {
		for _, msg := range messages {
			if msgMap, ok := msg.(map[string]interface{}); ok {
				anthropicMsg := AnthropicMessage{
					Role:    getString(msgMap, "role"),
					Content: msgMap["content"],
				}
				anthropicReq.Messages = append(anthropicReq.Messages, anthropicMsg)
			}
		}
	}

	return anthropicReq, nil
}

func (c *AnthropicConverter) convertFromGemini(req interface{}) (AnthropicRequest, error) {
	// Implementation for converting Gemini format to Anthropic
	return AnthropicRequest{}, fmt.Errorf("Gemini to Anthropic conversion not yet implemented")
}

func (c *AnthropicConverter) convertFromCohere(req interface{}) (AnthropicRequest, error) {
	// Implementation for converting Cohere format to Anthropic
	return AnthropicRequest{}, fmt.Errorf("Cohere to Anthropic conversion not yet implemented")
}

func (c *AnthropicConverter) convertToOpenAI(resp interface{}) (interface{}, error) {
	// Implementation for converting Anthropic response to OpenAI format
	anthropicResp, ok := resp.(AnthropicResponse)
	if !ok {
		return nil, fmt.Errorf("invalid Anthropic response format")
	}

	openaiResp := map[string]interface{}{
		"id":    anthropicResp.ID,
		"object": "chat.completion",
		"model": anthropicResp.Model,
		"choices": []map[string]interface{}{
			{
				"index": 0,
				"message": map[string]interface{}{
					"role":    "assistant",
					"content": anthropicResp.Content[0].Text,
				},
				"finish_reason": c.convertStopReason(anthropicResp.StopReason),
			},
		},
		"usage": map[string]interface{}{
			"prompt_tokens":     anthropicResp.Usage.InputTokens,
			"completion_tokens": anthropicResp.Usage.OutputTokens,
			"total_tokens":      anthropicResp.Usage.InputTokens + anthropicResp.Usage.OutputTokens,
		},
	}

	return openaiResp, nil
}

func (c *AnthropicConverter) convertToGemini(resp interface{}) (interface{}, error) {
	return nil, fmt.Errorf("Anthropic to Gemini conversion not yet implemented")
}

func (c *AnthropicConverter) convertToCohere(resp interface{}) (interface{}, error) {
	return nil, fmt.Errorf("Anthropic to Cohere conversion not yet implemented")
}

func (c *AnthropicConverter) convertStreamEventToOpenAI(event map[string]interface{}) map[string]interface{} {
	// Convert Anthropic streaming event to OpenAI format
	openaiEvent := map[string]interface{}{
		"id":      event["id"],
		"object":  "chat.completion.chunk",
		"created": event["created"],
		"model":   event["model"],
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

	// Add content delta if present
	if delta, ok := event["delta"].(map[string]interface{}); ok {
		if text, ok := delta["text"].(string); ok {
			openaiEvent["choices"].([]map[string]interface{})[0]["delta"].(map[string]interface{})["content"] = text
		}
	}

	return openaiEvent
}

func (c *AnthropicConverter) convertStopReason(reason *string) string {
	if reason == nil {
		return "stop"
	}

	switch *reason {
	case "end_turn":
		return "stop"
	case "max_tokens":
		return "length"
	case "stop_sequence":
		return "stop"
	case "tool_use":
		return "tool_calls"
	default:
		return "stop"
	}
}

// Helper functions for type conversion
func getString(m map[string]interface{}, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}

func getInt(m map[string]interface{}, key string, defaultValue int) int {
	if val, ok := m[key].(float64); ok {
		return int(val)
	}
	return defaultValue
}

func getBool(m map[string]interface{}, key string, defaultValue bool) bool {
	if val, ok := m[key].(bool); ok {
		return val
	}
	return defaultValue
}