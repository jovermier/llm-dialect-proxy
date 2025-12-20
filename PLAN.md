# Universal LLM API Translation Proxy - Comprehensive Implementation Plan

## Executive Summary

Building a lightweight, performant Go-based proxy that provides universal API format translation between different LLM providers. The proxy accepts requests in any upstream format and translates them to any downstream format, enabling seamless integration between incompatible LLM APIs.

## Architecture Overview

```
Any Upstream API → Proxy → Any Downstream API
      |               |               |
   Any Format    Format      Any Format
  (OpenAI/Anthropic/   Translation   (OpenAI/Anthropic/
   Custom/etc.)        (Go)          Custom/etc.)
```

## Key Features

1. **Universal Translation**: Convert between any LLM API formats
2. **Bidirectional Support**: Both request and response translation
3. **Dynamic Routing**: Pattern-based routing to multiple providers
4. **Format Registry**: Pluggable format converters
5. **Performance Optimized**: < 5ms passthrough for compatible formats

## Design Principles

1. **Stateless**: No in-memory state, can scale horizontally
2. **Simplicity First**: Minimal code, clear responsibilities
3. **Extensibility**: Easy to add new providers or features
4. **Performance**: Low latency, minimal memory footprint
5. **Maintainability**: Clean code structure, good separation of concerns
6. **Reliability**: Robust error handling, graceful degradation
7. **Cloud Native**: Designed for container orchestration

## Detailed Implementation Plan

### Phase 1: Foundation Architecture

#### 1.1 Project Structure
```
llm-proxy/
├── cmd/
│   └── proxy/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── proxy/
│   │   ├── server.go            # HTTP server setup
│   │   ├── handlers.go          # Request handlers
│   │   └── middleware.go        # HTTP middleware
│   ├── converter/
│   │   ├── registry.go          # Format converter registry
│   │   ├── anthropic.go         # Anthropic format converter
│   │   ├── openai.go            # OpenAI format converter
│   │   ├── gemini.go            # Gemini format converter
│   │   ├── cohere.go            # Cohere format converter
│   │   └── generic.go           # Generic/custom format support
│   ├── client/
│   │   └── client.go             # Generic HTTP client wrapper
│   └── logger/
│       └── logger.go            # Structured logging
├── pkg/
│   └── errors/
│       └── errors.go            # Custom error types
├── test/
│   ├── integration/
│   └── unit/
├── configs/
│   └── config.example.yaml      # Example configuration
├── Dockerfile
├── docker-compose.yml
├── go.mod
├── go.sum
├── Makefile                      # Build automation
└── README.md
```

#### 1.2 Configuration System
Using a flexible configuration approach:

```yaml
# configs/config.yaml
server:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 30s
  write_timeout: 30s

openrouter:
  base_url: "https://openrouter.ai/api/v1"
  api_key: "${OPENROUTER_API_KEY}"  # Environment variable
  default_model: "anthropic/claude-3.5-sonnet"
  timeout: 60s

logging:
  level: "info"
  format: "json"  # json or text
  include_request_body: false
  include_response_body: false

features:
  enable_metrics: true
  enable_cors: false
  enable_request_id: true
```

#### 1.3 Core Dependencies
```go
// go.mod
module github.com/youruser/llm-proxy

go 1.21

require (
    // HTTP server & routing
    github.com/gorilla/mux v1.8.0

    // HTTP client for upstream requests
    github.com/sashabaranov/go-openai v1.17.9  // OpenAI-compatible client
    github.com/google/go-querystring v1.1.2     // Query string handling

    // Testing (always useful)
    github.com/stretchr/testify v1.8.4

    // Optional dependencies (build tags):
    // github.com/spf13/viper v1.17.0          // config file support
    // github.com/prometheus/client_golang v1.17.0 // metrics
    // github.com/getsentry/sentry-go v1.24.1  // error tracking
    // github.com/sirupsen/logrus v1.9.3      // structured logging
)
```

### Phase 2: Core Components Implementation

#### 2.1 Configuration Management (`internal/config/config.go`)

