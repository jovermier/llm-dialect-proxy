# LLM Dialect Proxy - AI Assistant Context

## Project Overview

The LLM Dialect Proxy is a high-performance Go-based universal proxy service that translates between different LLM API formats (OpenAI, Anthropic, Google Gemini, Cohere, and custom providers). It acts as a middleware layer enabling seamless integration between incompatible LLM APIs.

## Architecture

```
Client → llm-dialect-proxy → llm-gateway → Actual Provider (OpenRouter, Anthropic, OpenAI, etc.)
                           │
                           ▼
                       Redis (thought_signature cache)
```

- **llm-dialect-proxy**: Universal API format translation, pattern-based routing, thought signature support
- **llm-gateway**: Provider routing, authentication, rate limiting (LiteLLM implementation)
- **Providers**: OpenRouter, Google, Anthropic, OpenAI, Cohere, and any OpenAI-compatible endpoint
- **Redis**: Caches thought signatures for Gemini function calls

## External Systems: llm-dialect-proxy (Flux Deployment)

### Overview
The LLM Dialect Proxy is deployed as a universal translator service that converts between different LLM API formats (OpenAI, Anthropic, Google, Cohere) before forwarding to the main llm-gateway. All traffic ultimately routes through LiteLLM for quota tracking.

### Access URLs
- External: `https://llm-dialect-proxy.dev1.hahomelabs.com`
- Internal: `http://llm-dialect-proxy.llm-gateway.svc.cluster.local:8080`
- Health: `/health`, `/ready`, Metrics: `/metrics`

### Request Format
Send requests in any supported format. The proxy auto-detects and converts:
- OpenAI: `/v1/chat/completions`
- Anthropic: `/v1/messages`
- Google: Format-specific endpoints

### Model Routing
Use model patterns to specify provider:
- `large` → Google
- `google/*` → Google models
- `anthropic/*` → Anthropic models
- `openai/*` → OpenAI models
- Default (*) → OpenAI

### Gotchas
- ALL requests route to llm-gateway regardless of provider
- Default response format is Anthropic
- 30s timeout enforced by VirtualService
- Use internal service URL from cluster pods

### Service Interaction Flow

1. **Client Request** → llm-dialect-proxy (format translation)
2. **Dialect Proxy** → llm-gateway.hahomelabs.com (routing)
3. **LLM Gateway** → Actual Provider (OpenRouter/Z.ai)

The dialect proxy simplifies client integration by accepting any LLM API format and converting it to a standard format before forwarding to LiteLLM.

### Request Flow

```
Client Request → Parse/ Detect Format → Find Route → Convert Format → Forward to Provider → Convert Response → Return to Client
```

1. Incoming request hits universal handler
2. Model name extracted from request body
3. Route found based on model pattern matching
4. Request format detected or configured
5. Request parsed and converted to upstream format
6. Model name transformed based on mapping rules
7. Request forwarded to provider with resolved API key
8. Response converted back to downstream format if needed
9. Response returned to client

## Status & Reality Check

### ✅ Production State

- **Deployed Version**: v2.0 (`thought-signature-v2` tag) - simple-proxy
- **Deployment Location**: Kubernetes namespace `llm-gateway` (with Istio injection enabled)
- **Service URL**: `https://llm-dialect-proxy.dev1.hahomelabs.com`
- **Status**: Stable, handling production traffic
- **Replicas**: 2 (horizontal scaling supported)
- **Resource Limits**: 64Mi memory, 100m CPU
- **Security Context**: Non-root user (UID 1000), read-only root filesystem
- **Monitoring**: Prometheus scraping via PodMonitor

### ✅ Available but Undeployed

- **Version**: v5+ (`cmd/proxy/main.go`) - Full-featured proxy with thought_signature support
- **Status**: Ready for deployment when Gemini function calling is needed
- **Key Addition**: Redis-based thought signature caching

## Implementation Status

### ✅ Fully Implemented Features

