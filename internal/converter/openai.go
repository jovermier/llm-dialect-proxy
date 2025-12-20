package converter

import (
	"encoding/json"
	"fmt"
	"strings"
)

// OpenAIConverter handles OpenAI API format
type OpenAIConverter struct {
	*BaseConverter
}

// OpenAIRequest represents an OpenAI API request
type OpenAIRequest struct {
	Model            string                  `json:"model"`
	Messages         []OpenAIMessage        `json:"messages"`
	MaxTokens        *int                    `json:"max_tokens,omitempty"`
	Temperature      *float64                `json:"temperature,omitempty"`
	TopP             *float64                `json:"top_p,omitempty"`
	FrequencyPenalty *float64                `json:"frequency_penalty,omitempty"`
	PresencePenalty  *float64                `json:"presence_penalty,omitempty"`
	Stop             interface{}             `json:"stop,omitempty"`
	Stream           bool                    `json:"stream,omitempty"`
	Tools            []OpenAITool           `json:"tools,omitempty"`
	ToolChoice       interface{}             `json:"tool_choice,omitempty"`
	ResponseFormat   *OpenAIResponseFormat  `json:"response_format,omitempty"`
	Seed             *int                    `json:"seed,omitempty"`
	User             string                  `json:"user,omitempty"`
}

// OpenAIMessage represents a message in OpenAI format
type OpenAIMessage struct {
	Role       string            `json:"role"`
	Content    interface{}       `json:"content"`
	Name       string            `json:"name,omitempty"`
	ToolCalls  []OpenAIToolCall  `json:"tool_calls,omitempty"`
	ToolCallID string            `json:"tool_call_id,omitempty"`
}

// OpenAITool represents a tool definition
type OpenAITool struct {
	Type     string                 `json:"type"`
	Function OpenAIFunction         `json:"function"`
}

// OpenAIFunction represents a function definition
type OpenAIFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
}

// OpenAIToolCall represents a tool call
type OpenAIToolCall struct {
	ID       string              `json:"id"`
	Type     string              `json:"type"`
	Function OpenAIToolCallFunc  `json:"function"`
}

// OpenAIToolCallFunc represents a function call
type OpenAIToolCallFunc struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// OpenAIResponseFormat represents response format specification
type OpenAIResponseFormat struct {
	Type string `json:"type"`
}

// OpenAIResponse represents an OpenAI API response
type OpenAIResponse struct {
	ID                string               `json:"id"`
	Object            string               `json:"object"`
	Created           int64                `json:"created"`
	Model             string               `json:"model"`
	Choices           []OpenAIChoice       `json:"choices"`
	Usage             OpenAIUsage          `json:"usage"`
	SystemFingerprint *string              `json:"system_fingerprint,omitempty"`
}

// OpenAIChoice represents a choice in OpenAI responses
type OpenAIChoice struct {
	Index        int              `json:"index"`
	Message      OpenAIMessage    `json:"message,omitempty"`
	Delta        OpenAIMessage    `json:"delta,omitempty"`
	FinishReason *string          `json:"finish_reason"`
	LogProbs     *OpenAILogProbs  `json:"logprobs,omitempty"`
}

// OpenAILogProbs represents log probability information
type OpenAILogProbs struct {
	TokenProbabilities []OpenAITokenProb `json:"token_probabilities"`
}

// OpenAITokenProb represents token probability
type OpenAITokenProb struct {
	Token         string   `json:"token"`
	LogProbability float64  `json:"logprob"`
	Bytes         []int    `json:"bytes,omitempty"`
	TopLogProbs   []float64 `json:"top_logprobs,omitempty"`
}

// OpenAIUsage represents token usage information
type OpenAIUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// NewOpenAIConverter creates a new OpenAI format converter
func NewOpenAIConverter() *OpenAIConverter {
	return &OpenAIConverter{
		BaseConverter: NewBaseConverter(),
	}
}

// ParseRequest parses a raw request body into an OpenAI request structure
func (c *OpenAIConverter) ParseRequest(body []byte) (interface{}, error) {
	var req OpenAIRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, fmt.Errorf("failed to parse OpenAI request: %w", err)
	}

	return req, nil
}

// ConvertRequest converts a request to OpenAI format
func (c *OpenAIConverter) ConvertRequest(req interface{}, targetFormat string) (interface{}, error) {
	// If the request is already in OpenAI format, return as-is
	if openaiReq, ok := req.(OpenAIRequest); ok {
		return openaiReq, nil
	}

	// Convert from other formats to OpenAI
	switch targetFormat {
	case "anthropic":
		return c.convertFromAnthropic(req)
	case "gemini":
		return c.convertFromGemini(req)
	case "cohere":
		return c.convertFromCohere(req)
	default:
		return nil, fmt.Errorf("conversion to OpenAI from %s not implemented", targetFormat)
	}
}

// ConvertResponse converts a response from OpenAI format to another format
func (c *OpenAIConverter) ConvertResponse(resp interface{}, sourceFormat, targetFormat string) (interface{}, error) {
	// If response is already in the target format, return as-is
	if targetFormat == "openai" {
		return resp, nil
	}

	// Convert from OpenAI to other formats
	switch targetFormat {
	case "anthropic":
		return c.convertToAnthropic(resp)
	case "gemini":
		return c.convertToGemini(resp)
	case "cohere":
		return c.convertToCohere(resp)
	default:
		return nil, fmt.Errorf("conversion from OpenAI to %s not implemented", targetFormat)
	}
}