**Core (always included):**
```go
type Config struct {
    Server    ServerConfig
    Routes    []RouteConfig  // Pattern-based routing
}

type ServerConfig struct {
    Host    string
    Port    int
    Timeout time.Duration
}

type RouteConfig struct {
    ModelPattern   string `json:"model_pattern"`    // Regex or wildcard (e.g., "gpt-*", "*")
    DestinationURL string `json:"destination_url"`  // Target provider URL
    APIKey         string `json:"api_key"`          // "passthrough" or actual key
    ModelMapping   string `json:"model_mapping"`    // How to transform model name
    UpstreamFormat string `json:"upstream_format"`  // Format of incoming requests
    DownstreamFormat string `json:"downstream_format"`// Format to send to downstream
}
```

**Optional config features (build tags):**
```go
//go:build config
// +build config

type Config struct {
    Server      ServerConfig
    OpenRouter  OpenRouterConfig
    Logging     LoggingConfig     `yaml:"logging,omitempty"`
    Features    FeaturesConfig    `yaml:"features,omitempty"`
    Models      []ModelConfig     `yaml:"models,omitempty"`
}
```

#### 2.2 Format Conversion Layer (`internal/converter/`)

**Universal Format Registry (`registry.go`):**
```go
// Registry manages all format converters
type Registry struct {
    converters map[string]FormatConverter
    logger     *log.Logger
}

func NewRegistry() *Registry {
    r := &Registry{
        converters: make(map[string]FormatConverter),
    }

    // Register built-in converters
    r.Register("anthropic", &AnthropicConverter{})
    r.Register("openai", &OpenAIConverter{})
    r.Register("gemini", &GeminiConverter{})
    r.Register("cohere", &CohereConverter{})
    r.Register("generic", &GenericConverter{})

    return r
}

func (r *Registry) Register(name string, converter FormatConverter) {
    r.converters[name] = converter
}

func (r *Registry) GetConverter(format string) (FormatConverter, error) {
    converter, exists := r.converters[format]
    if !exists {
        return nil, fmt.Errorf("unsupported format: %s", format)
    }
    return converter, nil
}

// FormatConverter defines the interface for all format converters
type FormatConverter interface {
    ParseRequest(body []byte) (interface{}, error)
    ConvertRequest(req interface{}, targetFormat string) (interface{}, error)
    ConvertResponse(resp interface{}, sourceFormat, targetFormat string) (interface{}, error)
    ConvertStreamChunk(chunk []byte, sourceFormat, targetFormat string) ([]byte, error)
}
```

**Format-Specific Models:**

**Anthropic Format (`anthropic.go`):**
```go
type AnthropicRequest struct {
    Model         string                    `json:"model"`
    MaxTokens     int                       `json:"max_tokens"`
    Messages      []AnthropicMessage       `json:"messages"`
    System        interface{}               `json:"system,omitempty"`
    Temperature   float64                   `json:"temperature,omitempty"`
    TopP          float64                   `json:"top_p,omitempty"`
    TopK          int                       `json:"top_k,omitempty"`
    StopSequences []string                  `json:"stop_sequences,omitempty"`
    Stream        bool                      `json:"stream,omitempty"`
    Tools         []AnthropicTool          `json:"tools,omitempty"`
    ToolChoice    interface{}               `json:"tool_choice,omitempty"`
}

type AnthropicMessage struct {
    Role    string      `json:"role"`
    Content interface{} `json:"content"`
}

type AnthropicTool struct {
    Name        string                 `json:"name"`
    Description string                 `json:"description,omitempty"`
    InputSchema map[string]interface{} `json:"input_schema"`
}
```

**OpenAI Format (`openai.go`):**
```go
type OpenAIRequest struct {
    Model            string                  `json:"model"`
    Messages         []OpenAIMessage        `json:"messages"`
    MaxTokens        int                     `json:"max_tokens,omitempty"`
    Temperature      float64                 `json:"temperature,omitempty"`
    TopP             float64                 `json:"top_p,omitempty"`
    FrequencyPenalty float64                 `json:"frequency_penalty,omitempty"`
    PresencePenalty  float64                 `json:"presence_penalty,omitempty"`
    Stop             interface{}             `json:"stop,omitempty"`
    Stream           bool                    `json:"stream,omitempty"`
    Tools            []OpenAITool           `json:"tools,omitempty"`
    ToolChoice       interface{}             `json:"tool_choice,omitempty"`
}

type OpenAIMessage struct {
    Role    string      `json:"role"`
    Content interface{} `json:"content"`
    Name    string      `json:"name,omitempty"`
    ToolCalls []OpenAIToolCall `json:"tool_calls,omitempty"`
}
```

