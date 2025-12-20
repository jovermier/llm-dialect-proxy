# LLM Dialect Proxy - AI Assistant Context

## Project Overview

The LLM Dialect Proxy is a universal proxy service that translates between different LLM API formats (OpenAI, Anthropic, Google Gemini, Cohere). It's deployed in Kubernetes and acts as a middleman between clients and various LLM providers.

## Architecture

```
Client → llm-dialect-proxy → llm-gateway → Actual Provider (OpenRouter, etc.)
```

- **llm-dialect-proxy**: Translates API formats, handles routing
- **llm-gateway**: Routes to actual providers, handles authentication
- **Providers**: OpenRouter, Google, Anthropic, OpenAI, etc.

## Current State

### Working Version: v2.0
- Image: `harbor.hahomelabs.com/llm-dialect-proxy/llm-dialect-proxy:thought-signature-v2`
- Simple proxy that forwards requests to llm-gateway
- Translates between API formats
- Currently deployed and stable

### Problematic Version: main.go (v5+)
- Image: `harbor.hahelabs.com/llm-dialect-proxy/llm-dialect-proxy:thought-signature-v5`
- Has thought_signature support implementation
- **CRITICAL BUG**: Leaks reasoning/thought_signature data in ALL model responses
- Do NOT deploy this version until the bug is fixed

## Key Issues Discovered

### 1. thought_signature Bug
The main.go proxy incorrectly includes Gemini/Groq reasoning blocks in user-facing responses. This affects ALL models, not just Google ones.

**Symptoms:**
- Users see internal reasoning text in chat responses
- Example: "Composing a punchline I'm working on the joke..." appearing in output
- Happens with any model, not just Gemini

**Root Cause:**
- Response processing logic includes thought_signature data in the actual response content
- Need to separate internal thought_signature preservation from user output

### 2. Original Problem: Missing thought_signature
OpenRouter Gemini models require a `thought_signature` parameter for function calls. Without it:
```
Function call is missing a thought_signature in functionCall parts
```

## Deployment Configuration

### Kubernetes Deployment
- Namespace: `llm-gateway`
- Service: `llm-dialect-proxy.dev1.hahomelabs.com`
- ConfigMap: `llm-dialect-proxy-config`

### Current Working Config
```yaml
routes:
  - model_pattern: "large"
    provider: "google"
    destination_url: "https://llm-gateway.hahomelabs.com"
  - model_pattern: "*"
    provider: "openai"
    destination_url: "https://llm-gateway.hahomelabs.com"
```

### Environment Variables
- `CONFIG_FILE`: `/app/config/config.yaml`
- Uses config file, not ROUTES env var

## Model Mappings

Known model mappings via llm-gateway:
- `large` → `openrouter/google/gemini-3-flash-preview`
- `medium` → anthropic/glm-4.6v
- `openai/gpt-oss-20b` → openai/gpt-oss-20b
- `openai/text-embedding-3-small` → openai/text-embedding-3-small

## Code Structure

### Working Proxy (v2.0)
- Built from: `cmd/proxy/dialect-translator.go` (NO LONGER EXISTS - was deleted)
- Simple forwarding logic
- No thought_signature support
- Deployed and stable

### Problematic Proxy (main.go)
- Built from: `cmd/proxy/main.go`
- Full thought_signature implementation
- Complex format conversion
- Has the reasoning leakage bug

## Feature Implementation Status

### ✅ Working Features (v2.0)

| Feature | Status | Details |
|---------|--------|---------|
| Basic Proxy Forwarding | ✅ Working | Routes requests to llm-gateway |
| API Format Translation | ✅ Working | OpenAI ↔ Anthropic ↔ Generic formats |
| Kubernetes Deployment | ✅ Working | Stable deployment in llm-gateway namespace |
| Model Pattern Matching | ✅ Working | Routes based on model patterns |
| Configuration via ConfigMap | ✅ Working | Uses config.yaml for routing rules |
| Health Checks | ✅ Working | `/health` and `/ready` endpoints |
| Redis Integration | ✅ Working | Fixed Redis crash issue (save parameter) |

### ❌ Broken/Incomplete Features

