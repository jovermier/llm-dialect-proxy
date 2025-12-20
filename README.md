# LLM Dialect Proxy

A lightweight, performant Go-based proxy that provides universal API format translation between different LLM providers. The proxy accepts requests in any upstream format and translates them to any downstream format, enabling seamless integration between incompatible LLM APIs.

## 🚀 Features

- **Universal Translation**: Convert between ANY LLM API formats (OpenAI ↔ Anthropic ↔ Gemini ↔ Cohere ↔ Custom)
- **Pattern-Based Routing**: Dynamic routing to multiple providers based on model name patterns
- **Bidirectional Support**: Both request and response translation
- **Streaming Support**: Full support for streaming responses
- **Stateless Design**: Horizontal scaling ready with no in-memory state
- **Performance Optimized**: < 5ms overhead for passthrough, < 50ms for format conversion
- **Format Detection**: Automatic format detection for incoming requests
- **Environment Configuration**: Simple environment variable-based configuration
- **Docker Ready**: Multi-stage Docker builds for production deployment
- **Kubernetes Ready**: Cloud-native with health checks and graceful shutdown

## 🏗️ Architecture

```
Any Upstream API → Proxy → Any Downstream API
      |               |               |
   Any Format    Format      Any Format
  (OpenAI/Anthropic/   Translation   (OpenAI/Anthropic/
   Custom/etc.)        (Go)          Custom/etc.)
```

## 🚦 Quick Start

### Using Docker

1. **Clone and build:**
```bash
git clone https://github.com/jovermier/llm-dialect-proxy.git
cd llm-dialect-proxy
make docker-build
```

2. **Set your API key:**
```bash
export OPENROUTER_API_KEY="sk-or-v1-your-key"
```

3. **Run the proxy:**
```bash
make docker-run
```

The proxy is now running at `http://localhost:8080`

### Using Docker Compose

```bash
# Set your API keys in .env file
echo "OPENROUTER_API_KEY=your-key" > .env

# Start with universal gateway configuration
make docker-compose-up
```

### From Source

```bash
# Install dependencies
make deps

# Build
make build

# Run with OpenRouter
export OPENROUTER_API_KEY="your-key"
make run
```

## 📝 Configuration

The proxy uses environment variables for configuration. The most important setting is `ROUTES`, which defines how requests are routed and converted.

### Basic Configuration

```bash
export PROXY_HOST="0.0.0.0"
export PROXY_PORT="8080"
export PROXY_READ_TIMEOUT="30s"
export PROXY_WRITE_TIMEOUT="30s"
```

### Routing Configuration

The `ROUTES` environment variable uses the format:
```
"pattern1::url1::key1::mapping1::upstream1::downstream1;pattern2::url2::..."
```

#### Fields:
- `pattern`: Model pattern (e.g., "gpt-*", "claude-*", "*")
- `url`: Destination URL (e.g., "https://api.openai.com/v1")
- `key`: API key handling ("passthrough", "ignored", "${ENV_VAR}", or actual key)
- `mapping`: Model name transformation (e.g., "{model}", "gpt-4", "claude-3-sonnet")
- `upstream`: Target provider format (openai, anthropic, gemini, cohere, generic)
- `downstream`: Source request format (openai, anthropic, gemini, cohere, generic, auto)

#### Example Configurations

**1. Universal Gateway (Accept any format, route to appropriate provider):**
```bash
export ROUTES="claude-3-*::https://api.anthropic.com/v1::${ANTHROPIC_API_KEY}::{model}::anthropic::anthropic;gpt-*::https://api.openai.com/v1::${OPENAI_API_KEY}::{model}::openai::openai;*::https://openrouter.ai/api/v1::passthrough::{model}::openai::openai"
```

**2. OpenRouter as Default:**
```bash
export ROUTES="*::https://openrouter.ai/api/v1::passthrough::{model}::openai::openai"
```

**3. Format Conversion (OpenAI format to Anthropic):**
```bash
export ROUTES="claude-*::https://api.anthropic.com/v1::${ANTHROPIC_API_KEY}::claude-3-sonnet::anthropic::openai"
```

**4. Local Models with Ollama:**
```bash
export ROUTES="local-*::http://localhost:11434/v1::ignored::llama2::openai::openai"
```

## 📚 Supported Formats

### OpenAI Format
- Chat Completions
- Function Calling
- Streaming
- Most OpenAI-compatible providers

### Anthropic Format
- Messages API
- Tool Use
- System Messages
- Streaming

### Gemini Format
- Contents API
- Function Calling
- Safety Settings
- Streaming

### Cohere Format
- Chat API
- Connectors
- RAG Support
- Streaming

### Generic Format
- Flexible JSON-based format
- Custom provider support
- Extensible structure

## 🔧 Usage Examples

### With OpenAI Client