**Gemini Format (`gemini.go`):**
```go
type GeminiRequest struct {
    Contents         []GeminiContent         `json:"contents"`
    GenerationConfig GeminiGenerationConfig  `json:"generationConfig,omitempty"`
    Tools            []GeminiTool            `json:"tools,omitempty"`
    ToolConfig       GeminiToolConfig        `json:"toolConfig,omitempty"`
    SafetySettings   []GeminiSafetySetting   `json:"safetySettings,omitempty"`
}

type GeminiContent struct {
    Role  string             `json:"role,omitempty"`
    Parts []GeminiPart       `json:"parts"`
}

type GeminiPart struct {
    Text         string                 `json:"text,omitempty"`
    FunctionCall map[string]interface{} `json:"functionCall,omitempty"`
    FunctionResponse map[string]interface{} `json:"functionResponse,omitempty"`
}
```

**Additional Formats (similar structures for):**
- **Cohere** (`cohere.go`) - Supports chat completion, generate, and rerank endpoints
- **Generic** (`generic.go`) - Flexible JSON-based format for custom providers

#### 2.3 Universal Conversion Interface (`converter.go`)
```go
// Universal converter that handles any format translation
type UniversalConverter struct {
    registry *Registry
    logger   *log.Logger
}

func NewUniversalConverter() *UniversalConverter {
    return &UniversalConverter{
        registry: NewRegistry(),
        logger:   log.New(os.Stdout, "[converter] ", log.LstdFlags),
    }
}

// Convert between any two formats
func (c *UniversalConverter) Convert(
    request interface{},
    fromFormat string,
    toFormat string,
) (interface{}, error) {
    // Get source format parser
    sourceConverter, err := c.registry.GetConverter(fromFormat)
    if err != nil {
        return nil, err
    }

    // Get target format converter
    targetConverter, err := c.registry.GetConverter(toFormat)
    if err != nil {
        return nil, err
    }

    // Convert the request
    return targetConverter.ConvertRequest(request, toFormat)
}

// Convert response back to client format
func (c *UniversalConverter) ConvertResponse(
    response interface{},
    fromFormat string,
    toFormat string,
) (interface{}, error) {
    converter, err := c.registry.GetConverter(toFormat)
    if err != nil {
        return nil, err
    }

    return converter.ConvertResponse(response, fromFormat, toFormat)
}

// Handle streaming chunks
func (c *UniversalConverter) ConvertStreamChunk(
    chunk []byte,
    fromFormat string,
    toFormat string,
) ([]byte, error) {
    converter, err := c.registry.GetConverter(toFormat)
    if err != nil {
        return nil, err
    }

    return converter.ConvertStreamChunk(chunk, fromFormat, toFormat)
}
```

#### 2.4 Generic HTTP Client (`internal/client/client.go`)
```go
// Generic HTTP client wrapper for any provider
type ProviderClient struct {
    client     *http.Client
    baseURL    string
    apiKey     string
    timeout    time.Duration
    headers    map[string]string
    logger     *log.Logger
}

func NewProviderClient(baseURL, apiKey string, timeout time.Duration) *ProviderClient {
    return &ProviderClient{
        client: &http.Client{
            Timeout: timeout,
            Transport: &http.Transport{
                MaxIdleConns:        100,
                MaxIdleConnsPerHost: 10,
                IdleConnTimeout:     90 * time.Second,
            },
        },
        baseURL: baseURL,
        apiKey:  apiKey,
        timeout: timeout,
        headers: make(map[string]string),
        logger:  log.New(os.Stdout, "[client] ", log.LstdFlags),
    }
}

func (c *ProviderClient) SetHeader(key, value string) {
    c.headers[key] = value
}

func (c *ProviderClient) SendRequest(
    ctx context.Context,
    endpoint string,
    body []byte,
    headers map[string]string,
) (*http.Response, error)

func (c *ProviderClient) SendStreamRequest(
    ctx context.Context,
    endpoint string,
    body []byte,
    headers map[string]string,
) (io.ReadCloser, error)
```

### Phase 3: HTTP Server Implementation