| Feature | Status | Issue |
|---------|--------|-------|
| thought_signature Support | ❌ BROKEN | Main.go proxy leaks reasoning data in ALL responses |
| OpenRouter Gemini Function Calls | ❌ Not Working | Returns "Function call is missing a thought_signature" error |
| Thought Signature Cache | ❌ Not Used | Implemented but not accessible due to proxy rollback |
| Advanced Format Conversion | ❌ Not Deployed | Available in main.go but buggy |

### 🚧 Partially Implemented

| Feature | Status | Notes |
|---------|--------|-------|
| Universal Format Converter | 🚧 Implemented | Works but not deployed due to bugs |
| Provider-Specific Converters | 🚧 Implemented | Gemini, Anthropic, OpenAI converters exist |
| Stream Chunk Conversion | 🚧 Implemented | Supports streaming response conversion |
| Format Auto-Detection | 🚧 Implemented | Can detect incoming format from headers/patterns |

### 📋 Not Started

| Feature | Status | Priority |
|---------|--------|----------|
| Metrics/Telemetry | 📋 Not Started | Low |
| Rate Limiting | 📋 Not Started | Medium |
| Request Logging | 📋 Not Started | Medium |
| Circuit Breaker | 📋 Not Started | Low |
| Multi-tenancy | 📋 Not Started | Low |

## Fix Required

The main.go proxy needs to:
1. Extract thought_signature from tool calls to the model
2. Store/preserve it for subsequent calls
3. **NEVER include reasoning content in user responses**
4. Only pass thought_signature back to the model when it's required

## Testing

Test API call:
```bash
curl -X POST https://llm-dialect-proxy.dev1.hahomelabs.com/anthropic \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer sk-P4zIbsj94QDC8x_I5mvhng" \
  -d '{
    "model": "large",
    "max_tokens": 100,
    "messages": [{"role": "user", "content": "What is 2+2?"}]
  }'
```

## Deployment Commands

```bash
# Build new version
docker build -t harbor.hahomelabs.com/llm-dialect-proxy/llm-dialect-proxy:version .
docker push harbor.hahomelabs.com/llm-dialect-proxy/llm-dialect-proxy:version

# Deploy
kubectl apply -f deployment.yaml

# Check status
kubectl rollout status deployment/llm-dialect-proxy -n llm-gateway
kubectl logs -n llm-gateway -l app=llm-dialect-proxy -c llm-dialect-proxy --tail=20
```

## Important Notes

1. **NEVER deploy main.go proxy versions until thought_signature bug is fixed**
2. The v2.0 proxy is working but lacks thought_signature support
3. The original error "Function call is missing a thought_signature" will occur with Gemini models on v2.0
4. thought_signature is required for OpenRouter Gemini function calls
5. The reasoning leakage is a critical bug affecting all models

## File Locations

- **Project Source**: `/home/coder/llm-dialect-proxy/`
- **Flux GitOps Configs**: `/home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/`
- **Main Code**: `/home/coder/llm-dialect-proxy/cmd/proxy/main.go`
- **ConfigMap**: `/home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/config.yaml`
- **Dockerfile**: `/home/coder/llm-dialect-proxy/Dockerfile`
- **Redis Config**: `/home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/redis.yaml`

## LiteLLM Gateway Connection

The llm-dialect-proxy forwards requests to LiteLLM (llm-gateway) which handles the actual provider routing.

### Connection Details
- **URL**: `https://llm-gateway.hahomelabs.com`
- **API Key**: `sk-P4zIbsj94QDC8x_I5mvhng`

### Available Models via LiteLLM
| Internal Model Name | LiteLLM Model | Format | Notes |
|---------------------|---------------|---------|-------|
| `medium` | anthropic/glm-4.6v | Anthropic | Currently mapped to "google" provider in config |
| `large` | openrouter/google/gemini-3-flash-preview | OpenAI | Requires thought_signature for function calls |
| `openai/gpt-oss-20b` | openai/gpt-oss-20b | OpenAI | Direct OpenAI format |
| `openai/text-embedding-3-small` | openai/text-embedding-3-small | OpenAI | Embedding model |
| `anthropic/glm-4.6v` | anthropic/glm-4.6v | Anthropic | Anthropic format |

### Flow
1. Client → llm-dialect-proxy (format translation)
2. llm-dialect-proxy → llm-gateway (route to actual provider)
3. llm-gateway → Provider (OpenRouter, Anthropic, OpenAI, etc.)