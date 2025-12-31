package converter

import (
	"testing"
)

func TestOpenAIConverter_ParseRequest(t *testing.T) {
	converter := &OpenAIConverter{
		BaseConverter: NewBaseConverter(),
	}

	tests := []struct {
		name        string
		input       string
		expectError bool
		validate    func(interface{}) bool
	}{
		{
			name: "Valid minimal request",
			input: `{
				"model": "gpt-4",
				"messages": [
					{"role": "user", "content": "Hello"}
				]
			}`,
			expectError: false,
			validate: func(req interface{}) bool {
				openaiReq, ok := req.(OpenAIRequest)
				if !ok {
					return false
				}
				return openaiReq.Model == "gpt-4" &&
					   len(openaiReq.Messages) == 1 &&
					   openaiReq.Messages[0].Role == "user"
			},
		},
		{
			name: "Valid request with all parameters",
			input: `{
				"model": "gpt-4",
				"messages": [
					{"role": "system", "content": "You are helpful"},
					{"role": "user", "content": "Hello"},
					{"role": "assistant", "content": "Hi there!"}
				],
				"max_tokens": 1000,
				"temperature": 0.7,
				"top_p": 0.9,
				"frequency_penalty": 0.1,
				"presence_penalty": 0.1,
				"stop": ["\n"],
				"stream": false,
				"user": "test-user"
			}`,
			expectError: false,
			validate: func(req interface{}) bool {
				openaiReq, ok := req.(OpenAIRequest)
				if !ok {
					return false
				}
				return openaiReq.Model == "gpt-4" &&
					   len(openaiReq.Messages) == 3 &&
					   openaiReq.MaxTokens != nil && *openaiReq.MaxTokens == 1000 &&
					   openaiReq.Temperature != nil && *openaiReq.Temperature == 0.7 &&
					   openaiReq.User == "test-user"
			},
		},
		{
			name: "Request with tools",
			input: `{
				"model": "gpt-4",
				"messages": [
					{"role": "user", "content": "What's the weather?"}
				],
				"tools": [
					{
						"type": "function",
						"function": {
							"name": "get_weather",
							"description": "Get current weather",
							"parameters": {
								"type": "object",
								"properties": {
									"location": {"type": "string"}
								}
							}
						}
					}
				],
				"tool_choice": "auto"
			}`,
			expectError: false,
			validate: func(req interface{}) bool {
				openaiReq, ok := req.(OpenAIRequest)
				if !ok {
					return false
				}
				return len(openaiReq.Tools) == 1 &&
					   openaiReq.Tools[0].Type == "function" &&
					   openaiReq.Tools[0].Function.Name == "get_weather"
			},
		},
		{
			name:        "Invalid JSON",
			input:       `{"model": "gpt-4", "messages": [`,
			expectError: true,
		},
		{
			name: "Missing required model field",
			input: `{
				"messages": [
					{"role": "user", "content": "Hello"}
				]
			}`,
			expectError: false, // ParseRequest doesn't validate required fields
		},
		{
			name: "Empty request",
			input:       `{}`,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := converter.ParseRequest([]byte(tt.input))

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if tt.validate != nil && !tt.validate(result) {
				t.Errorf("Validation failed for parsed request")
			}
		})
	}
}

func TestOpenAIConverter_ConvertResponse(t *testing.T) {
	converter := &OpenAIConverter{
		BaseConverter: NewBaseConverter(),
	}

	// Create a sample response from another format (e.g., Anthropic)
	anthropicResp := map[string]interface{}{
		"id":   "msg_123",
		"type": "message",
		"role": "assistant",
		"content": []map[string]interface{}{
			{
				"type": "text",
				"text": "Hello!",
			},
		},
	}

	tests := []struct {
		name         string
		sourceFormat string
		targetFormat string
		response     interface{}
		expectError  bool
	}{
		{
			name:         "Convert Anthropic to OpenAI",
			sourceFormat: "anthropic",
			targetFormat: "openai",
			response:     anthropicResp,
			expectError:  false,
		},
		{
			name:         "Same format conversion",
			sourceFormat: "openai",
			targetFormat: "openai",
			response: &OpenAIResponse{
				ID:     "chatcmpl-123",
				Object: "chat.completion",
				Model:  "gpt-4",
				Choices: []OpenAIChoice{
					{
						Index: 0,
						Message: OpenAIMessage{
							Role:    "assistant",
							Content: "Hello!",
						},
					},
				},
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := converter.ConvertResponse(tt.response, tt.sourceFormat, tt.targetFormat)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Errorf("Expected result but got nil")
			}
		})
	}
}