```python
import openai

client = openai.OpenAI(
    api_key="your-openrouter-key",
    base_url="http://localhost:8080/v1"
)

response = client.chat.completions.create(
    model="anthropic/claude-3-sonnet",  # Routes to Anthropic
    messages=[{"role": "user", "content": "Hello!"}]
)
```

### With Anthropic Client

```python
import anthropic

client = anthropic.Anthropic(
    api_key="your-openrouter-key",
    base_url="http://localhost:8080"
)

response = client.messages.create(
    model="gpt-4",  # Routes to OpenAI with format conversion
    max_tokens=1024,
    messages=[{"role": "user", "content": "Hello!"}]
)
```

### With cURL

```bash
# OpenAI format request
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-key" \
  -d '{
    "model": "claude-3-sonnet",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

## 🐳 Docker Deployment

### Build Options

```bash
# Minimal build (~10MB)
make build-minimal

# Full build with optional features
make build-full

# Linux build
make build-linux

# Multi-architecture build
docker buildx build --platform linux/amd64,linux/arm64 -t llm-dialect-proxy:latest .
```

### Environment Variables

Create a `.env` file:

```bash
# API Keys
OPENROUTER_API_KEY=sk-or-v1-...
OPENAI_API_KEY=sk-proj-...
ANTHROPIC_API_KEY=sk-ant-...
GEMINI_API_KEY=AIza...

# Server Config
PROXY_HOST=0.0.0.0
PROXY_PORT=8080

# Routing
ROUTES=*::https://openrouter.ai/api/v1::passthrough::{model}::openai::openai
```

## ☸️ Kubernetes Deployment

### Deployment YAML

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: llm-proxy
spec:
  replicas: 3
  selector:
    matchLabels:
      app: llm-proxy
  template:
    spec:
      containers:
      - name: proxy
        image: llm-dialect-proxy:latest
        ports:
        - containerPort: 8080
        env:
        - name: OPENROUTER_API_KEY
          valueFrom:
            secretKeyRef:
              name: api-keys
              key: openrouter
        - name: ROUTES
          value: "*::https://openrouter.ai/api/v1::passthrough::{model}::openai::openai"
        resources:
          requests:
            memory: "32Mi"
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
```

## 📊 Performance

- **Passthrough Latency**: < 5ms overhead when source/target formats match
- **Conversion Latency**: < 50ms for format conversion
- **Memory Usage**: < 50MB for typical workloads
- **Throughput**: 10,000+ requests/second per instance
- **Scaling**: Stateless design supports unlimited horizontal scaling

## 🔍 Endpoints

- `POST /v1/chat/completions` - Chat completions (universal)
- `POST /v1/completions` - Text completions (universal)
- `GET /v1/models` - List available models
- `GET /health` - Health check
- `GET /ready` - Readiness check

## 🛠️ Development

### Setup

```bash
git clone https://github.com/jovermier/llm-dialect-proxy.git
cd llm-dialect-proxy
make deps
```

### Running Tests

```bash
# Run all tests
make test

# Run with coverage
make test-coverage

# Run with race detection
make test-race
```

### Building

```bash
# Development build
make build

# Production build
make release

# Cross-platform builds
make build-linux
```

### Code Quality

```bash
# Format code
make format

# Run linter
make lint

# Run all checks
make check
```

### Adding New Providers

1. Create a new converter in `internal/converter/`:
```go
type NewProviderConverter struct {
    *BaseConverter
}

func (c *NewProviderConverter) ParseRequest(body []byte) (interface{}, error) {
    // Parse provider-specific format
}

func (c *NewProviderConverter) ConvertRequest(req interface{}, targetFormat string) (interface{}, error) {
    // Convert to provider format
}
```

2. Register the converter in `registry.go`:
```go
r.Register("newprovider", &NewProviderConverter{})
```

3. Update the client to handle provider-specific headers.

## 🔐 Security

- No logs of request/response bodies by default
- API key passthrough or fixed key configuration
- Environment variable support for secrets
- Optional authentication middleware
- Security headers by default
- Non-root Docker user

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature-name`
3. Make your changes
4. Run tests: `make test`
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

- Create an issue on GitHub
- Check the [documentation](docs/)
- Join our [Discord community](https://discord.gg/...)

## 🗺️ Roadmap

- [ ] Advanced load balancing and failover
- [ ] Response caching
- [ ] Rate limiting
- [ ] Request analytics
- [ ] gRPC protocol support
- [ ] WebAssembly edge deployment
- [ ] Model optimization
- [ ] Multi-tenant support

## 📈 Metrics

If built with metrics support:

```bash
# Build with metrics
make build-full

# Access metrics
curl http://localhost:9090/metrics
```

Integration with Prometheus and Grafana supported via docker-compose:

```bash
# Start with metrics stack
docker-compose --profile metrics up -d
```

---

**Made with ❤️ for the LLM community**
