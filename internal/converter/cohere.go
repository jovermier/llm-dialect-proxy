package converter

import (
	"encoding/json"
	"fmt"
)

// CohereConverter handles Cohere API format
type CohereConverter struct {
	*BaseConverter
}

// CohereRequest represents a Cohere API request
type CohereRequest struct {
	Model               string                 `json:"model"`
	Message             string                 `json:"message,omitempty"`
	ChatHistory         []CohereMessage        `json:"chat_history,omitempty"`
	Stream              bool                   `json:"stream,omitempty"`
	PromptTruncation    string                 `json:"prompt_truncation,omitempty"`
	Connectors          []CohereConnector      `json:"connectors,omitempty"`
	SearchQueriesOnly   bool                   `json:"search_queries_only,omitempty"`
	CitationsOnly       bool                   `json:"citations_only,omitempty"`
	Temperature         *float64               `json:"temperature,omitempty"`
	MaxTokens           *int                   `json:"max_tokens,omitempty"`
	K                   *int                   `json:"k,omitempty"`
	P                   *float64               `json:"p,omitempty"`
	Seed                *int                   `json:"seed,omitempty"`
	Stop                []string               `json:"stop,omitempty"`
	FrequencyPenalty    *float64               `json:"frequency_penalty,omitempty"`
	PresencePenalty     *float64               `json:"presence_penalty,omitempty"`
	LogitBias           map[string]float64     `json:"logit_bias,omitempty"`
	ReturnPrompt        bool                   `json:"return_prompt,omitempty"`
	LogProbs            *int                   `json:"logprobs,omitempty"`
	Tags                map[string]string      `json:"tags,omitempty"`
	Tools               []CohereTool           `json:"tools,omitempty"`
	ToolResults         []CohereToolResult     `json:"tool_results,omitempty"`
}

// CohereMessage represents a message in Cohere chat history
type CohereMessage struct {
	Role    string `json:"role"`
	Message string `json:"message"`
}

// CohereConnector represents a connector for RAG
type CohereConnector struct {
	ID       string                 `json:"id"`
	Options  map[string]interface{} `json:"options,omitempty"`
}

// CohereTool represents a tool definition
type CohereTool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Parameters  map[string]interface{} `json:"parameter_definitions,omitempty"`
}

// CohereToolResult represents a tool result
type CohereToolResult struct {
	Call    CohereToolCall   `json:"call"`
	Outputs map[string]interface{} `json:"outputs,omitempty"`
	Error   *CohereError     `json:"error,omitempty"`
}

// CohereToolCall represents a tool call
type CohereToolCall struct {
	Name       string                 `json:"name"`
	Parameters map[string]interface{} `json:"parameters"`
	ID         string                 `json:"id,omitempty"`
}

// CohereError represents an error response
type CohereError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// CohereResponse represents a Cohere API response
type CohereResponse struct {
	ResponseID  string              `json:"response_id"`
	Text        string              `json:"text"`
	GenerationID string             `json:"generation_id"`
	ChatHistory []CohereMessage     `json:"chat_history,omitempty"`
	FinishReason string             `json:"finish_reason,omitempty"`
	SearchQueries []CohereQuery      `json:"search_queries,omitempty"`
	SearchResults []CohereResult    `json:"search_results,omitempty"`
	Citations   []CohereCitation    `json:"citations,omitempty"`
	Documents   []CohereDocument    `json:"documents,omitempty"`
	Metrics     *CohereMetrics      `json:"metrics,omitempty"`
	ToolCalls   []CohereToolCall    `json:"tool_calls,omitempty"`
	ToolResults []CohereToolResult  `json:"tool_results,omitempty"`
}

// CohereQuery represents a search query
type CohereQuery struct {
	Text         string `json:"text"`
	GenerationID string `json:"generation_id,omitempty"`
}

// CohereResult represents a search result
type CohereResult struct {
	Connector    map[string]interface{} `json:"connector"`
	Document     map[string]interface{} `json:"document"`
	SearchQuery  map[string]interface{} `json:"search_query"`
}

// CohereCitation represents a citation
type CohereCitation struct {
	Start      int                  `json:"start"`
	End        int                  `json:"end"`
	Text       string               `json:"text"`
	Documents  []CohereCitationDoc  `json:"documents"`
}

