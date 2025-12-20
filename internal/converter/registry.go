package converter

import (
	"fmt"
	"log"
	"os"
)

// Registry manages all format converters
type Registry struct {
	converters map[string]FormatConverter
	logger     *log.Logger
}

// NewRegistry creates a new converter registry and registers built-in converters
func NewRegistry() *Registry {
	r := &Registry{
		converters: make(map[string]FormatConverter),
		logger:     log.New(os.Stdout, "[registry] ", log.LstdFlags),
	}

	// Register built-in converters
	r.Register("anthropic", &AnthropicConverter{})
	r.Register("openai", &OpenAIConverter{})
	r.Register("gemini", &GeminiConverter{})
	r.Register("cohere", &CohereConverter{})
	r.Register("generic", &GenericConverter{})

	r.logger.Println("Registered built-in converters: anthropic, openai, gemini, cohere, generic")
	return r
}

// Register registers a new format converter
func (r *Registry) Register(name string, converter FormatConverter) {
	r.converters[name] = converter
	r.logger.Printf("Registered converter: %s", name)
}

// GetConverter returns a converter by name
func (r *Registry) GetConverter(format string) (FormatConverter, error) {
	converter, exists := r.converters[format]
	if !exists {
		return nil, fmt.Errorf("unsupported format: %s", format)
	}
	return converter, nil
}

// ListFormats returns a list of all registered formats
func (r *Registry) ListFormats() []string {
	formats := make([]string, 0, len(r.converters))
	for format := range r.converters {
		formats = append(formats, format)
	}
	return formats
}

// FormatConverter defines the interface for all format converters
type FormatConverter interface {
	// ParseRequest parses the raw request body into a format-specific structure
	ParseRequest(body []byte) (interface{}, error)

	// ConvertRequest converts a request from one format to another
	ConvertRequest(req interface{}, targetFormat string) (interface{}, error)

	// ConvertResponse converts a response from one format to another
	ConvertResponse(resp interface{}, sourceFormat, targetFormat string) (interface{}, error)

	// ConvertStreamChunk converts streaming chunks between formats
	ConvertStreamChunk(chunk []byte, sourceFormat, targetFormat string) ([]byte, error)

	// DetectFormat attempts to detect the format of a request body
	DetectFormat(body []byte) (string, error)
}

// BaseConverter provides common functionality for all converters
type BaseConverter struct {
	logger *log.Logger
}

// NewBaseConverter creates a new base converter
func NewBaseConverter() *BaseConverter {
	return &BaseConverter{
		logger: log.New(os.Stdout, "[converter] ", log.LstdFlags),
	}
}