#### 3.1 Server Setup (`internal/proxy/server.go`)
```go
type Server struct {
    config     *config.Config
    clients    map[string]*ProviderClient  // One client per provider
    converter  *UniversalConverter        // Universal format converter
    logger     *log.Logger
    httpServer *http.Server
    // Note: No in-memory state for horizontal scaling
}

func NewServer(cfg *config.Config) (*Server, error) {
    server := &Server{
        config:    cfg,
        clients:   make(map[string]*ProviderClient),
        converter: NewUniversalConverter(),
        logger:    log.New(os.Stdout, "[server] ", log.LstdFlags),
    }

    // Initialize provider clients for each unique destination
    for _, route := range cfg.Routes {
        if _, exists := server.clients[route.DestinationURL]; !exists {
            client := NewProviderClient(
                route.DestinationURL,
                route.APIKey,
                cfg.Server.Timeout,
            )
            server.clients[route.DestinationURL] = client
        }
    }

    return server, nil
}

func (s *Server) Start(ctx context.Context) error
func (s *Server) Stop(ctx context.Context) error

// Route request based on pattern matching (exact matches first)
func (s *Server) findRoute(model string) (*RouteConfig, error) {
    // First try exact model matches
    for _, route := range s.config.Routes {
        if route.ModelPattern == model {
            return &route, nil
        }
    }

    // Then try pattern matches
    for _, route := range s.config.Routes {
        if matched, _ := filepath.Match(route.ModelPattern, model); matched {
            return &route, nil
        }
    }

    // Return default route (wildcard)
    for _, route := range s.config.Routes {
        if route.ModelPattern == "*" {
            return &route, nil
        }
    }

    return nil, fmt.Errorf("no matching route found for model: %s", model)
}

// Transform model name based on mapping template
func (s *Server) transformModel(model string, mapping string, route *RouteConfig) string {
    // Simple template variable replacement
    result := mapping
    result = strings.ReplaceAll(result, "{model}", model)

    // Extract base model name (without pattern)
    if route != nil {
        pattern := strings.TrimSuffix(route.ModelPattern, "*")
        if strings.HasPrefix(model, pattern) {
            baseModel := strings.TrimPrefix(model, pattern)
            result = strings.ReplaceAll(result, "{model_base}", baseModel)
        }
    }

    return result
}

// Resolve API key (passthrough or fixed)
func (s *Server) resolveAPIKey(route *RouteConfig, incomingKey string) string {
    switch route.APIKey {
    case "passthrough":
        return incomingKey
    case "ignored":
        return ""
    case "":
        return incomingKey
    default:
        // Check if it's an environment variable
        if strings.HasPrefix(route.APIKey, "${") && strings.HasSuffix(route.APIKey, "}") {
            envVar := strings.TrimPrefix(strings.TrimSuffix(route.APIKey, "}"), "${")
            return os.Getenv(envVar)
        }
        // Fixed API key
        return route.APIKey
    }
}

// Parse incoming request based on detected or configured format
func (s *Server) parseIncomingRequest(body []byte, format string) (interface{}, error) {
    converter, err := s.converter.registry.GetConverter(format)
    if err != nil {
        return nil, err
    }
    return converter.ParseRequest(body)
}

// Convert request to upstream format
func (s *Server) convertToUpstreamFormat(
    request interface{},
    fromFormat string,
    toFormat string,
) (interface{}, error) {
    // If formats are the same, no conversion needed
    if fromFormat == toFormat {
        return request, nil
    }

    return s.converter.Convert(request, fromFormat, toFormat)
}

// Convert response from upstream format
func (s *Server) convertFromUpstreamFormat(
    response interface{},
    fromFormat string,
    toFormat string,
) (interface{}, error) {
    // If formats are the same, no conversion needed
    if fromFormat == toFormat {
        return response, nil
    }

    return s.converter.ConvertResponse(response, fromFormat, toFormat)
}
```

**Stateless Design Considerations:**
- No in-memory caches or session storage
- Each request contains all needed information
- HTTP client is thread-safe for concurrent use
- Metrics (if enabled) push to external system (Prometheus)
- Logs are written to stdout for aggregation
- Configuration loaded at startup, not modified

**Performance Optimization:**
- When `upstream_format == downstream_format`, no format conversion needed
- Direct passthrough mode with < 5ms overhead
- Stream copying without buffering for identical formats
- Connection pooling with keep-alive

