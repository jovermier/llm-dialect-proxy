package converter

import (
	"encoding/json"
	"fmt"
)

// GenericConverter handles flexible JSON-based format for custom providers
type GenericConverter struct {
	*BaseConverter
}

// GenericRequest represents a flexible generic request format
type GenericRequest struct {
	// Core fields that most LLM APIs support
	Model    string                 `json:"model,omitempty"`
	Prompt   string                 `json:"prompt,omitempty"`    // For completion APIs
	Messages []GenericMessage       `json:"messages,omitempty"` // For chat APIs
	Inputs   interface{}            `json:"inputs,omitempty"`    // For generic inputs

	// Generation parameters
	MaxTokens       *float64        `json:"max_tokens,omitempty"`
	Temperature     *float64        `json:"temperature,omitempty"`
	TopP            *float64        `json:"top_p,omitempty"`
	TopK            *int            `json:"top_k,omitempty"`
	Stop            interface{}     `json:"stop,omitempty"`
	Stream          bool            `json:"stream,omitempty"`

	// Provider-specific fields - catch-all for anything else
	Provider        string          `json:"provider,omitempty"`        // Provider identifier
	APIKey          string          `json:"api_key,omitempty"`         // API key (if passed in body)
	Custom          map[string]interface{} `json:"custom,omitempty"`    // Provider-specific fields

	// Additional metadata
	RequestID       string          `json:"request_id,omitempty"`
	User            string          `json:"user,omitempty"`
	SessionID       string          `json:"session_id,omitempty"`
}

