# LiteLLM: Unified LLM Gateway and Proxy

This document provides comprehensive information about LiteLLM, the upstream LLM gateway that this proxy interacts with.

## Overview

LiteLLM is an open-source proxy server that provides a unified API interface for accessing multiple LLM providers. It acts as a translation layer between various LLM APIs (OpenAI, Anthropic, Cohere, etc.) and your applications.

## LiteLLM: Client Endpoints for OpenAI-style vs Anthropic-style

Yes — **LiteLLM Proxy exposes different endpoint "dialects"** so clients can choose **OpenAI-shaped** vs **Anthropic-shaped** request/response formats. [1]

### 1) OpenAI-style (OpenAI request + response shapes)

**Representative endpoints**

* `POST /v1/chat/completions` [1]
* `POST /responses` (LiteLLM's OpenAI Responses-spec endpoint) [2]

**What you get**

* Responses shaped like OpenAI's APIs (Chat Completions / Responses), even when the upstream model is non-OpenAI (LiteLLM can bridge `/responses` to `/chat/completions` for non-Responses providers). [3]

---

### 2) Anthropic-style (Anthropic Messages request + response shapes)

**Representative endpoints**

* `POST /v1/messages` (Anthropic Messages API format) [4]
* `POST /v1/messages/count_tokens` (Anthropic-compatible token counting) [5]

**What you get**

* Requests and responses shaped like Anthropic's Messages API (LiteLLM states it follows the Anthropic Messages spec for `/v1/messages`). [4]

---

### 3) Optional: Provider Pass-through (Native Endpoints, No Translation)

If you want **native Anthropic passthrough** (i.e., provider-specific endpoint behavior/headers, minimal translation), LiteLLM also documents pass-through routes under an `/anthropic` prefix (example shown for token counting). [6]

---

## Quick Mapping

| Client wants…                | Use these LiteLLM endpoints                                | Format you send/receive |
| ---------------------------- | ---------------------------------------------------------- | ----------------------- |
| OpenAI-style                 | `/v1/chat/completions`, `/responses` [1]                   | OpenAI-shaped           |
| Anthropic-style              | `/v1/messages`, `/v1/messages/count_tokens` [1]            | Anthropic-shaped        |
| Native Anthropic passthrough | `/anthropic/...` [6]                                        | Anthropic-native        |

## Key Features

### 1. Unified API Endpoints
- **OpenAI-compatible endpoints**: `/v1/chat/completions`, `/v1/embeddings`, `/v1/completions`
- **Anthropic-compatible endpoints**: `/v1/messages`, `/v1/messages/count_tokens`
- **OpenAI Responses API**: `/responses`
- **Provider-specific passthrough**: Native endpoints for each provider

### 2. Multi-Provider Support
LiteLLM supports 100+ LLM providers including:
- OpenAI (GPT models)
- Anthropic (Claude models)
- Google (Gemini models)
- Cohere
- Azure OpenAI
- AWS Bedrock
- Hugging Face
- Many more...

### 3. Authentication Methods
- API Key authentication
- JWT/OIDC-based authentication
- Virtual keys for access control
- Custom authentication headers

### 4. Load Balancing and Failover
- Automatic failover between providers
- Load balancing strategies
- Health checking
- Circuit breakers

## Endpoint Formats

### OpenAI-Style Endpoints

```bash
# Chat completions (OpenAI format)
POST /v1/chat/completions
{
  "model": "gpt-4",
  "messages": [{"role": "user", "content": "Hello"}],
  "temperature": 0.7
}

# OpenAI Responses API
POST /responses
{
  "model": "gpt-4",
  "input": [{"role": "user", "content": "Hello"}],
  "tools": [...]
}
```

### Anthropic-Style Endpoints

```bash
# Messages (Anthropic format)
POST /v1/messages
{
  "model": "claude-3-sonnet",
  "messages": [{"role": "user", "content": "Hello"}],
  "max_tokens": 1000
}

# Token counting
POST /v1/messages/count_tokens
{
  "model": "claude-3-sonnet",
  "messages": [{"role": "user", "content": "Hello"}]
}
```

### Provider Passthrough

For native provider behavior, LiteLLM offers passthrough endpoints:
```bash
# Anthropic passthrough
POST /anthropic/v1/messages
# Retains Anthropic-specific headers and behavior

# OpenAI passthrough
POST /openai/v1/chat/completions
# Direct passthrough to OpenAI
```

## Configuration

### Basic Configuration
LiteLLM is typically configured via:
1. **YAML Configuration File**: Define models, providers, and routing rules
2. **Environment Variables**: API keys, base URLs, and settings
3. **Database Storage**: For virtual keys, usage tracking, and caching

### Example Configuration
```yaml
model_list:
  - model_name: "gpt-4"
    litellm_params:
      model: "openai/gpt-4"
      api_base: "https://api.openai.com"

  - model_name: "claude-3-sonnet"
    litellm_params:
      model: "anthropic/claude-3-sonnet-20240229"
      api_base: "https://api.anthropic.com"
```

## Request Translation

LiteLLM handles format translation between different provider APIs:

### OpenAI to Anthropic
- Translates OpenAI's `messages` format to Anthropic's format
- Maps temperature, max_tokens, and other parameters
- Converts response format back to OpenAI style

### Anthropic to OpenAI
- Converts Anthropic messages to OpenAI format
- Handles system prompts, tools, and streaming
- Maintains response compatibility

## Rate Limiting and Cost Controls

### Features
- Per-key rate limiting
- Cost tracking and budgets
- Request quotas
- Model-specific restrictions

### Implementation
```yaml
general_settings:
  master_key: sk-12345
  database_url: "postgresql://..."
  cache: true
  cache_type: "simple"

  rate_limiting:
    - model: "gpt-4"
      rpm: 100
      tpm: 40000
```

## Observability

### Logging
- Request/response logging
- Performance metrics
- Error tracking
- Usage analytics

### Monitoring
- Health endpoints
- Prometheus metrics
- Custom webhooks
- Real-time dashboards

## Integration Patterns

### 1. Direct Integration
```python
from openai import OpenAI

# Point to LiteLLM proxy
client = OpenAI(api_key="your-key", base_url="http://litellm:4000")

response = client.chat.completions.create(
    model="gpt-4",
    messages=[{"role": "user", "content": "Hello"}]
)
```

### 2. Provider-Specific Integration
```python
import anthropic

# Use Anthropic SDK through LiteLLM
client = anthropic.Anthropic(
    api_key="your-key",
    base_url="http://litellm:4000/v1"
)
```

## Advanced Features

### 1. Model Fallbacks
Configure automatic fallbacks:
```yaml
model_list:
  - model_name: "primary-model"
    litellm_params:
      model: "openai/gpt-4"
      fallbacks: ["anthropic/claude-3-sonnet"]
```

### 2. A/B Testing
Route requests between models:
```yaml
router:
  model_group_alias:
    production: ["gpt-4", "claude-3-sonnet"]
```

### 3. Request/Response Transformation
Custom transformations using middleware:
```python
def custom_transformation(request):
    # Modify request before sending
    request["custom_header"] = "value"
    return request
```

## Best Practices

### 1. Security
- Use virtual keys instead of raw API keys
- Implement proper authentication
- Enable request validation
- Monitor for abuse

### 2. Performance
- Enable caching for repeated requests
- Use connection pooling
- Implement retry logic
- Monitor latency

### 3. Cost Optimization
- Set spending limits
- Use cheaper models for simple tasks
- Implement request deduplication
- Monitor token usage

## Troubleshooting

### Common Issues
1. **Authentication failures**: Check API keys and virtual key configuration
2. **Rate limiting**: Verify rate limit settings and implement backoff
3. **Model availability**: Ensure models are configured correctly
4. **Format translation**: Check request/response format compatibility

### Debug Mode
```bash
# Enable debug logging
LITELLM_LOG=DEBUG litellm
```

## Sources

- [LiteLLM Proxy route groups (`openai_routes` vs `anthropic_routes`) and example routes](https://docs.litellm.ai/docs/proxy/token_auth?utm_source=chatgpt.com)
- [LiteLLM "Supported Endpoints" (includes `/v1/messages`, `/responses`)](https://docs.litellm.ai/docs/supported_endpoints?utm_source=chatgpt.com)
- [LiteLLM `/v1/messages` (Anthropic Messages spec)](https://docs.litellm.ai/docs/anthropic_unified?utm_source=chatgpt.com)
- [LiteLLM `/v1/messages/count_tokens` docs + passthrough comparison](https://docs.litellm.ai/docs/anthropic_count_tokens?utm_source=chatgpt.com)
- [LiteLLM `/responses` bridge behavior](https://docs.litellm.ai/docs/response_api?utm_source=chatgpt.com)
- [LiteLLM Anthropic passthrough prefix (`/anthropic`)](https://docs.litellm.ai/docs/pass_through/anthropic_completion?utm_source=chatgpt.com)

## Resources

- **Official Documentation**: https://docs.litellm.ai/
- **GitHub Repository**: https://github.com/BerriAI/litellm
- **API Reference**: https://docs.litellm.ai/docs/reference
- **Examples**: https://github.com/BerriAI/litellm/tree/main/examples

## Integration with LLM Dialect Proxy

This project acts as a specialized proxy that sits between clients and LiteLLM, providing:
- Custom authentication logic
- Protocol translation (REST to gRPC if needed)
- Additional middleware and transformations
- Enhanced routing capabilities

The proxy leverages LiteLLM's unified API while adding custom functionality specific to the use case.