// ConvertStreamChunk converts streaming chunks between formats
func (c *OpenAIConverter) ConvertStreamChunk(chunk []byte, sourceFormat, targetFormat string) ([]byte, error) {
	if sourceFormat == targetFormat {
		return chunk, nil
	}

	// Parse OpenAI streaming event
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
			case "anthropic":
				convertedEvent := c.convertStreamEventToAnthropic(event)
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

// DetectFormat attempts to detect if the request is in OpenAI format
func (c *OpenAIConverter) DetectFormat(body []byte) (string, error) {
	var req map[string]interface{}
	if err := json.Unmarshal(body, &req); err != nil {
		return "", err
	}

	// Check for OpenAI-specific fields
	if _, ok := req["messages"]; ok {
		if _, ok := req["model"]; ok {
			return "openai", nil
		}
	}

	return "", fmt.Errorf("not an OpenAI format request")
}

// Helper methods for format conversions

func (c *OpenAIConverter) convertFromAnthropic(req interface{}) (OpenAIRequest, error) {
	// Implementation for converting Anthropic format to OpenAI
	anthropicReq, ok := req.(AnthropicRequest)
	if !ok {
		return OpenAIRequest{}, fmt.Errorf("invalid Anthropic request format")
	}

	openaiReq := OpenAIRequest{
		Model:   anthropicReq.Model,
		Stream:  anthropicReq.Stream,
	}

	// Convert max_tokens
	if anthropicReq.MaxTokens > 0 {
		openaiReq.MaxTokens = &anthropicReq.MaxTokens
	}

	// Copy temperature
	if anthropicReq.Temperature != nil {
		openaiReq.Temperature = anthropicReq.Temperature
	}

	// Copy top_p
	if anthropicReq.TopP != nil {
		openaiReq.TopP = anthropicReq.TopP
	}

	// Convert stop sequences
	if len(anthropicReq.StopSequences) > 0 {
		if len(anthropicReq.StopSequences) == 1 {
			openaiReq.Stop = anthropicReq.StopSequences[0]
		} else {
			openaiReq.Stop = anthropicReq.StopSequences
		}
	}

	// Convert messages
	for _, msg := range anthropicReq.Messages {
		openaiMsg := OpenAIMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
		openaiReq.Messages = append(openaiReq.Messages, openaiMsg)
	}

	// Convert tools
	if len(anthropicReq.Tools) > 0 {
		for _, tool := range anthropicReq.Tools {
			openaiTool := OpenAITool{
				Type: "function",
				Function: OpenAIFunction{
					Name:        tool.Name,
					Description: tool.Description,
					Parameters:  tool.InputSchema,
				},
			}
			openaiReq.Tools = append(openaiReq.Tools, openaiTool)
		}
	}

	return openaiReq, nil
}

func (c *OpenAIConverter) convertFromGemini(req interface{}) (OpenAIRequest, error) {
	// Implementation for converting Gemini format to OpenAI
	return OpenAIRequest{}, fmt.Errorf("Gemini to OpenAI conversion not yet implemented")
}

func (c *OpenAIConverter) convertFromCohere(req interface{}) (OpenAIRequest, error) {
	// Implementation for converting Cohere format to OpenAI
	return OpenAIRequest{}, fmt.Errorf("Cohere to OpenAI conversion not yet implemented")
}

func (c *OpenAIConverter) convertToAnthropic(resp interface{}) (interface{}, error) {
	// Implementation for converting OpenAI response to Anthropic format
	openaiResp, ok := resp.(OpenAIResponse)
	if !ok {
		return nil, fmt.Errorf("invalid OpenAI response format")
	}

	if len(openaiResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in OpenAI response")
	}

	choice := openaiResp.Choices[0]

	// Convert stop reason
	stopReason := "end_turn"
	if choice.FinishReason != nil {
		switch *choice.FinishReason {
		case "length":
			stopReason = "max_tokens"
		case "stop":
			stopReason = "end_turn"
		case "tool_calls":
			stopReason = "tool_use"
		}
	}

	anthropicResp := AnthropicResponse{
		ID:      openaiResp.ID,
		Type:    "message",
		Role:    "assistant",
		Content: []AnthropicContent{
			{
				Type: "text",
				Text: choice.Message.Content.(string),
			},
		},
		Model:      openaiResp.Model,
		StopReason: &stopReason,
		Usage: AnthropicUsage{
			InputTokens:  openaiResp.Usage.PromptTokens,
			OutputTokens: openaiResp.Usage.CompletionTokens,
		},
	}

	return anthropicResp, nil
}

func (c *OpenAIConverter) convertToGemini(resp interface{}) (interface{}, error) {
	return nil, fmt.Errorf("OpenAI to Gemini conversion not yet implemented")
}

func (c *OpenAIConverter) convertToCohere(resp interface{}) (interface{}, error) {
	return nil, fmt.Errorf("OpenAI to Cohere conversion not yet implemented")
}

func (c *OpenAIConverter) convertStreamEventToAnthropic(event map[string]interface{}) map[string]interface{} {
	// Convert OpenAI streaming event to Anthropic format
	anthropicEvent := map[string]interface{}{
		"type":    "content_block_delta",
		"index":   0,
		"delta":   map[string]interface{}{
			"type": "text_delta",
		},
	}

	// Extract content delta
	if choices, ok := event["choices"].([]interface{}); ok && len(choices) > 0 {
		if choice, ok := choices[0].(map[string]interface{}); ok {
			if delta, ok := choice["delta"].(map[string]interface{}); ok {
				if content, ok := delta["content"].(string); ok {
					anthropicEvent["delta"].(map[string]interface{})["text"] = content
				}
			}
		}
	}

	return anthropicEvent
}