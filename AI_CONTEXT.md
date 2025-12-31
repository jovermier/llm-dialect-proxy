# LLM Dialect Proxy - AI Assistant Context

> **Status**: ✅ Production Deployed (v2.0) | **Namespace**: `llm-gateway` | **Version**: [thought-signature-v2](https://github.com/your-org/llm-dialect-proxy/tree/thought-signature-v2)

## Table of Contents

- [Project Overview](#project-overview)
- [Architecture](#architecture)
- [External Systems](#external-systems---llm-dialect-proxy-flux-deployment)
- [Status & Reality Check](#status--reality-check)
- [Key Files Map](#key-files-map)
- [Deployment](#deployment---flux--kubernetes)
- [Truth Sources](#truth-sources)
- [Configuration](#environment-variables--configuration)
- [Development Workflow](#development-workflow)
- [Implementation Details](#key-implementation-details)
- [Security](#security-considerations)
- [Troubleshooting](#troubleshooting-guide)
- [Code Conventions](#code-conventions)
- [File Structure](#file-structure)

## Project Overview {#project-overview}

The LLM Dialect Proxy is a high-performance Go-based universal proxy service that translates between different LLM API formats (OpenAI, Anthropic, Google Gemini, Cohere, and custom providers). It acts as a middleware layer enabling seamless integration between incompatible LLM APIs.

### Quick Reference

**Production URL**: `https://llm-dialect-proxy.dev1.hahomelabs.com`
**LiteLLM Gateway URL**: `https://llm-gateway.hahomelabs.com`
**LiteLLM API Key**: `sk-P4zIbsj94QDC8x_I5mvhng`
**Health Check**: `curl https://llm-dialect-proxy.dev1.hahomelabs.com/health`
**Current Version**: v2.0 (simple-proxy)
**Namespace**: `llm-gateway`

### Connection & Testing Instructions

To connect and test this instance:

1. **Direct LiteLLM Gateway Test**:

```bash
curl -X POST https://llm-gateway.hahomelabs.com/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer sk-P4zIbsj94QDC8x_I5mvhng" \
  -d '{
    "model": "openai/gpt-4o-mini",
    "messages": [{"role": "user", "content": "Hello, test message"}],
    "max_tokens": 50
  }'
```

2. **Via Dialect Proxy**:

```bash
# OpenAI format through dialect proxy
curl -X POST https://llm-dialect-proxy.dev1.hahomelabs.com/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer sk-P4zIbsj94QDC8x_I5mvhng" \
  -d '{
    "model": "openai/gpt-4o-mini",
    "messages": [{"role": "user", "content": "Hello through proxy"}],
    "max_tokens": 50
  }'

# Anthropic format through dialect proxy
curl -X POST https://llm-dialect-proxy.dev1.hahomelabs.com/v1/messages \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer sk-P4zIbsj94QDC8x_I5mvhng" \
  -d '{
    "model": "anthropic/claude-3-5-sonnet-20241022",
    "messages": [{"role": "user", "content": "Hello in Anthropic format"}],
    "max_tokens": 50
  }'

# Test with large model (routes to Gemini)
curl -X POST https://llm-dialect-proxy.dev1.hahomelabs.com/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer sk-P4zIbsj94QDC8x_I5mvhng" \
  -d '{
    "model": "large",
    "messages": [{"role": "user", "content": "Hello via large model"}],
    "max_tokens": 50
  }'
```

3. **Health Checks**:

```bash
# Dialect Proxy health
curl https://llm-dialect-proxy.dev1.hahomelabs.com/health

# LiteLLM Gateway health (if available)
curl https://llm-gateway.hahomelabs.com/health
```

**Note**: The API key `sk-P4zIbsj94QDC8x_I5mvhng` should be used for all requests to both the dialect proxy and the LiteLLM gateway. The proxy will forward this key unchanged to the gateway.

## Architecture {#architecture}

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

## External Systems: llm-dialect-proxy (Flux Deployment) {#external-systems}

### Overview

The LLM Dialect Proxy is deployed as a universal translator service that converts between different LLM API formats (OpenAI, Anthropic, Google, Cohere) before forwarding to the main llm-gateway. All traffic ultimately routes through LiteLLM for quota tracking.

### Access URLs

- **External**: `https://llm-dialect-proxy.dev1.hahomelabs.com`
- **Internal**: `http://llm-dialect-proxy.llm-gateway.svc.cluster.local:8080`
- **Health**: `/health`, `/ready`
- **Metrics**: `/metrics`

### Request Flow

```
Client → Parse/Detect Format → Find Route → Convert Format → Forward to Provider → Convert Response → Return to Client
    │
    ▼
llm-dialect-proxy (format translation) → llm-gateway (routing) → Actual Provider
```

1. Incoming request hits universal handler
2. Model name extracted and route found via pattern matching
3. Request format detected and converted to upstream format
4. Request forwarded to provider with API key passthrough
5. Response converted back to downstream format if needed
6. Response returned to client

### Model Routing Patterns

Use model patterns to specify provider:

- `large` → Google
- `google/*` → Google models
- `anthropic/*` → Anthropic models
- `openai/*` → OpenAI models
- Default (\*) → OpenAI

### Key Constraints

- ALL requests route to llm-gateway regardless of provider
- Default response format is Anthropic
- 30s timeout enforced by VirtualService
- Use internal service URL from cluster pods

## Status & Reality Check {#status}

### ✅ Production State (Flux Deployment)

- **Deployed Version**: v2.0 (`thought-signature-v2` tag) - simple-proxy
- **Deployment Location**: Kubernetes namespace `llm-gateway` (with Istio injection enabled)
- **External URL**: `https://llm-dialect-proxy.dev1.hahomelabs.com`
- **Internal Service**: `llm-dialect-proxy.llm-gateway.svc.cluster.local:8080`
- **Status**: Stable, handling production traffic
- **Replicas**: 2 (horizontal scaling supported)
- **Resource Limits**: Requests 512Mi/250m CPU, Limits 1Gi memory
- **Security Context**: Non-root user (UID 1000), fsGroup 1000
- **Istio**: Sidecar injection enabled with mTLS
- **Monitoring**: Prometheus scraping enabled
- **Health Probes**: Liveness (/health, 30s delay), Readiness (/ready, 5s delay)
- **Timeout**: 30s request timeout (VirtualService)
- **Pod Anti-Affinity**: Spreads across nodes for HA
- **Topology Spread**: Max skew 1 per hostname

### ✅ Available but Undeployed (Ready for Deployment)

- **Version**: v5+ (`cmd/proxy/main.go`) - Full-featured proxy with thought_signature support
- **Status**: Ready for deployment when needed
- **Key Addition**: Redis-based thought signature caching
- **Build Tags**: Supports optional features via build flags (metrics, CORS, tracing, auth)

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
| **Basic Middleware Stack**     | [`internal/proxy/middleware.go`](internal/proxy/middleware.go)          | Recovery, logging, security       |
| **Metrics Endpoint**           | [`internal/proxy/server.go:85`](internal/proxy/server.go#L85)           | `/metrics` (optional)             |
| **Model Pattern Routing**      | [`internal/config/config.go:100`](internal/config/config.go#L100)       | Glob pattern matching             |

### ❌ Missing Features {#missing-features}

| Feature                    | Impact                                         |
| -------------------------- | ---------------------------------------------- |
| **Test Suite**             | No automated tests - high risk for regressions |
| **CI/CD Pipeline**         | Manual builds only - slower deployment         |
| **Advanced Observability** | Metrics endpoint exists but optional/limited   |
| **Built-in Rate Limiting** | Available via build flag but not deployed      |
| **Request Body Logging**   | Only basic metadata logged (no bodies)         |
| **Request Size Limits**    | No limits configured - potential DoS risk      |
| **Circuit Breaker**        | Not implemented in current deployment          |

## Key Files Map {#key-files-map}

### Critical Files

- **Main Proxy**: [`cmd/proxy/main.go`](cmd/proxy/main.go) - Full-featured version with thought_signature support
- **Simple Proxy**: [`cmd/simple-proxy/main.go`](cmd/simple-proxy/main.go) - Currently deployed v2.0 version
- **Configuration**: [`internal/config/config.go`](internal/config/config.go) - YAML and environment config handling
- **Handlers**: [`internal/proxy/handlers.go`](internal/proxy/handlers.go) - Core request/response processing
- **Format Converters**: [`internal/converter/`](internal/converter/) - OpenAI, Anthropic, Gemini, Cohere converters
- **Thought Signature**: [`internal/converter/gemini.go:299`](internal/converter/gemini.go#L299) - Gemini thought_signature support
- **Dockerfile**: [`Dockerfile`](Dockerfile) - Multi-stage production build
- **Flux Configs**: `/home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/` - GitOps deployment manifests

_See [File Structure](#file-structure) below for complete directory layout._

## Deployment (Flux / Kubernetes) {#deployment}

### Deployment Configuration

- **Namespace**: `llm-gateway`
- **Replicas**: 2 with pod anti-affinity
- **Resources**: 512Mi/250m requests, 1Gi limit
- **Security**: Non-root (UID 1000), read-only root filesystem disabled
- **Istio**: Enabled with sidecar injection
- **Monitoring**: Prometheus metrics on `/metrics`
- **Timeouts**: 30s VirtualService timeout, 3 retries

_See [Flux GitOps Deployment](#flux-gitops-deployment) below for complete manifest details and deployment steps._

## Truth Sources {#truth-sources}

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
5. **LiteLLM Context**: [LITELLM_CONTEXT.md](LITELLM_CONTEXT.md) - Comprehensive information about the upstream LLM gateway

## Environment Variables & Configuration {#configuration}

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

### Secrets Management

**Important**: The proxy uses passthrough authentication and does NOT need API key secrets.

**API Key Flow**:

- Client sends API key in request header (e.g., `Authorization: Bearer <key>`)
- Proxy forwards the API key unchanged to llm-gateway
- llm-gateway handles provider authentication and routing

**Redis Password** (if needed):

- `redis-password` - Redis authentication (only if Redis requires authentication)

**No Kubernetes secrets needed for API keys** - the proxy is stateless and just forwards client keys.

_See [Security Considerations](#security) for more security details._

## Development Workflow {#development-workflow}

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

### Testing {#testing}

**Current Test Status**
No unit tests exist in the codebase (no `*_test.go` files found). Testing is done manually via integration tests.

```bash
# Test commands (exist but have no tests to run)
make test           # Run Go tests (currently none)
make test-coverage  # Generate coverage report
                    # Command: go test -coverprofile=coverage.out ./...
make test-race      # Run with race detection
```

#### Manual Testing Examples

**Test Deployment with Different Formats:**

```bash
# OpenAI format
curl -X POST https://llm-dialect-proxy.dev1.hahomelabs.com/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer sk-app-username" \
  -d '{
    "model": "large",
    "messages": [{"role": "user", "content": "Hello"}]
  }'

# Anthropic format
curl -X POST https://llm-dialect-proxy.dev1.hahomelabs.com/v1/messages \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer sk-app-username" \
  -d '{
    "model": "google/gemini-pro",
    "max_tokens": 100,
    "messages": [{"role": "user", "content": "Hello"}]
  }'

# Legacy endpoint test
curl -X POST https://llm-dialect-proxy.dev1.hahomelabs.com/openai \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_API_KEY" \
  -d '{"model":"large","messages":[{"role":"user","content":"Hello"}]}'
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

### Flux GitOps Deployment {#flux-gitops-deployment}

The proxy is deployed using Flux GitOps with manifests at `/home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/`:

- `deployment.yaml` - Main deployment with resource limits, security context
- `service.yaml` - ClusterIP service with Prometheus annotations
- `virtualservice.yaml` - Istio routing and external DNS
- `config.yaml` - ConfigMap with routing patterns
- `redis.yaml` - Redis deployment for thought_signature cache
- `podmonitor.yaml` - Prometheus monitoring configuration
- `kustomization.yaml` - Flux resource list

**Deployment Requirements**:

1. Build and push Docker image to Harbor: `harbor.hahomelabs.com/llm-dialect-proxy/llm-dialect-proxy:tag`
2. Update image tag in deployment.yaml
3. Apply configuration with kubectl (no git commits needed)

**Note**: No API keys are stored in 1Password for this proxy - it uses passthrough authentication.

**Service Health & Monitoring**:

- Health Endpoint: https://llm-dialect-proxy.dev1.hahomelabs.com/health
- Metrics Endpoint: https://llm-dialect-proxy.dev1.hahomelabs.com/metrics

**Verification Commands**:
_See [Troubleshooting Guide](#troubleshooting) for complete debugging commands._

## Key Implementation Details {#implementation}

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

| Internal Name                   | Actual Model                             | Format    | Special Requirements                          |
| ------------------------------- | ---------------------------------------- | --------- | --------------------------------------------- |
| `medium`                        | anthropic/glm-4.6v                       | Anthropic | Direct Anthropic format                       |
| `large`                         | openrouter/google/gemini-3-flash-preview | Google    | Requires thought_signature for function calls |
| `openai/gpt-oss-20b`            | Various                                  | OpenAI    | Passthrough                                   |
| `openai/text-embedding-3-small` | Various                                  | OpenAI    | Passthrough                                   |
| `*`                             | Fallback to OpenAI format                | OpenAI    | Default behavior                              |

## Performance Characteristics

UNKNOWN (NO EVIDENCE FOUND) - No performance benchmarks or load testing results found in repository.

## Security Considerations {#security}

1. **No Data Logging**: Request/response bodies not logged by default
2. **API Key Handling**: Passthrough or environment variable substitution (see [Configuration](#configuration))
3. **Container Security**: Non-root user, read-only filesystem
4. **Security Headers**: HSTS, XSS protection, content-type options (Evidence: [`internal/proxy/middleware.go:150-170`](internal/proxy/middleware.go#L150-L170))
5. **Network Security**: Istio mTLS in cluster
6. **Secrets Management**: Kubernetes secrets for API keys
7. **No Request Size Limits**: No configured limits on request body size (see [Missing Features](#missing-features))

## Troubleshooting Guide {#troubleshooting}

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
- **Auth Errors**: Ensure using correct API key format (sk-app-_ or sk-dev-_)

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

## Code Conventions {#code-conventions}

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
- **Build Tags**: Optional features controlled at compile time:
  - `metrics`: Prometheus metrics collection
  - `cors`: Cross-Origin Resource Sharing headers
  - `auth`: Authentication middleware
- **Pattern Matching**: Glob patterns for model routing
- **Provider Abstraction**: Common interface for all providers

## Decision Log

### Why Two Implementations?

- **v2.0 (simple-proxy)**: Minimal, battle-tested, currently serving production
- **v5+ (proxy)**: Full-featured with:
  - thought_signature support for Gemini
  - Optional metrics via build flag
  - Enhanced middleware stack
  - Redis integration for caching
  - Ready for advanced use cases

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
- [ ] Enhanced observability dashboards
- [ ] GraphQL API support
- [ ] gRPC protocol support
- [ ] WebAssembly edge deployment
- [ ] Multi-tenant isolation
- [ ] Automated test suite
- [ ] CI/CD pipeline
- [ ] Request size limits for DoS protection

## File Structure {#file-structure}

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
   - Evidence: [`internal/config/config.go:150-170`](internal/config/config.go#L150-L170)
   - Protection: Validate configuration on startup

2. **No request size limits**

   - Risk: Memory exhaustion from large requests
   - Impact: No protection against DoS attacks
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

## UNKNOWN / UNVERIFIED Claims

| Claim                                 | Status   | Reason                                  |
| ------------------------------------- | -------- | --------------------------------------- |
| **Actual memory usage in production** | UNKNOWN  | No metrics data available               |
| **Current request volume/RPS**        | UNKNOWN  | No monitoring data provided             |
| **Error rates or success metrics**    | UNKNOWN  | No alerting or metrics reviewed         |
| **Latency percentiles**               | UNKNOWN  | No APM data available                   |
| **CI/CD pipeline existence**          | UNKNOWN  | No evidence of CI/CD found              |
| **Automated test execution**          | VERIFIED | Test framework exists but no tests seen |
| **Backup/restore procedures**         | UNKNOWN  | No documentation found                  |
| **Disaster recovery plan**            | UNKNOWN  | No DR documentation found               |
| **Cost attribution**                  | UNKNOWN  | No cost tracking configured             |
| **Performance benchmarks**            | UNKNOWN  | No load testing results found           |