func TestOpenAIConverter_ConvertRequest(t *testing.T) {
	converter := &OpenAIConverter{
		BaseConverter: NewBaseConverter(),
	}

	// Create a sample request from another format
	anthropicReq := map[string]interface{}{
		"model": "claude-3",
		"max_tokens": 1000,
		"messages": []map[string]interface{}{
			{
				"role": "user",
				"content": "Hello",
			},
		},
	}

	tests := []struct {
		name         string
		sourceFormat string
		request      interface{}
		expectError  bool
	}{
		{
			name:         "Convert from Anthropic to OpenAI (not implemented)",
			sourceFormat: "anthropic",
			request:      anthropicReq,
			expectError:  true, // The convertFromAnthropic expects a specific type, not map[string]interface{}
		},
		{
			name:         "Convert from OpenAI to OpenAI (no conversion)",
			sourceFormat: "openai",
			request: OpenAIRequest{
				Model: "gpt-4",
				Messages: []OpenAIMessage{
					{Role: "user", Content: "Hello"},
				},
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := converter.ConvertRequest(tt.request, tt.sourceFormat)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Errorf("Expected result but got nil")
			}
		})
	}
}

func TestOpenAIConverter_DetectFormat(t *testing.T) {
	converter := &OpenAIConverter{
		BaseConverter: NewBaseConverter(),
	}

	tests := []struct {
		name        string
		input       string
		expectError bool
		expected    string
	}{
		{
			name: "Detect OpenAI format",
			input: `{
				"model": "gpt-4",
				"messages": [
					{"role": "user", "content": "Hello"}
				],
				"max_tokens": 1000
			}`,
			expectError: false,
			expected:    "openai",
		},
		{
			name: "Detect OpenAI with tools",
			input: `{
				"model": "gpt-4",
				"messages": [],
				"tools": [{"type": "function"}]
			}`,
			expectError: false,
			expected:    "openai",
		},
		{
			name:        "Non-OpenAI format",
			input:       `{"provider": "anthropic", "messages": []}`,
			expectError: true,
			expected:    "", // Should not detect as OpenAI
		},
		{
			name:        "Invalid JSON",
			input:       `invalid json`,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := converter.DetectFormat([]byte(tt.input))

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if result != tt.expected {
				t.Errorf("Expected format %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestOpenAIConverter_ConvertStreamChunk(t *testing.T) {
	converter := &OpenAIConverter{
		BaseConverter: NewBaseConverter(),
	}

	openaiChunk := `data: {"id": "chatcmpl-123", "choices": [{"delta": {"content": "Hello"}}]}`

	tests := []struct {
		name         string
		chunk        []byte
		sourceFormat string
		targetFormat string
		expectError  bool
	}{
		{
			name:         "Same format conversion",
			chunk:        []byte(openaiChunk),
			sourceFormat: "openai",
			targetFormat: "openai",
			expectError:  false,
		},
		{
			name:         "Convert from Anthropic",
			chunk:        []byte(`event: content_block_start\ndata: {"type": "content_block_start", "index": 0}`),
			sourceFormat: "anthropic",
			targetFormat: "openai",
			expectError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := converter.ConvertStreamChunk(tt.chunk, tt.sourceFormat, tt.targetFormat)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Errorf("Expected result but got nil")
			}
		})
	}
}

// Helper functions
func intPtr(i int) *int {
	return &i
}

func float64Ptr(f float64) *float64 {
	return &f
}

func stringPtr(s string) *string {
	return &s
}