#### 3.2 Request Handlers (`handlers.go`)
```go
// Universal message handler for any format
func (s *Server) handleMessages(w http.ResponseWriter, r *http.Request) {
    // Detect incoming format from headers or default
    incomingFormat := r.Header.Get("Content-Type")
    if incomingFormat == "" {
        incomingFormat = "openai" // Default assumption
    }

    // Parse model name from request body to determine routing
    var body struct {
        Model string `json:"model"`
    }
    json.NewDecoder(r.Body).Decode(&body)

    // Find matching route
    route, err := s.findRoute(body.Model)
    if err != nil {
        http.Error(w, err.Error(), http.StatusNotFound)
        return
    }

    // Parse incoming request
    request, err := s.parseIncomingRequest(bodyBytes, incomingFormat)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // Convert to upstream format if needed
    upstreamReq, err := s.convertToUpstreamFormat(
        request,
        route.DownstreamFormat,
        route.UpstreamFormat,
    )
    // ...
}

func (s *Server) handleModels(w http.ResponseWriter, r *http.Request)
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request)
func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request)
```

#### 3.3 Middleware (`middleware.go`)

**Core middleware (always included):**
```go
func (s *Server) recoveryMiddleware(next http.Handler) http.Handler
func (s *Server) basicLogging(next http.Handler) http.Handler
```

**Optional middleware (build tags):**
```go
//go:build cors
// +build cors
func (s *Server) corsMiddleware(next http.Handler) http.Handler

//go:build metrics
// +build metrics
func (s *Server) metricsMiddleware(next http.Handler) http.Handler

//go:build tracing
// +build tracing
func (s *Server) requestIDMiddleware(next http.Handler) http.Handler
```

### Phase 4: Optional Features (Build Tags)

Use Go build tags to conditionally compile features:

```go
//go:build metrics
// +build metrics

package metrics

import "github.com/prometheus/client_golang/prometheus"

func InitMetrics() *Metrics {
    return &Metrics{
        RequestCounter: prometheus.NewCounter(...),
    }
}
```

#### 4.1 Metrics Collection (Optional)
```bash
# Build with metrics
go build -tags metrics -o proxy-metrics cmd/proxy/main.go

# Build minimal version
go build -o proxy cmd/proxy/main.go
```

#### 4.2 Dynamic Pattern-Based Routing

Universal configuration supporting any format combination:

**Example 1: Universal Gateway (Accept any format, route to appropriate provider)**
```yaml
# Accept any LLM API format and route to the appropriate provider
server:
  downstream_format: "auto"  # Auto-detect from request

routes:
  # Accept Anthropic format, send to Anthropic API
  - model_pattern: "claude-3-*"
    destination_url: "https://api.anthropic.com/v1"
    downstream_format: "anthropic"
    upstream_format: "anthropic"
    api_key: "passthrough"
    model_mapping: "{model}"

  # Accept OpenAI format, send to OpenAI
  - model_pattern: "gpt-*"
    destination_url: "https://api.openai.com/v1"
    downstream_format: "openai"
    upstream_format: "openai"
    api_key: "${OPENAI_API_KEY}"
    model_mapping: "{model}"

  # Accept Gemini format, convert to OpenAI for OpenRouter
  - model_pattern: "gemini-*"
    destination_url: "https://openrouter.ai/api/v1"
    downstream_format: "gemini"
    upstream_format: "openai"
    api_key: "passthrough"
    model_mapping: "google/{model}"

  # Accept any format, convert to OpenAI and send to OpenRouter
  - model_pattern: "*"
    destination_url: "https://openrouter.ai/api/v1"
    downstream_format: "auto"
    upstream_format: "openai"
    api_key: "passthrough"
    model_mapping: "{model}"
```

**Example 2: Format Normalization (Convert everything to one format)**
```yaml
# Convert all requests to Anthropic format for downstream service
server:
  downstream_format: "auto"

routes:
  # Convert OpenAI to Anthropic format
  - model_pattern: "gpt-*"
    destination_url: "https://api.anthropic.com/v1"
    downstream_format: "openai"
    upstream_format: "anthropic"
    api_key: "${ANTHROPIC_API_KEY}"
    model_mapping: "claude-3-sonnet"

  # Convert Gemini to Anthropic format
  - model_pattern: "gemini-*"
    destination_url: "https://api.anthropic.com/v1"
    downstream_format: "gemini"
    upstream_format: "anthropic"
    api_key: "${ANTHROPIC_API_KEY}"
    model_mapping: "claude-3-sonnet"

  # Convert Cohere to Anthropic format
  - model_pattern: "command-*"
    destination_url: "https://api.anthropic.com/v1"
    downstream_format: "cohere"
    upstream_format: "anthropic"
    api_key: "${ANTHROPIC_API_KEY}"
    model_mapping: "claude-3-sonnet"
```

