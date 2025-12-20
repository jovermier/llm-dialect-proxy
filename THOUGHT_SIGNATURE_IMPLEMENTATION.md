# Thought Signature Implementation for OpenRouter Gemini Models

## Problem
When using OpenRouter with Gemini models, function calls require a `thought_signature` parameter. This signature is returned by the model in response to function calls and must be preserved and sent back with subsequent tool results to maintain the model's reasoning context across multi-turn conversations.

## Solution Implemented

### 1. Enhanced OpenAI Converter
- **File**: `internal/converter/openai.go`
- **Changes**:
  - Added `isOpenRouter` flag to detect OpenRouter requests
  - Added `tsCache` to store/retrieve thought signatures
  - Added `ThoughtSignature` field to `OpenAIToolCallFunc`
  - Created `NewOpenAIConverterWithOpenRouter` constructor

### 2. Thought Signature Handler
- **File**: `internal/converter/openai_thought_signature.go`
- **Features**:
  - Detects Gemini model names (e.g., "gemini-", "google/gemini-")
  - Extracts thought_signatures from assistant tool call responses
  - Caches signatures using tool call ID as key
  - Injects cached signatures into tool result messages
  - Handles OpenRouter-specific formatting

### 3. Registry Enhancement
- **File**: `internal/converter/registry.go`
- **Changes**:
  - Added thought signature cache initialization
  - Created `GetConverterWithOpenRouter` method
  - Automatically creates OpenRouter-aware converter when needed

### 4. Proxy Handler Updates
- **File**: `internal/proxy/handlers.go` and `server.go`
- **Changes**:
  - Modified `parseIncomingRequest` to accept destination URL
  - Updated to use `GetConverterWithOpenRouter` for OpenRouter destinations
  - Ensures proper converter is selected based on destination

## How It Works

### Request Flow
1. Client sends request to proxy
2. Proxy detects destination is OpenRouter
3. Creates OpenAI converter with OpenRouter support
4. For tool result messages, checks cache for thought_signature
5. Injects thought_signature if found

### Response Flow
1. Response received from OpenRouter
2. Parser extracts thought_signatures from assistant tool calls
3. Signatures are cached with tool call ID as key
4. Signatures available for subsequent tool result messages

## Key Implementation Details

### Thought Signature Preservation
```go
// Extract from response
if ts, exists := argsMap["thought_signature"]; exists {
    cacheKey := c.tsCache.GenerateKey(resp.Model, toolCall.ID, nil)
    c.tsCache.Store(cacheKey, tsStr)
}

// Inject into request
if cachedTS, found := c.tsCache.Get(cacheKey); found {
    contentMap["thought_signature"] = cachedTS
}
```

### Gemini Model Detection
```go
func (c *OpenAIConverter) isGeminiModel(model string) bool {
    geminiIndicators := []string{
        "gemini-",
        "google/gemini-",
        "gemini_",
        "gemini2",
    }
    // Check if model name contains any indicator
}
```

## Configuration
The implementation uses environment variables for cache configuration:
- `THOUGHT_SIGNATURE_CACHE_TYPE`: Type of cache (memory, redis, none)
- `THOUGHT_SIGNATURE_TTL`: Time-to-live for cached signatures (default: 30 minutes)

## Testing
To test the implementation:
1. Deploy the updated proxy
2. Configure a route to OpenRouter with Gemini models
3. Make a function call request
4. Verify thought_signature is preserved in tool results

## Benefits
1. **Seamless Integration**: Works transparently with existing OpenAI format
2. **Multi-turn Support**: Maintains reasoning context across conversations
3. **Cached Performance**: Efficiently stores and retrieves signatures
4. **Model Detection**: Automatically identifies Gemini models
5. **Backward Compatible**: Doesn't affect non-OpenRouter requests

## Future Enhancements
1. Support for other providers requiring similar signatures
2. Persistent cache options (Redis already supported)
3. Signature rotation for long-running conversations
4. Metrics and monitoring for cache performance