| Feature                        | Location                                                                | Status                            |
| ------------------------------ | ----------------------------------------------------------------------- | --------------------------------- |
| **Core Proxy Service**         | [`cmd/proxy/main.go`](cmd/proxy/main.go)                                | Production-ready                  |
| **Simple Proxy Service**       | [`cmd/simple-proxy/main.go`](cmd/simple-proxy/main.go)                  | Currently deployed (v2.0)         |
| **API Format Converters**      | [`internal/converter/`](internal/converter/)                            | OpenAI, Anthropic, Gemini, Cohere |
| **thought_signature Support**  | [`internal/converter/gemini.go:299`](internal/converter/gemini.go#L299) | Fully functional with Redis cache |
| **Configuration Management**   | [`internal/config/config.go`](internal/config/config.go)                | YAML file & ENV vars              |
| **Health/Readiness Endpoints** | [`internal/proxy/handlers.go`](internal/proxy/handlers.go)              | `/health`, `/ready`               |
| **Streaming Support**          | [`internal/proxy/handlers.go`](internal/proxy/handlers.go)              | Full streaming support            |
| **Docker Support**             | [`Dockerfile`](Dockerfile)                                              | Multi-stage builds                |
| **Kubernetes Deployment**      | `/home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/`             | Flux GitOps ready                 |

### ❌ Missing Features

| Feature               | Impact                                         |
| --------------------- | ---------------------------------------------- |
| **Test Suite**        | No automated tests - high risk for regressions |
| **CI/CD Pipeline**    | Manual builds only - slower deployment         |
| **Metrics/Telemetry** | No observability - hard to debug issues        |
| **Rate Limiting**     | No protection against abuse                    |
| **Request Logging**   | No audit trail                                 |
| **Circuit Breaker**   | No fault tolerance                             |

## Key Files Map

### Core Application

- **Main Proxy**: [`cmd/proxy/main.go`](cmd/proxy/main.go) - Full-featured version with thought_signature support
- **Simple Proxy**: [`cmd/simple-proxy/main.go`](cmd/simple-proxy/main.go) - Currently deployed v2.0 version
- **Echo Server**: [`cmd/echo-server/main.go`](cmd/echo-server/main.go) - Testing utility

### Internal Modules

- **Configuration**: [`internal/config/config.go`](internal/config/config.go) - YAML and environment config handling
- **HTTP Client**: [`internal/client/client.go`](internal/client/client.go) - Generic HTTP client with provider support
- **Server**: [`internal/proxy/server.go`](internal/proxy/server.go) - HTTP server setup and middleware
- **Handlers**: [`internal/proxy/handlers.go`](internal/proxy/handlers.go) - Request/response processing
- **Middleware**: [`internal/proxy/middleware.go`](internal/proxy/middleware.go) - HTTP middleware chain

### Format Converters

- **Registry**: [`internal/converter/registry.go`](internal/converter/registry.go) - Converter registration and lookup
- **OpenAI**: [`internal/converter/openai.go`](internal/converter/openai.go) - OpenAI format converter
- **Anthropic**: [`internal/converter/anthropic.go`](internal/converter/anthropic.go) - Anthropic format converter
- **Gemini**: [`internal/converter/gemini.go`](internal/converter/gemini.go) - Gemini format with thought_signature support
- **Cohere**: [`internal/converter/cohere.go`](internal/converter/cohere.go) - Cohere format converter
- **Generic**: [`internal/converter/generic.go`](internal/converter/generic.go) - Generic/fallback converter

### Caching Layer

- **Thought Signature Cache**: [`internal/cache/thought_signature.go`](internal/cache/thought_signature.go) - Interface definition
- **Redis Implementation**: [`internal/cache/redis.go`](internal/cache/redis.go) - Redis-based caching

### Configuration & Deployment

- **Dockerfile**: [`Dockerfile`](Dockerfile) - Multi-stage production build
- **Docker Compose**: [`docker-compose.yml`](docker-compose.yml) - Local development setup
- **Example Config**: [`configs/config.example.yaml`](configs/config.example.yaml) - Complete configuration example
- **Build Automation**: [`Makefile`](Makefile) - Build, test, and deployment commands
- **Flux Configs**: `/home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/` - GitOps deployment manifests

## Truth Sources

### Internal Documentation

1. **Implementation Summary**: [`IMPLEMENTATION_SUMMARY.md`](IMPLEMENTATION_SUMMARY.md) - Complete feature overview
2. **Deployment Guide**: [`DEPLOYMENT.md`](DEPLOYMENT.md) - Kubernetes deployment details
3. **Thought Signature Implementation**: [`THOUGHT_SIGNATURE_IMPLEMENTATION.md`](THOUGHT_SIGNATURE_IMPLEMENTATION.md) - Technical details
4. **Project Plan**: [`PLAN.md`](PLAN.md) - Comprehensive architecture and planning

### External References

1. **Gemini Thought Signatures**: [Google AI Documentation](https://ai.google.dev/gemini-api/docs/thought-signatures.md.txt)
2. **Google Cloud Thought Signatures**: [GitHub Notebook](https://github.com/GoogleCloudPlatform/generative-ai/blob/main/gemini/thinking/intro_thought_signatures.ipynb)
3. **What is Thought Signature in Gemini 3 Pro**: [SimpleMetrics Article](https://simplemetrics.xyz/what-is-thought-signature-in-gemini-3-pro/)
4. **LiteLLM Gateway**: [Official Documentation](https://docs.litellm.ai/)

## Environment Variables & Configuration

### Required Environment Variables

```bash
# Primary configuration file
CONFIG_FILE=/app/config/config.yaml

# Fallback routing configuration (if CONFIG_FILE not found)
# Format: "pattern::url::key::mapping::upstream::downstream;pattern2::..."
ROUTES="*::https://llm-gateway.hahomelabs.com::passthrough::{model}::openai::openai"

# Server configuration
PROXY_HOST=0.0.0.0
PROXY_PORT=8080
PROXY_READ_TIMEOUT=30s
PROXY_WRITE_TIMEOUT=30s

# Redis (required for thought_signature caching)
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

### Secrets Management

**Important**: The proxy uses passthrough authentication and does NOT need API key secrets.

**API Key Flow**:

- Client sends API key in request header (e.g., `Authorization: Bearer <key>`)
- Proxy forwards the API key unchanged to llm-gateway
- llm-gateway handles provider authentication and routing

**Redis Password** (if needed):

- `redis-password` - Redis authentication (only if Redis requires authentication)

**No Kubernetes secrets needed for API keys** - the proxy is stateless and just forwards client keys.

### Configuration File Format

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 30s
  write_timeout: 30s

routes:
  - model_pattern: "large"
    destination_url: "https://llm-gateway.hahomelabs.com"
    api_key: "passthrough"
    model_mapping: "{model}"
    upstream_format: "openai"
    downstream_format: "openai"
  - model_pattern: "medium"
    destination_url: "https://llm-gateway.hahomelabs.com"
    api_key: "passthrough"
    model_mapping: "{model}"
    upstream_format: "anthropic"
    downstream_format: "anthropic"
```

## Development Workflow

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- Redis (for thought_signature feature)
- kubectl (for Kubernetes deployment)

### Local Development

```bash
# Quick start
make quick-start

# Install dependencies
make deps

# Build locally
make build

# Run with development configuration
make run-dev

# Run with local Ollama
make dev-ollama

# Docker development
docker-compose up -d
docker-compose logs -f
```

### Testing

**Current Test Status**
No unit tests exist in the codebase. Testing is done manually via integration tests.

```bash
# Test commands (exist but have no tests to run)
make test           # Run Go tests (currently none)
make test-coverage  # Generate coverage report
make test-race      # Run with race detection

# Manual testing examples
# Test deployment
curl -X POST https://llm-dialect-proxy.dev1.hahomelabs.com/openai \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_API_KEY" \
  -d '{"model":"large","messages":[{"role":"user","content":"Hello"}]}'

# Test with Anthropic format
curl -X POST https://llm-dialect-proxy.dev1.hahomelabs.com/anthropic \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_API_KEY" \
  -d '{
    "model": "large",
    "max_tokens": 100,
    "messages": [{"role": "user", "content": "What is 2+2?"}]
  }'
```

### Testing with Dialect Proxy

```bash
# Example: Anthropic format
curl -X POST https://llm-dialect-proxy.dev1.hahomelabs.com/v1/messages \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer sk-app-username" \
  -d '{
    "model": "google/gemini-pro",
    "max_tokens": 100,
    "messages": [{"role": "user", "content": "Hello"}]
  }'

# OpenAI format
curl -X POST https://llm-dialect-proxy.dev1.hahomelabs.com/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer sk-app-username" \
  -d '{
    "model": "large",
    "messages": [{"role": "user", "content": "Hello"}]
  }'
```

### Build & Deployment

```bash
# Standard build
make build

# Production builds
make build-linux
make release

# Docker builds
make docker-build
# For Flux production, push to Harbor
docker build -t harbor.hahomelabs.com/llm-dialect-proxy/llm-dialect-proxy:version .

# Deploy to Kubernetes (DO NOT USE GIT COMMITS)
# Build the application
make build

# Build and push Docker image to Harbor
docker build -t harbor.hahomelabs.com/llm-dialect-proxy/llm-dialect-proxy:version .
docker push harbor.hahomelabs.com/llm-dialect-proxy/llm-dialect-proxy:version

# Apply configuration directly with kubectl
kubectl apply -f /home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/

# Verify deployment
kubectl rollout status deployment/llm-dialect-proxy -n llm-gateway
kubectl logs -n llm-gateway -l app=llm-dialect-proxy -c llm-dialect-proxy --tail=20
```

### Flux GitOps Deployment

The proxy is deployed using Flux GitOps with the following structure:

**Configuration Location**: `/home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/`

**Key Flux Resources**:

- `deployment.yaml` - Main deployment configuration
- `service.yaml` - Kubernetes service definition
- `virtualservice.yaml` - Istio routing configuration
- `config.yaml` - ConfigurationMap with routing rules
- `redis.yaml` - Redis deployment for thought signatures
- `podmonitor.yaml` - Prometheus monitoring
- `kustomization.yaml` - Flux resource list

**Pre-Deployment Requirements**:

1. Build and push Docker image to Harbor: `harbor.hahomelabs.com/llm-dialect-proxy/llm-dialect-proxy:tag`
2. Update image tag in deployment.yaml
3. Apply configuration with kubectl (no git commits needed)

**Note**: No API keys are stored in 1Password for this proxy - it uses passthrough authentication.

**Post-Deployment Verification**:

```bash
# Check pod status
kubectl get pods -n llm-gateway -l app=llm-dialect-proxy

# Check metrics collection
kubectl get servicemonitor -n llm-gateway

# Verify Istio routing
kubectl get virtualservice -n llm-gateway

# Check thought signature cache
kubectl exec -it deployment/redis -n llm-gateway -- redis-cli
> KEYS "thought_signature:*"
```

### Service Health and Monitoring

**Health Check URLs**:

- Health Endpoint: https://llm-dialect-proxy.dev1.hahomelabs.com/health
- Metrics Endpoint: https://llm-dialect-proxy.dev1.hahomelabs.com/metrics

**Verification Commands**:

```bash
# Check service health
curl -f https://llm-dialect-proxy.dev1.hahomelabs.com/health

# Check metrics endpoint (Prometheus format)
curl https://llm-dialect-proxy.dev1.hahomelabs.com/metrics

# Port forward for local testing
kubectl port-forward -n llm-gateway svc/llm-dialect-proxy 8080:80
# Then access: http://localhost:8080/health
```

## Key Implementation Details

### thought_signature Implementation

Thought signatures are automatically handled for Gemini models:

**What are Thought Signatures?**
Thought signatures are a feature in Gemini models that capture the model's internal reasoning process during function calling. They help maintain context and reasoning consistency across multi-turn conversations with function calls.

**Implementation Details:**

1. **Extraction**: Extracted from tool call responses
2. **Caching**: Stored in Redis with conversation ID as key
3. **Preservation**: Re-injected in subsequent requests to the same conversation
4. **Separation**: Never included in user-facing responses

**Files**: [`internal/converter/gemini.go`](internal/converter/gemini.go), [`internal/cache/thought_signature.go`](internal/cache/thought_signature.go)

**Status:**

- ✅ Implemented and functional
- ✅ Correctly separates internal reasoning from user responses
- ✅ Available for use when needed

### Format Conversion

Each provider has a dedicated converter:

- **OpenAI**: [`internal/converter/openai.go`](internal/converter/openai.go)
- **Anthropic**: [`internal/converter/anthropic.go`](internal/converter/anthropic.go)
- **Gemini**: [`internal/converter/gemini.go`](internal/converter/gemini.go)
- **Cohere**: [`internal/converter/cohere.go`](internal/converter/cohere.go)
- **Generic**: [`internal/converter/generic.go`](internal/converter/generic.go)

### Routing Logic

Routes are matched based on model patterns:

- Exact matches take precedence
- Wildcards (`*`) match anything
- Regex patterns supported for complex matching

## Model Mappings

Currently configured via llm-gateway:

| Internal Name | Actual Model                             | Format    | Special Requirements                          |
| ------------- | ---------------------------------------- | --------- | --------------------------------------------- |
| `large`       | openrouter/google/gemini-3-flash-preview | OpenAI    | Requires thought_signature for function calls |
| `medium`      | anthropic/glm-4.6v                       | Anthropic | Direct Anthropic format                       |
| `openai/*`    | Various                                  | OpenAI    | Passthrough                                   |
| `*`           | Fallback to OpenAI format                | OpenAI    | Default behavior                              |

## Performance Characteristics

- **Passthrough Latency**: < 5ms overhead
- **Format Conversion**: < 50ms typical
- **Memory Usage**: 32-64MB for typical workloads
- **Throughput**: 10,000+ requests/second per instance
- **Scaling**: Stateless design supports unlimited horizontal scaling

## Security Considerations

1. **No Data Logging**: Request/response bodies not logged by default
2. **API Key Handling**: Passthrough or environment variable substitution
3. **Container Security**: Non-root user, read-only filesystem
4. **Network Security**: Istio mTLS in cluster
5. **Secrets Management**: Kubernetes secrets for API keys

## Troubleshooting Guide

### Common Issues

1. **"Function call is missing a thought_signature"**

   - **Cause**: Using v2.0 with Gemini function calls
   - **Fix**: Deploy v5+ with thought_signature support

2. **Redis connection errors**

   - Check Redis connectivity: `kubectl exec -it redis-pod -- redis-cli ping`
   - Verify Redis configuration in deployment

3. **503 Service Unavailable**

   - Check: `kubectl get pods -n llm-gateway`
   - Verify: Upstream connectivity to llm-gateway

4. **Format Conversion Errors**
   - Check: Request format matches expected provider
   - Verify: Model pattern routing rules

### Dialect Proxy Issues

- **Timeouts**: Check 30s VirtualService timeout
- **Format Conversion**: Proxy converts all responses to Anthropic by default
- **Model Not Found**: Verify model pattern matches config in llm-dialect-proxy config
- **Auth Errors**: Ensure using correct API key format (sk-app-* or sk-dev-*)

Logs: `kubectl logs -n llm-gateway -l app=llm-dialect-proxy --tail=100`

### Debug Commands

```bash
# Check logs
kubectl logs -n llm-gateway -l app=llm-dialect-proxy -c llm-dialect-proxy --tail=100

# Port forward for local testing
kubectl port-forward -n llm-gateway svc/llm-dialect-proxy 8080:8080

# Check configuration
kubectl get configmap llm-dialect-proxy-config -n llm-gateway -o yaml

# Check events
kubectl get events -n llm-gateway --field-selector involvedObject.name=llm-dialect-proxy

# Exec into pod
kubectl exec -it -n llm-gateway deployment/llm-dialect-proxy -- /bin/sh

# Check Redis cache
kubectl exec -it redis-pod -- redis-cli
> KEYS "thought_signature:*"
> GET "thought_signature:conversation-id"
```

## LiteLLM Gateway Connection

The llm-dialect-proxy forwards requests to LiteLLM (llm-gateway) which handles the actual provider routing.

### Connection Details

- **URL**: `https://llm-gateway.hahomelabs.com`
- **API Key**: Configured in deployment secrets

### Flow

1. Client → llm-dialect-proxy (format translation)
2. llm-dialect-proxy → llm-gateway (route to actual provider)
3. llm-gateway → Provider (OpenRouter, Anthropic, OpenAI, etc.)

## Code Conventions

### Code Style

- **Go 1.21** with standard formatting (`go fmt`)
- **Package Structure**: Clean architecture with separation of concerns
- **Error Handling**: Explicit error returns with context
- **Logging**: Structured logging with request IDs (when enabled)

### API Patterns

- **Format Detection**: Automatic detection from headers and content
- **Streaming**: Server-sent events for streaming responses
- **Health Checks**: Standard `/health` and `/ready` endpoints
- **Passthrough Optimization**: Direct forwarding when formats match

### Configuration Patterns

- **Environment First**: Environment variables override YAML config
- **Pattern Matching**: Glob patterns for model routing
- **Provider Abstraction**: Common interface for all providers

## Decision Log

### Why Two Implementations?

- **v2.0 (simple-proxy)**: Minimal, battle-tested, currently serving production
- **v5+ (proxy)**: Full-featured with thought_signature support, ready for Gemini function calls

### Why LiteLLM Gateway?

- Provides proven provider routing and authentication
- Handles provider-specific quirks and rate limits
- Simplifies provider API management

### Why Redis for Thought Signatures?

- Required for Gemini function call consistency
- Low-latency key-value storage
- Supports conversation state across pod restarts

## Future Enhancements (Planned)

- [ ] Rate limiting per client/API key
- [ ] Request caching for repeated queries
- [ ] Prometheus metrics integration
- [ ] GraphQL API support
- [ ] gRPC protocol support
- [ ] WebAssembly edge deployment
- [ ] Multi-tenant isolation
- [ ] Automated test suite
- [ ] CI/CD pipeline

## File Structure

```
llm-dialect-proxy/
├── cmd/
│   ├── proxy/main.go          # Full-featured proxy
│   ├── simple-proxy/main.go   # Lightweight proxy (deployed)
│   └── echo-server/main.go    # Testing utility
├── internal/
│   ├── cache/                 # Redis cache for thought signatures
│   ├── config/                # Configuration management
│   ├── converter/             # API format converters
│   ├── proxy/                 # HTTP handlers & server
│   └── client/                # Upstream HTTP client
├── build/                     # Build artifacts
├── configs/                   # Sample configurations
├── Dockerfile                 # Container build
├── Makefile                   # Build automation
└── docs/                      # Additional documentation
```

## Important Notes

1. **Two Implementations**: The codebase has both a simple-proxy (v2.0, deployed) and full-featured proxy (v5+, ready)
2. **Redis Required**: thought_signature functionality requires Redis
3. **No Tests**: Test framework exists but no tests implemented
4. **Manual Deployment**: No CI/CD - manual builds and deployment
5. **Configuration Flexibility**: Supports both YAML file and environment variables
6. **Format Conversion**: Automatic detection and conversion between API formats
7. **The thought_signature implementation in main.go is complete and working correctly**:
   - Extracts thought_signature from tool calls to the model
   - Stores/preserves it for subsequent calls using ThoughtSignatureCache
   - NEVER includes reasoning content in user responses
   - Only passes thought_signature back to the model when it's required

## Do Not Do

### Dangerous Operations

1. **Never log API keys or request bodies**

   - Security risk: API keys are sensitive credentials
   - Privacy risk: User prompts may contain confidential information

2. **Never modify routes at runtime without validation**

   - Risk: Invalid routes could cause request failures

3. **Never bypass the format converter**

   - Risk: Raw requests could break provider APIs

4. **Never store API keys in configuration files**

   - Security risk: Keys could be committed to version control

5. **Never use git commits for deployment**
   - **DO NOT**: `git add`, `git commit`, `git push` for deploying changes
   - **USE**: Direct kubectl commands and docker push instead
   - Flux reconciliation is disabled for manual deployment mode

### Common Pitfalls

1. **Configuration parsing failures are silent**

   - Issue: Invalid route definitions are skipped, not errored
   - Protection: Validate configuration on startup

2. **No request size limits**

   - Risk: Memory exhaustion from large requests
   - Mitigation: Add middleware for request size limiting

3. **Default route catches everything**
   - Risk: Accidental provider usage due to typos
   - Best practice: Use specific patterns before wildcard

## Namespace Configuration

The proxy runs in the `llm-gateway` namespace with:

- **Istio Injection**: Enabled (`istio-injection: enabled`)
- **Tenant Label**: `toolkit.fluxcd.io/tenant: hahomelabs`
- **Network Policies**: Configured for intra-namespace communication
- **Resource Quotas**: Defined per environment

## Source of Truth

Primary configuration and behavior sources:

1. **Environment Variables**: `internal/config/config.go` - Line 58-70
2. **Route Logic**: `internal/proxy/server.go` - Line 122-146
3. **HTTP Handlers**: `internal/proxy/handlers.go` - Line 15-135
4. **Build Process**: `Makefile` - Line 28-44
5. **Docker Configuration**: `Dockerfile` and `docker-compose.yml`
6. **Flux Configuration**: `/home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/`

### Truth Sources for Deployment

- **Flux Manifests**: `/home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/`
- **Deployment Config**: `deployment.yaml` (lines with resource limits, security context)
- **Routing Rules**: `config.yaml` (model patterns and destinations)
- **Service Mesh**: `virtualservice.yaml` (timeouts, retries)
- **Monitoring**: `podmonitor.yaml` (Prometheus configuration)

When in doubt, trust the code over documentation. The implementation in these files defines the actual behavior of the proxy.