**Example 3: Provider Abstraction (Single client format, multiple backends)**
```yaml
# Client always sends OpenAI format, proxy routes to various providers
server:
  downstream_format: "openai"

routes:
  # OpenAI format to actual OpenAI
  - model_pattern: "gpt-*"
    destination_url: "https://api.openai.com/v1"
    downstream_format: "openai"
    upstream_format: "openai"
    api_key: "${OPENAI_API_KEY}"
    model_mapping: "{model}"

  # OpenAI format to Anthropic (with conversion)
  - model_pattern: "claude-*"
    destination_url: "https://api.anthropic.com/v1"
    downstream_format: "openai"
    upstream_format: "anthropic"
    api_key: "${ANTHROPIC_API_KEY}"
    model_mapping: "{model}"

  # OpenAI format to Gemini (with conversion)
  - model_pattern: "gemini-proxy-*"
    destination_url: "https://generativelanguage.googleapis.com/v1beta"
    downstream_format: "openai"
    upstream_format: "gemini"
    api_key: "${GEMINI_API_KEY}"
    model_mapping: "gemini-pro"

  # OpenAI format to local Ollama
  - model_pattern: "local-*"
    destination_url: "http://localhost:11434/v1"
    downstream_format: "openai"
    upstream_format: "openai"
    api_key: "ignored"
    model_mapping: "{model}"
```

**Example 4: Multi-Provider Load Balancing**
```yaml
# Route requests across multiple providers with format conversion
server:
  downstream_format: "auto"

routes:
  # Primary: Route to OpenRouter
  - model_pattern: "llm-*"
    destination_url: "https://openrouter.ai/api/v1"
    downstream_format: "auto"
    upstream_format: "openai"
    api_key: "passthrough"
    model_mapping: "{model}"

  # Backup: Route to Anthropic directly for Claude models
  - model_pattern: "claude-backup-*"
    destination_url: "https://api.anthropic.com/v1"
    downstream_format: "anthropic"
    upstream_format: "anthropic"
    api_key: "${ANTHROPIC_API_KEY}"
    model_mapping: "{model}"

  # Fallback: Local models
  - model_pattern: "fallback-*"
    destination_url: "http://localhost:11434/v1"
    downstream_format: "openai"
    upstream_format: "openai"
    api_key: "ignored"
    model_mapping: "llama2"
```

**Wildcards and Patterns:**
- `*` matches any sequence
- `claude-*` matches claude-3-sonnet, claude-3-haiku, etc.
- `*-turbo` matches gpt-4-turbo, claude-instant-turbo
- Regular expressions also supported

**Model Mapping Variables:**
- `{model}` - Original model name
- `{model_base}` - Model without pattern match
- Custom transformations supported

**Environment Variables:**
```bash
# API Keys
OPENROUTER_API_KEY=sk-or-v1-...        # Default for passthrough
OPENAI_API_KEY=sk-proj-...             # For OpenAI direct
ANTHROPIC_API_KEY=sk-ant-...           # For Anthropic direct
GEMINI_ROUTER_KEY=AIza...             # Fixed key for Gemini

# Server Config
PROXY_HOST=0.0.0.0
PROXY_PORT=8080
```

### Phase 5: Testing Strategy

#### 5.1 Unit Tests
- Format conversion tests
- Configuration validation tests
- Error handling tests
- Mock OpenRouter client tests

#### 5.2 Integration Tests
- End-to-end request flow
- Real OpenRouter API integration
- Claude Code compatibility tests

#### 5.3 Performance Tests
- Load testing with concurrent requests
- Memory usage profiling
- Latency measurements

### Phase 6: Deployment & Operations

#### 6.1 Docker Configuration
```dockerfile
# Multi-stage build
FROM golang:1.21-alpine AS builder
# Build stage

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/
COPY --from=builder /app/proxy .
EXPOSE 8080
CMD ["./proxy"]
```

