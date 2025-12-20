package converter

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
)

// UniversalConverter handles conversion between any two LLM API formats
type UniversalConverter struct {
	registry *Registry
	logger   *log.Logger
}

// NewUniversalConverter creates a new universal converter instance
func NewUniversalConverter() *UniversalConverter {
	return &UniversalConverter{
		registry: NewRegistry(),
		logger:   log.New(os.Stdout, "[universal-converter] ", log.LstdFlags),
	}
}

// Convert converts a request from one format to another
func (c *UniversalConverter) Convert(
	request interface{},
	fromFormat string,
	toFormat string,
) (interface{}, error) {
	// If formats are the same, no conversion needed
	if fromFormat == toFormat {
		c.logger.Printf("No conversion needed: %s -> %s", fromFormat, toFormat)
		return request, nil
	}

	c.logger.Printf("Converting request: %s -> %s", fromFormat, toFormat)

	// Get source format converter to parse the request if needed
	sourceConverter, err := c.registry.GetConverter(fromFormat)
	if err != nil {
		return nil, fmt.Errorf("failed to get source converter for %s: %w", fromFormat, err)
	}

	// Ensure request is in a standard format
	var parsedRequest interface{}
	switch req := request.(type) {
	case []byte:
		// Parse raw bytes
		parsedRequest, err = sourceConverter.ParseRequest(req)
		if err != nil {
			return nil, fmt.Errorf("failed to parse %s request: %w", fromFormat, err)
		}
	default:
		parsedRequest = req
	}

	// Get target format converter
	targetConverter, err := c.registry.GetConverter(toFormat)
	if err != nil {
		return nil, fmt.Errorf("failed to get target converter for %s: %w", toFormat, err)
	}

	// Convert the request
	convertedReq, err := targetConverter.ConvertRequest(parsedRequest, fromFormat)
	if err != nil {
		return nil, fmt.Errorf("failed to convert request from %s to %s: %w", fromFormat, toFormat, err)
	}

	c.logger.Printf("Successfully converted request: %s -> %s", fromFormat, toFormat)
	return convertedReq, nil
}

// ConvertResponse converts a response from one format to another
func (c *UniversalConverter) ConvertResponse(
	response interface{},
	fromFormat string,
	toFormat string,
) (interface{}, error) {
	// If formats are the same, no conversion needed
	if fromFormat == toFormat {
		c.logger.Printf("No response conversion needed: %s -> %s", fromFormat, toFormat)
		return response, nil
	}

	c.logger.Printf("Converting response: %s -> %s", fromFormat, toFormat)

	// Get target format converter
	converter, err := c.registry.GetConverter(toFormat)
	if err != nil {
		return nil, fmt.Errorf("failed to get converter for %s: %w", toFormat, err)
	}

	// Convert the response
	convertedResp, err := converter.ConvertResponse(response, fromFormat, toFormat)
	if err != nil {
		return nil, fmt.Errorf("failed to convert response from %s to %s: %w", fromFormat, toFormat, err)
	}

	c.logger.Printf("Successfully converted response: %s -> %s", fromFormat, toFormat)
	return convertedResp, nil
}

// ConvertStreamChunk converts streaming chunks between formats
func (c *UniversalConverter) ConvertStreamChunk(
	chunk []byte,
	fromFormat string,
	toFormat string,
) ([]byte, error) {
	// If formats are the same, no conversion needed
	if fromFormat == toFormat {
		return chunk, nil
	}

	// Get target format converter
	converter, err := c.registry.GetConverter(toFormat)
	if err != nil {
		return nil, fmt.Errorf("failed to get converter for %s: %w", toFormat, err)
	}

	// Convert the chunk
	convertedChunk, err := converter.ConvertStreamChunk(chunk, fromFormat, toFormat)
	if err != nil {
		return nil, fmt.Errorf("failed to convert stream chunk from %s to %s: %w", fromFormat, toFormat, err)
	}

	return convertedChunk, nil
}