// CohereCitationDoc represents a cited document
type CohereCitationDoc struct {
	ID string `json:"id"`
}

// CohereDocument represents a document
type CohereDocument struct {
	ID       string                 `json:"id"`
	Title    string                 `json:"title,omitempty"`
	Text     string                 `json:"text,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// CohereMetrics represents response metrics
type CohereMetrics struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// NewCohereConverter creates a new Cohere format converter
func NewCohereConverter() *CohereConverter {
	return &CohereConverter{
		BaseConverter: NewBaseConverter(),
	}
}

// ParseRequest parses a raw request body into a Cohere request structure
func (c *CohereConverter) ParseRequest(body []byte) (interface{}, error) {
	var req CohereRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return nil, fmt.Errorf("failed to parse Cohere request: %w", err)
	}
	return req, nil
}

// ConvertRequest converts a request to Cohere format
func (c *CohereConverter) ConvertRequest(req interface{}, targetFormat string) (interface{}, error) {
	// If the request is already in Cohere format, return as-is
	if cohereReq, ok := req.(CohereRequest); ok {
		return cohereReq, nil
	}

	// Convert from other formats to Cohere
	switch targetFormat {
	case "openai":
		return c.convertFromOpenAI(req)
	case "anthropic":
		return c.convertFromAnthropic(req)
	case "gemini":
		return c.convertFromGemini(req)
	default:
		return nil, fmt.Errorf("conversion to Cohere from %s not implemented", targetFormat)
	}
}

// ConvertResponse converts a response from Cohere format to another format
func (c *CohereConverter) ConvertResponse(resp interface{}, sourceFormat, targetFormat string) (interface{}, error) {
	// If response is already in the target format, return as-is
	if targetFormat == "cohere" {
		return resp, nil
	}

	// Convert from Cohere to other formats
	switch targetFormat {
	case "openai":
		return c.convertToOpenAI(resp)
	case "anthropic":
		return c.convertToAnthropic(resp)
	case "gemini":
		return c.convertToGemini(resp)
	default:
		return nil, fmt.Errorf("conversion from Cohere to %s not implemented", targetFormat)
	}
}

// ConvertStreamChunk converts streaming chunks between formats
func (c *CohereConverter) ConvertStreamChunk(chunk []byte, sourceFormat, targetFormat string) ([]byte, error) {
	if sourceFormat == targetFormat {
		return chunk, nil
	}

	// Parse Cohere streaming event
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

// DetectFormat attempts to detect if the request is in Cohere format
func (c *CohereConverter) DetectFormat(body []byte) (string, error) {
	var req map[string]interface{}
	if err := json.Unmarshal(body, &req); err != nil {
		return "", err
	}

	// Check for Cohere-specific fields
	if _, ok := req["message"]; ok {
		if _, ok := req["model"]; ok {
			return "cohere", nil
		}
	}

	return "", fmt.Errorf("not a Cohere format request")
}

// Helper methods for format conversions

func (c *CohereConverter) convertFromOpenAI(req interface{}) (CohereRequest, error) {
	// Implementation for converting OpenAI format to Cohere
	openaiReq, ok := req.(OpenAIRequest)
	if !ok {
		return CohereRequest{}, fmt.Errorf("invalid OpenAI request format")
	}

	cohereReq := CohereRequest{
		Model:    openaiReq.Model,
		Stream:   openaiReq.Stream,
		ChatHistory: []CohereMessage{},
	}

	// Copy generation config
	cohereReq.Temperature = openaiReq.Temperature
	cohereReq.MaxTokens = openaiReq.MaxTokens
	cohereReq.FrequencyPenalty = openaiReq.FrequencyPenalty
	cohereReq.PresencePenalty = openaiReq.PresencePenalty

	// Convert stop sequences
	if stop, ok := openaiReq.Stop.([]string); ok {
		cohereReq.Stop = stop
	} else if stop, ok := openaiReq.Stop.(string); ok {
		cohereReq.Stop = []string{stop}
	}

	// Convert messages to Cohere format
	// The last user message becomes the "message" field
	// Previous messages become "chat_history"
	if len(openaiReq.Messages) > 0 {
		lastMsg := openaiReq.Messages[len(openaiReq.Messages)-1]
		if lastMsg.Role == "user" {
			cohereReq.Message = lastMsg.Content.(string)
		}

		// Convert previous messages to chat history
		for i := 0; i < len(openaiReq.Messages)-1; i++ {
			msg := openaiReq.Messages[i]
			historyMsg := CohereMessage{
				Role:    msg.Role,
				Message: msg.Content.(string),
			}
			cohereReq.ChatHistory = append(cohereReq.ChatHistory, historyMsg)
		}
	}

	// Convert tools
	if len(openaiReq.Tools) > 0 {
		var tools []CohereTool
		for _, tool := range openaiReq.Tools {
			cohereTool := CohereTool{
				Name:        tool.Function.Name,
				Description: tool.Function.Description,
				Parameters:  tool.Function.Parameters,
			}
			tools = append(tools, cohereTool)
		}
		cohereReq.Tools = tools
	}

	return cohereReq, nil
}

func (c *CohereConverter) convertFromAnthropic(req interface{}) (CohereRequest, error) {
	// Implementation for converting Anthropic format to Cohere
	anthropicReq, ok := req.(AnthropicRequest)
	if !ok {
		return CohereRequest{}, fmt.Errorf("invalid Anthropic request format")
	}

	cohereReq := CohereRequest{
		Model:       anthropicReq.Model,
		Stream:      anthropicReq.Stream,
		ChatHistory: []CohereMessage{},
	}

	// Copy generation config
	cohereReq.Temperature = anthropicReq.Temperature
	cohereReq.P = anthropicReq.TopP

	// Convert max tokens
	if anthropicReq.MaxTokens > 0 {
		cohereReq.MaxTokens = &anthropicReq.MaxTokens
	}

	// Convert stop sequences
	cohereReq.Stop = anthropicReq.StopSequences

	// Convert messages
	if len(anthropicReq.Messages) > 0 {
		lastMsg := anthropicReq.Messages[len(anthropicReq.Messages)-1]
		if lastMsg.Role == "user" {
			if contentStr, ok := lastMsg.Content.(string); ok {
				cohereReq.Message = contentStr
			}
		}

		// Convert previous messages to chat history
		for i := 0; i < len(anthropicReq.Messages)-1; i++ {
			msg := anthropicReq.Messages[i]
			var content string
			if contentStr, ok := msg.Content.(string); ok {
				content = contentStr
			} else if contentList, ok := msg.Content.([]interface{}); ok && len(contentList) > 0 {
				if contentMap, ok := contentList[0].(map[string]interface{}); ok {
					if text, ok := contentMap["text"].(string); ok {
						content = text
					}
				}
			}

			historyMsg := CohereMessage{
				Role:    msg.Role,
				Message: content,
			}
			cohereReq.ChatHistory = append(cohereReq.ChatHistory, historyMsg)
		}
	}

	// Convert tools
	if len(anthropicReq.Tools) > 0 {
		var tools []CohereTool
		for _, tool := range anthropicReq.Tools {
			cohereTool := CohereTool{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  map[string]interface{}{
					"type": "object",
					"properties": tool.InputSchema,
				},
			}
			tools = append(tools, cohereTool)
		}
		cohereReq.Tools = tools
	}

	return cohereReq, nil
}

func (c *CohereConverter) convertFromGemini(req interface{}) (CohereRequest, error) {
	// Implementation for converting Gemini format to Cohere
	return CohereRequest{}, fmt.Errorf("Gemini to Cohere conversion not yet implemented")
}

func (c *CohereConverter) convertToOpenAI(resp interface{}) (interface{}, error) {
	// Implementation for converting Cohere response to OpenAI format
	cohereResp, ok := resp.(CohereResponse)
	if !ok {
		return nil, fmt.Errorf("invalid Cohere response format")
	}

	// Convert finish reason
	finishReason := "stop"
	switch cohereResp.FinishReason {
	case "MAX_TOKENS":
		finishReason = "length"
	case "COMPLETE":
		finishReason = "stop"
	case "ERROR":
		finishReason = "stop"
	case "ERROR_LIMIT":
		finishReason = "length"
	case "ERROR_TOOMANYREQUESTS":
		finishReason = "stop"
	case "ERROR_TIMEOUT":
		finishReason = "stop"
	}

	// Build chat history from response
	var messages []OpenAIMessage
	for _, historyMsg := range cohereResp.ChatHistory {
		openaiMsg := OpenAIMessage{
			Role:    historyMsg.Role,
			Content: historyMsg.Message,
		}
		messages = append(messages, openaiMsg)
	}

	// Add assistant response
	messages = append(messages, OpenAIMessage{
		Role:    "assistant",
		Content: cohereResp.Text,
	})

	promptTokens := 0
	outputTokens := 0
	if cohereResp.Metrics != nil {
		promptTokens = cohereResp.Metrics.InputTokens
		outputTokens = cohereResp.Metrics.OutputTokens
	}

	openaiResp := OpenAIResponse{
		ID:      cohereResp.ResponseID,
		Object:  "chat.completion",
		Created: 0, // Cohere doesn't provide timestamp
		Model:   "", // Model not in response
		Choices: []OpenAIChoice{
			{
				Index: 0,
				Message: OpenAIMessage{
					Role:    "assistant",
					Content: cohereResp.Text,
				},
				FinishReason: &finishReason,
			},
		},
		Usage: OpenAIUsage{
			PromptTokens:     promptTokens,
			CompletionTokens: outputTokens,
			TotalTokens:      promptTokens + outputTokens,
		},
	}

	return openaiResp, nil
}

func (c *CohereConverter) convertToAnthropic(resp interface{}) (interface{}, error) {
	// Implementation for converting Cohere response to Anthropic format
	cohereResp, ok := resp.(CohereResponse)
	if !ok {
		return nil, fmt.Errorf("invalid Cohere response format")
	}

	// Convert finish reason
	stopReason := "end_turn"
	switch cohereResp.FinishReason {
	case "MAX_TOKENS":
		stopReason = "max_tokens"
	case "COMPLETE":
		stopReason = "end_turn"
	case "ERROR":
		stopReason = "end_turn"
	case "ERROR_LIMIT":
		stopReason = "max_tokens"
	case "ERROR_TOOMANYREQUESTS":
		stopReason = "end_turn"
	case "ERROR_TIMEOUT":
		stopReason = "end_turn"
	}

	var inputTokens, outputTokens int
	if cohereResp.Metrics != nil {
		inputTokens = cohereResp.Metrics.InputTokens
		outputTokens = cohereResp.Metrics.OutputTokens
	}

	anthropicResp := AnthropicResponse{
		ID:      cohereResp.ResponseID,
		Type:    "message",
		Role:    "assistant",
		Content: []AnthropicContent{
			{
				Type: "text",
				Text: cohereResp.Text,
			},
		},
		StopReason: &stopReason,
		Usage: AnthropicUsage{
			InputTokens:  inputTokens,
			OutputTokens: outputTokens,
		},
	}

	return anthropicResp, nil
}

func (c *CohereConverter) convertToGemini(resp interface{}) (interface{}, error) {
	return nil, fmt.Errorf("Cohere to Gemini conversion not yet implemented")
}

func (c *CohereConverter) convertStreamEventToOpenAI(event map[string]interface{}) map[string]interface{} {
	// Convert Cohere streaming event to OpenAI format
	openaiEvent := map[string]interface{}{
		"id":      "cohere-stream",
		"object":  "chat.completion.chunk",
		"created": 0,
		"model":   "cohere-command",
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

	// Extract text from event
	if text, ok := event["text"].(string); ok {
		openaiEvent["choices"].([]map[string]interface{})[0]["delta"].(map[string]interface{})["content"] = text
	}

	// Check for finish reason
	if finishReason, ok := event["finish_reason"].(string); ok && finishReason != "" {
		var reason *string
		switch finishReason {
		case "COMPLETE":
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

	return openaiEvent
}

func (c *CohereConverter) convertStreamEventToAnthropic(event map[string]interface{}) map[string]interface{} {
	// Convert Cohere streaming event to Anthropic format
	anthropicEvent := map[string]interface{}{
		"type":  "content_block_delta",
		"index": 0,
		"delta": map[string]interface{}{
			"type": "text_delta",
		},
	}

	// Extract text from event
	if text, ok := event["text"].(string); ok {
		anthropicEvent["delta"].(map[string]interface{})["text"] = text
	}

	return anthropicEvent
}