// GenericMessage represents a flexible message format
type GenericMessage struct {
	Role       string                 `json:"role"`
	Content    interface{}            `json:"content"`
	Name       string                 `json:"name,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// GenericResponse represents a flexible generic response format
type GenericResponse struct {
	// Core response fields
	ID           string              `json:"id,omitempty"`
	Object       string              `json:"object,omitempty"`
	Created      int64               `json:"created,omitempty"`
	Model        string              `json:"model,omitempty"`

	// Response content
	Text         string              `json:"text,omitempty"`           // For completion APIs
	Choices      []GenericChoice     `json:"choices,omitempty"`        // For chat APIs
	Results      []GenericResult     `json:"results,omitempty"`        // For generic results
	Outputs      interface{}         `json:"outputs,omitempty"`        // Generic outputs

	// Generation metadata
	FinishReason string              `json:"finish_reason,omitempty"`
	Usage        GenericUsage        `json:"usage,omitempty"`

	// Provider-specific fields
	Provider     string              `json:"provider,omitempty"`
	Custom       map[string]interface{} `json:"custom,omitempty"`

	// Additional metadata
	ResponseID   string              `json:"response_id,omitempty"`
	RequestID    string              `json:"request_id,omitempty"`
	Latency      float64             `json:"latency,omitempty"`
}

// GenericChoice represents a choice in generic chat responses
type GenericChoice struct {
	Index        int                 `json:"index"`
	Message      *GenericMessage     `json:"message,omitempty"`
	Delta        *GenericMessage     `json:"delta,omitempty"`
	Text         string              `json:"text,omitempty"`
	FinishReason string              `json:"finish_reason,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// GenericResult represents a generic result
type GenericResult struct {
	Index        int                 `json:"index"`
	Data         interface{}         `json:"data"`
	Confidence   *float64            `json:"confidence,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// GenericUsage represents token usage information
type GenericUsage struct {
	PromptTokens     int `json:"prompt_tokens,omitempty"`
	CompletionTokens int `json:"completion_tokens,omitempty"`
	TotalTokens      int `json:"total_tokens,omitempty"`
	// Additional usage metrics
	InputCost        float64 `json:"input_cost,omitempty"`
	OutputCost       float64 `json:"output_cost,omitempty"`
	TotalCost        float64 `json:"total_cost,omitempty"`
}

// NewGenericConverter creates a new generic format converter
func NewGenericConverter() *GenericConverter {
	return &GenericConverter{
		BaseConverter: NewBaseConverter(),
	}
}

// ParseRequest parses a raw request body into a generic request structure
func (c *GenericConverter) ParseRequest(body []byte) (interface{}, error) {
	var req GenericRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, fmt.Errorf("failed to parse generic request: %w", err)
	}

	// If custom field is missing, initialize it
	if req.Custom == nil {
		req.Custom = make(map[string]interface{})
	}

	// Copy any unknown fields to custom
	var raw map[string]interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}

	knownFields := map[string]bool{
		"model": true, "prompt": true, "messages": true, "inputs": true,
		"max_tokens": true, "temperature": true, "top_p": true, "top_k": true,
		"stop": true, "stream": true, "provider": true, "api_key": true,
		"custom": true, "request_id": true, "user": true, "session_id": true,
	}

	for key, value := range raw {
		if !knownFields[key] {
			req.Custom[key] = value
		}
	}

	return req, nil
}

// ConvertRequest converts a request to generic format
func (c *GenericConverter) ConvertRequest(req interface{}, targetFormat string) (interface{}, error) {
	// If the request is already in generic format, return as-is
	if genericReq, ok := req.(GenericRequest); ok {
		return genericReq, nil
	}

	// Convert from other formats to generic
	switch targetFormat {
	case "openai":
		return c.convertFromOpenAI(req)
	case "anthropic":
		return c.convertFromAnthropic(req)
	case "gemini":
		return c.convertFromGemini(req)
	case "cohere":
		return c.convertFromCohere(req)
	default:
		return nil, fmt.Errorf("conversion to generic from %s not implemented", targetFormat)
	}
}

// ConvertResponse converts a response from generic format to another format
func (c *GenericConverter) ConvertResponse(resp interface{}, sourceFormat, targetFormat string) (interface{}, error) {
	// If response is already in the target format, return as-is
	if targetFormat == "generic" {
		return resp, nil
	}

	// Convert from generic to other formats
	switch targetFormat {
	case "openai":
		return c.convertToOpenAI(resp)
	case "anthropic":
		return c.convertToAnthropic(resp)
	case "gemini":
		return c.convertToGemini(resp)
	case "cohere":
		return c.convertToCohere(resp)
	default:
		return nil, fmt.Errorf("conversion from generic to %s not implemented", targetFormat)
	}
}

// ConvertStreamChunk converts streaming chunks between formats
func (c *GenericConverter) ConvertStreamChunk(chunk []byte, sourceFormat, targetFormat string) ([]byte, error) {
	if sourceFormat == targetFormat {
		return chunk, nil
	}

	// Parse generic streaming event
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

// DetectFormat attempts to detect if the request is in generic format
func (c *GenericConverter) DetectFormat(body []byte) (string, error) {
	var req map[string]interface{}
	if err := json.Unmarshal(body, &req); err != nil {
		return "", err
	}

	// Generic format is flexible - if it has provider field or custom fields, treat as generic
	if _, ok := req["provider"]; ok {
		return "generic", nil
	}

	// If it has a mix of fields from different formats, treat as generic
	hasOpenAI := hasAnyField(req, "messages", "max_tokens")
	hasAnthropic := hasAnyField(req, "system")
	hasGemini := hasAnyField(req, "contents", "generationConfig")
	hasCohere := hasAnyField(req, "chat_history", "prompt_truncation")

	count := 0
	if hasOpenAI { count++ }
	if hasAnthropic { count++ }
	if hasGemini { count++ }
	if hasCohere { count++ }

	// If it has characteristics of multiple formats, it's likely generic
	if count > 1 {
		return "generic", nil
	}

	return "", fmt.Errorf("not clearly a generic format request")
}

// Helper methods for format conversions

func (c *GenericConverter) convertFromOpenAI(req interface{}) (GenericRequest, error) {
	// Implementation for converting OpenAI format to generic
	openaiReq, ok := req.(OpenAIRequest)
	if !ok {
		return GenericRequest{}, fmt.Errorf("invalid OpenAI request format")
	}

	genericReq := GenericRequest{
		Provider: "openai",
		Model:    openaiReq.Model,
		Stream:   openaiReq.Stream,
		Custom:   make(map[string]interface{}),
	}

	// Convert generation parameters
	if openaiReq.MaxTokens != nil {
		maxTokens := float64(*openaiReq.MaxTokens)
		genericReq.MaxTokens = &maxTokens
	}
	genericReq.Temperature = openaiReq.Temperature
	genericReq.TopP = openaiReq.TopP
	genericReq.Stop = openaiReq.Stop

	// Copy OpenAI-specific fields to custom
	genericReq.Custom["frequency_penalty"] = openaiReq.FrequencyPenalty
	genericReq.Custom["presence_penalty"] = openaiReq.PresencePenalty
	if openaiReq.Tools != nil {
		genericReq.Custom["tools"] = openaiReq.Tools
	}
	if openaiReq.ToolChoice != nil {
		genericReq.Custom["tool_choice"] = openaiReq.ToolChoice
	}
	if openaiReq.ResponseFormat != nil {
		genericReq.Custom["response_format"] = openaiReq.ResponseFormat
	}
	if openaiReq.Seed != nil {
		genericReq.Custom["seed"] = *openaiReq.Seed
	}

	// Convert messages
	if len(openaiReq.Messages) > 0 {
		genericReq.Messages = make([]GenericMessage, len(openaiReq.Messages))
		for i, msg := range openaiReq.Messages {
			genericMsg := GenericMessage{
				Role:    msg.Role,
				Content: msg.Content,
				Name:    msg.Name,
			}

			// Copy tool calls if present
			if len(msg.ToolCalls) > 0 {
				if genericMsg.Metadata == nil {
					genericMsg.Metadata = make(map[string]interface{})
				}
				genericMsg.Metadata["tool_calls"] = msg.ToolCalls
			}
			if msg.ToolCallID != "" {
				if genericMsg.Metadata == nil {
					genericMsg.Metadata = make(map[string]interface{})
				}
				genericMsg.Metadata["tool_call_id"] = msg.ToolCallID
			}

			genericReq.Messages[i] = genericMsg
		}
	}

	return genericReq, nil
}

func (c *GenericConverter) convertFromAnthropic(req interface{}) (GenericRequest, error) {
	// Implementation for converting Anthropic format to generic
	anthropicReq, ok := req.(AnthropicRequest)
	if !ok {
		return GenericRequest{}, fmt.Errorf("invalid Anthropic request format")
	}

	genericReq := GenericRequest{
		Provider: "anthropic",
		Model:    anthropicReq.Model,
		Stream:   anthropicReq.Stream,
		Custom:   make(map[string]interface{}),
	}

	// Convert generation parameters
	maxTokens := float64(anthropicReq.MaxTokens)
	genericReq.MaxTokens = &maxTokens
	genericReq.Temperature = anthropicReq.Temperature
	genericReq.TopP = anthropicReq.TopP
	genericReq.TopK = anthropicReq.TopK

	if len(anthropicReq.StopSequences) > 0 {
		genericReq.Stop = anthropicReq.StopSequences
	}

	// Copy Anthropic-specific fields to custom
	genericReq.Custom["system"] = anthropicReq.System
	if len(anthropicReq.Tools) > 0 {
		genericReq.Custom["tools"] = anthropicReq.Tools
	}
	if anthropicReq.ToolChoice != nil {
		genericReq.Custom["tool_choice"] = anthropicReq.ToolChoice
	}
	if anthropicReq.Metadata != nil {
		genericReq.Custom["metadata"] = anthropicReq.Metadata
	}

	// Convert messages
	if len(anthropicReq.Messages) > 0 {
		genericReq.Messages = make([]GenericMessage, len(anthropicReq.Messages))
		for i, msg := range anthropicReq.Messages {
			genericMsg := GenericMessage{
				Role:    msg.Role,
				Content: msg.Content,
			}
			genericReq.Messages[i] = genericMsg
		}
	}

	return genericReq, nil
}

func (c *GenericConverter) convertFromGemini(req interface{}) (GenericRequest, error) {
	// Implementation for converting Gemini format to generic
	geminiReq, ok := req.(GeminiRequest)
	if !ok {
		return GenericRequest{}, fmt.Errorf("invalid Gemini request format")
	}

	genericReq := GenericRequest{
		Provider: "gemini",
		Custom:   make(map[string]interface{}),
	}

	// Copy Gemini-specific fields to custom
	genericReq.Custom["contents"] = geminiReq.Contents
	if geminiReq.GenerationConfig.Temperature != nil {
		genericReq.Temperature = geminiReq.GenerationConfig.Temperature
	}
	if geminiReq.GenerationConfig.TopP != nil {
		genericReq.TopP = geminiReq.GenerationConfig.TopP
	}
	if geminiReq.GenerationConfig.TopK != nil {
		genericReq.TopK = geminiReq.GenerationConfig.TopK
	}
	if geminiReq.GenerationConfig.MaxOutputTokens != nil {
		maxTokens := float64(*geminiReq.GenerationConfig.MaxOutputTokens)
		genericReq.MaxTokens = &maxTokens
	}
	if len(geminiReq.GenerationConfig.StopSequences) > 0 {
		genericReq.Stop = geminiReq.GenerationConfig.StopSequences
	}

	if len(geminiReq.Tools) > 0 {
		genericReq.Custom["tools"] = geminiReq.Tools
	}
	if geminiReq.ToolConfig.FunctionCallingConfig.Mode != "" {
		genericReq.Custom["tool_config"] = geminiReq.ToolConfig
	}
	if len(geminiReq.SafetySettings) > 0 {
		genericReq.Custom["safety_settings"] = geminiReq.SafetySettings
	}
	if geminiReq.SystemInstruction != nil {
		genericReq.Custom["system_instruction"] = geminiReq.SystemInstruction
	}

	return genericReq, nil
}

func (c *GenericConverter) convertFromCohere(req interface{}) (GenericRequest, error) {
	// Implementation for converting Cohere format to generic
	cohereReq, ok := req.(CohereRequest)
	if !ok {
		return GenericRequest{}, fmt.Errorf("invalid Cohere request format")
	}

	genericReq := GenericRequest{
		Provider: "cohere",
		Model:    cohereReq.Model,
		Stream:   cohereReq.Stream,
		Custom:   make(map[string]interface{}),
	}

	// Convert generation parameters
	if cohereReq.MaxTokens != nil {
		maxTokens := float64(*cohereReq.MaxTokens)
		genericReq.MaxTokens = &maxTokens
	}
	genericReq.Temperature = cohereReq.Temperature
	if cohereReq.P != nil {
		genericReq.TopP = cohereReq.P
	}
	if cohereReq.K != nil {
		genericReq.TopK = cohereReq.K
	}

	if len(cohereReq.Stop) > 0 {
		genericReq.Stop = cohereReq.Stop
	}

	// Copy Cohere-specific fields to custom
	genericReq.Custom["prompt_truncation"] = cohereReq.PromptTruncation
	if len(cohereReq.Connectors) > 0 {
		genericReq.Custom["connectors"] = cohereReq.Connectors
	}
	genericReq.Custom["search_queries_only"] = cohereReq.SearchQueriesOnly
	genericReq.Custom["citations_only"] = cohereReq.CitationsOnly
	if cohereReq.Seed != nil {
		genericReq.Custom["seed"] = *cohereReq.Seed
	}
	genericReq.Custom["frequency_penalty"] = cohereReq.FrequencyPenalty
	genericReq.Custom["presence_penalty"] = cohereReq.PresencePenalty
	if len(cohereReq.LogitBias) > 0 {
		genericReq.Custom["logit_bias"] = cohereReq.LogitBias
	}
	genericReq.Custom["return_prompt"] = cohereReq.ReturnPrompt
	if cohereReq.LogProbs != nil {
		genericReq.Custom["logprobs"] = *cohereReq.LogProbs
	}
	if len(cohereReq.Tags) > 0 {
		genericReq.Custom["tags"] = cohereReq.Tags
	}

	// Convert messages format
	if cohereReq.Message != "" {
		// Use prompt for completion style
		genericReq.Prompt = cohereReq.Message
	}

	if len(cohereReq.ChatHistory) > 0 {
		genericReq.Messages = make([]GenericMessage, len(cohereReq.ChatHistory))
		for i, msg := range cohereReq.ChatHistory {
			genericMsg := GenericMessage{
				Role:    msg.Role,
				Content: msg.Message,
			}
			genericReq.Messages[i] = genericMsg
		}
	}

	if len(cohereReq.Tools) > 0 {
		genericReq.Custom["tools"] = cohereReq.Tools
	}
	if len(cohereReq.ToolResults) > 0 {
		genericReq.Custom["tool_results"] = cohereReq.ToolResults
	}

	return genericReq, nil
}

func (c *GenericConverter) convertToOpenAI(resp interface{}) (interface{}, error) {
	// Implementation for converting generic response to OpenAI format
	genericResp, ok := resp.(GenericResponse)
	if !ok {
		return nil, fmt.Errorf("invalid generic response format")
	}

	openaiResp := OpenAIResponse{
		ID:      genericResp.ID,
		Object:  "chat.completion",
		Created: genericResp.Created,
		Model:   genericResp.Model,
		Choices: []OpenAIChoice{},
		Usage: OpenAIUsage{
			PromptTokens:     genericResp.Usage.PromptTokens,
			CompletionTokens: genericResp.Usage.CompletionTokens,
			TotalTokens:      genericResp.Usage.TotalTokens,
		},
	}

	// Convert choices
	if len(genericResp.Choices) > 0 {
		for _, choice := range genericResp.Choices {
			openaiChoice := OpenAIChoice{
				Index: choice.Index,
				FinishReason: &choice.FinishReason,
			}

			if choice.Message != nil {
				openaiChoice.Message = OpenAIMessage{
					Role:    choice.Message.Role,
					Content: choice.Message.Content,
					Name:    choice.Message.Name,
				}
				// Copy metadata as tool calls if present
				if choice.Message.Metadata != nil {
					if toolCalls, ok := choice.Message.Metadata["tool_calls"].([]OpenAIToolCall); ok {
						openaiChoice.Message.ToolCalls = toolCalls
					}
				}
			}

			if choice.Text != "" {
				openaiChoice.Message.Content = choice.Text
			}

			openaiResp.Choices = append(openaiResp.Choices, openaiChoice)
		}
	} else if genericResp.Text != "" {
		// Convert single text response
		openaiResp.Choices = []OpenAIChoice{
			{
				Index: 0,
				Message: OpenAIMessage{
					Role:    "assistant",
					Content: genericResp.Text,
				},
				FinishReason: &genericResp.FinishReason,
			},
		}
	}

	return openaiResp, nil
}

func (c *GenericConverter) convertToAnthropic(resp interface{}) (interface{}, error) {
	// Implementation for converting generic response to Anthropic format
	genericResp, ok := resp.(GenericResponse)
	if !ok {
		return nil, fmt.Errorf("invalid generic response format")
	}

	anthropicResp := AnthropicResponse{
		ID:      genericResp.ID,
		Type:    "message",
		Role:    "assistant",
		Content: []AnthropicContent{},
		Model:   genericResp.Model,
		Usage: AnthropicUsage{
			InputTokens:  genericResp.Usage.PromptTokens,
			OutputTokens: genericResp.Usage.CompletionTokens,
		},
	}

	// Convert content
	if genericResp.Text != "" {
		anthropicResp.Content = append(anthropicResp.Content, AnthropicContent{
			Type: "text",
			Text: genericResp.Text,
		})
	}

	if len(genericResp.Choices) > 0 {
		for _, choice := range genericResp.Choices {
			if choice.Message != nil && choice.Message.Content != nil {
				if contentStr, ok := choice.Message.Content.(string); ok {
					anthropicResp.Content = append(anthropicResp.Content, AnthropicContent{
						Type: "text",
						Text: contentStr,
					})
				}
			}
			if choice.Text != "" {
				anthropicResp.Content = append(anthropicResp.Content, AnthropicContent{
					Type: "text",
					Text: choice.Text,
				})
			}
		}
	}

	// Convert finish reason
	stopReason := "end_turn"
	switch genericResp.FinishReason {
	case "length":
		stopReason = "max_tokens"
	case "stop":
		stopReason = "end_turn"
	case "tool_calls":
		stopReason = "tool_use"
	}
	anthropicResp.StopReason = &stopReason

	return anthropicResp, nil
}

func (c *GenericConverter) convertToGemini(resp interface{}) (interface{}, error) {
	return nil, fmt.Errorf("generic to Gemini conversion not yet implemented")
}

func (c *GenericConverter) convertToCohere(resp interface{}) (interface{}, error) {
	return nil, fmt.Errorf("generic to Cohere conversion not yet implemented")
}

func (c *GenericConverter) convertStreamEventToOpenAI(event map[string]interface{}) map[string]interface{} {
	// Convert generic streaming event to OpenAI format
	openaiEvent := map[string]interface{}{
		"id":      "generic-stream",
		"object":  "chat.completion.chunk",
		"created": 0,
		"model":   "generic",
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

	// Extract content
	if text, ok := event["text"].(string); ok {
		openaiEvent["choices"].([]map[string]interface{})[0]["delta"].(map[string]interface{})["content"] = text
	}

	if choices, ok := event["choices"].([]interface{}); ok && len(choices) > 0 {
		if choice, ok := choices[0].(map[string]interface{}); ok {
			if delta, ok := choice["delta"].(map[string]interface{}); ok {
				if content, ok := delta["content"].(string); ok {
					openaiEvent["choices"].([]map[string]interface{})[0]["delta"].(map[string]interface{})["content"] = content
				}
			}
			if finishReason, ok := choice["finish_reason"].(string); ok && finishReason != "" {
				openaiEvent["choices"].([]map[string]interface{})[0]["finish_reason"] = finishReason
			}
		}
	}

	return openaiEvent
}

func (c *GenericConverter) convertStreamEventToAnthropic(event map[string]interface{}) map[string]interface{} {
	// Convert generic streaming event to Anthropic format
	anthropicEvent := map[string]interface{}{
		"type":  "content_block_delta",
		"index": 0,
		"delta": map[string]interface{}{
			"type": "text_delta",
		},
	}

	// Extract content
	if text, ok := event["text"].(string); ok {
		anthropicEvent["delta"].(map[string]interface{})["text"] = text
	}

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

// Helper function to check if map has any of the specified fields
func hasAnyField(m map[string]interface{}, fields ...string) bool {
	for _, field := range fields {
		if _, ok := m[field]; ok {
			return true
		}
	}
	return false
}