// DetectFormat attempts to detect the format of a request body
func (c *UniversalConverter) DetectFormat(body []byte) (string, error) {
	// Try each registered converter to detect the format
	formats := c.registry.ListFormats()

	for _, format := range formats {
		converter, err := c.registry.GetConverter(format)
		if err != nil {
			continue
		}

		detected, err := converter.DetectFormat(body)
		if err == nil && detected != "" {
			c.logger.Printf("Detected format: %s", detected)
			return detected, nil
		}
	}

	// Try to detect from headers or common patterns
	detected := c.detectFromHeaders(body)
	if detected != "" {
		c.logger.Printf("Detected format from headers/patterns: %s", detected)
		return detected, nil
	}

	return "", fmt.Errorf("unable to detect request format")
}

// GetSupportedFormats returns a list of all supported formats
func (c *UniversalConverter) GetSupportedFormats() []string {
	return c.registry.ListFormats()
}

// RegisterCustomConverter registers a custom format converter
func (c *UniversalConverter) RegisterCustomConverter(name string, converter FormatConverter) {
	c.registry.Register(name, converter)
}

// detectFromHeaders attempts to detect format from headers or common patterns
func (c *UniversalConverter) detectFromHeaders(body []byte) string {
	bodyStr := string(body)

	// Quick pattern matching for common formats
	if strings.Contains(bodyStr, `"max_tokens"`) && strings.Contains(bodyStr, `"messages"`) {
		if strings.Contains(bodyStr, `"system"`) || strings.Contains(bodyStr, `"tool_choice"`) {
			return "anthropic"
		}
		return "openai"
	}

	if strings.Contains(bodyStr, `"contents"`) || strings.Contains(bodyStr, `"generationConfig"`) {
		return "gemini"
	}

	if strings.Contains(bodyStr, `"chat_history"`) || strings.Contains(bodyStr, `"prompt_truncation"`) {
		return "cohere"
	}

	// Check for provider field (generic format)
	var req map[string]interface{}
	if err := json.Unmarshal(body, &req); err == nil {
		if _, ok := req["provider"]; ok {
			return "generic"
		}
	}

	return ""
}

// ConvertToJSON converts any request/response to JSON bytes
func (c *UniversalConverter) ConvertToJSON(data interface{}) ([]byte, error) {
	return json.Marshal(data)
}

// ConvertFromJSON converts JSON bytes to a map for inspection
func (c *UniversalConverter) ConvertFromJSON(body []byte) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := json.Unmarshal(body, &result)
	return result, err
}

// ValidateFormat checks if a format is supported
func (c *UniversalConverter) ValidateFormat(format string) bool {
	_, err := c.registry.GetConverter(format)
	return err == nil
}

// GetFormatInfo returns information about a specific format
type FormatInfo struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Capabilities []string `json:"capabilities"`
}

func (c *UniversalConverter) GetFormatInfo(format string) (*FormatInfo, error) {
	converter, err := c.registry.GetConverter(format)
	if err != nil {
		return nil, err
	}

	info := &FormatInfo{
		Name: format,
	}

	// Set capabilities based on converter type
	switch converter.(type) {
	case *OpenAIConverter:
		info.Description = "OpenAI Chat Completion API format"
		info.Capabilities = []string{"chat", "streaming", "tools", "function_calling"}
	case *AnthropicConverter:
		info.Description = "Anthropic Claude API format"
		info.Capabilities = []string{"chat", "streaming", "tools", "system_messages"}
	case *GeminiConverter:
		info.Description = "Google Gemini API format"
		info.Capabilities = []string{"chat", "streaming", "tools", "safety_settings"}
	case *CohereConverter:
		info.Description = "Cohere API format"
		info.Capabilities = []string{"chat", "streaming", "connectors", "search"}
	case *GenericConverter:
		info.Description = "Generic/flexible JSON format"
		info.Capabilities = []string{"custom", "flexible", "passthrough"}
	default:
		info.Description = "Unknown format"
		info.Capabilities = []string{}
	}

	return info, nil
}

// GetAllFormatInfo returns information about all supported formats
func (c *UniversalConverter) GetAllFormatInfo() map[string]*FormatInfo {
	formats := c.registry.ListFormats()
	info := make(map[string]*FormatInfo)

	for _, format := range formats {
		if formatInfo, err := c.GetFormatInfo(format); err == nil {
			info[format] = formatInfo
		}
	}

	return info
}

// GetRegistry returns the internal registry for direct access
func (c *UniversalConverter) GetRegistry() *Registry {
	return c.registry
}