#### 6.2 Kubernetes Deployment (Stateless Architecture)
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: openrouter-proxy
spec:
  replicas: 10  # Can scale horizontally based on load
  selector:
    matchLabels:
      app: openrouter-proxy
  template:
    spec:
      containers:
      - name: proxy
        image: openrouter-proxy:latest
        ports:
        - containerPort: 8080
        env:
        - name: OPENROUTER_API_KEY
          valueFrom:
            secretKeyRef:
              name: openrouter-secrets
              key: api-key
        - name: OPENAI_API_KEY
          valueFrom:
            secretKeyRef:
              name: openai-secrets
              key: api-key
        - name: ANTHROPIC_API_KEY
          valueFrom:
            secretKeyRef:
              name: anthropic-secrets
              key: api-key
        - name: GEMINI_ROUTER_KEY
          valueFrom:
            secretKeyRef:
              name: gemini-secrets
              key: api-key
        resources:
          requests:
            memory: "32Mi"  # Very lightweight
            cpu: "10m"
          limits:
            memory: "64Mi"
            cpu: "100m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 1
---
apiVersion: v1
kind: Service
metadata:
  name: openrouter-proxy-service
spec:
  selector:
    app: openrouter-proxy
  ports:
  - port: 80
    targetPort: 8080
  type: LoadBalancer
```

**Kubernetes Scaling Features:**
- **Horizontal Pod Autoscaler (HPA)** ready
- No statefulsets required - fully stateless
- Can run behind any ingress/controller
- Logs aggregated via fluentd/fluent-bit
- Metrics scraped by Prometheus
- Graceful shutdown handling

### Phase 7: Monitoring & Observability

#### 7.1 Logging Strategy
- Structured JSON logging
- Request correlation IDs
- Log levels: debug, info, warn, error
- Sensitive data filtering

#### 7.2 Metrics & Alerting
- Request rate and latency
- Error rates by type
- Resource utilization
- Custom business metrics

#### 7.3 Health Checks
- Liveness probe: simple endpoint
- Readiness probe: checks OpenRouter connectivity
- Health check metrics aggregation

## Implementation Timeline

### Week 1: Core MVP (Minimal Viable Product)
- [ ] Project setup with basic structure
- [ ] Simple environment-based configuration
- [ ] Basic HTTP server with essential middleware
- [ ] Format conversion (Anthropic ↔ OpenAI)
- [ ] OpenRouter client integration
- [ ] Basic streaming support
- [ ] Docker container
- **Result**: Working proxy in ~500 lines of code

### Week 2: Optional Features (as needed)
- [ ] Add build tags for optional features
- [ ] Metrics collection (if monitoring needed)
- [ ] Advanced configuration (if complex deployment)
- [ ] Additional middleware (CORS, tracing)
- [ ] Comprehensive testing

### Build Examples:
```bash
# Minimal proxy (~10MB Docker image)
go build -o proxy cmd/proxy/main.go

# With metrics support
go build -tags metrics -o proxy-with-metrics cmd/proxy/main.go

# Full featured
go build -tags "metrics,config,cors,tracing" -o proxy-full cmd/proxy/main.go
```

## Success Criteria

1. **Universal Compatibility**: Translate between ANY LLM API formats (OpenAI ↔ Anthropic ↔ Gemini ↔ Cohere ↔ Custom)
2. **Performance**:
   - < 5ms overhead for passthrough (same format)
   - < 50ms overhead for format conversion
   - < 50MB memory usage
3. **Reliability**: 99.9% uptime, graceful error handling
4. **Maintainability**: > 80% test coverage, clear documentation
5. **Flexibility**: Easy to add new providers or features
6. **Scalability**: Stateless design supports unlimited horizontal scaling
7. **Cloud Native**: Ready for Kubernetes deployment with HPA

## Future Enhancements

1. **Advanced Routing**: Load balancing, A/B testing, failover
2. **Caching**: Response caching for identical requests
3. **Rate Limiting**: User-based or token-based limits
4. **Analytics**: Request analytics and reporting
5. **WebAssembly**: Compile to WASM for edge deployment
6. **Protocol Support**: gRPC, WebSocket, and other protocols
7. **Model Optimization**: Request batching, prompt optimization
8. **Multi-Tenancy**: Organization-based routing and billing

## Risks & Mitigations

1. **API Changes**: Regular updates to track provider API changes
2. **Rate Limits**: Implement client-side rate limiting
3. **Security**: Regular dependency updates, security scanning
4. **Scalability**: Design for horizontal scaling from the start
5. **Format Drift**: Automated testing to ensure translation accuracy
6. **Provider Lock-in**: Universal format registry prevents vendor lock-in