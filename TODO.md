# LLM Dialect Proxy - TODO List

> **Project Status**: ✅ Production Deployed (v2.0) | 🚧 Ready for Enhancement (v5+)

## 🚨 Critical Items (Must Fix)

### Security Gaps
- [ ] **Add Request Size Limits**
  - No protection against DoS attacks via large payloads
  - Add middleware to validate request body size before processing
  - Location: `internal/proxy/middleware.go`
  - Priority: 🔴 Critical
  - Target: v5.1

### Quality Gaps
- [ ] **Implement Unit Test Suite**
  - Current test coverage: 0%
  - Files to create:
    - `internal/converter/*_test.go` (all converters)
    - `internal/config/config_test.go`
    - `internal/proxy/handlers_test.go`
    - `internal/cache/thought_signature_test.go`
  - Priority: 🔴 Critical
  - Target: v5.1

## 🟡 High Priority Items

### Reliability & Performance
- [ ] **Add Circuit Breaker Pattern**
  - Prevent cascading failures from upstream services
  - Detect and route around failed providers
  - Integration with health checks
  - Priority: 🟡 High
  - Target: v5.2

- [ ] **Implement Integration Tests**
  - End-to-end request flow for all format combinations
  - Streaming response validation
  - Redis connectivity and failover testing
  - Configuration parsing validation
  - Priority: 🟡 High
  - Target: v5.2

- [ ] **Deploy Full Featured Version (v5+)**
  - Build and push Docker image to Harbor
  - Update `deployment.yaml` with new image tag
  - Apply with `kubectl`
  - Verify thought_signature support in production
  - Priority: 🟡 High
  - Target: v5.1

## 🟢 Medium Priority Items

### Observability & Monitoring
- [ ] **Structured Logging Implementation**
  - Replace basic logging with JSON format
  - Add request IDs and correlation IDs
  - Include request metadata (without sensitive data)
  - Location: Throughout codebase
  - Priority: 🟢 Medium
  - Target: v5.3

- [ ] **Enhanced Metrics Collection**
  - Request duration histograms per provider
  - Error rates by type and provider
  - Custom metrics for thought_signature usage
  - Configure Prometheus scraping properly
  - Priority: 🟢 Medium
  - Target: v5.3

- [ ] **Performance Testing Framework**
  - Load testing with concurrent requests
  - Memory usage profiling
  - Latency benchmarks under different loads
  - Streaming performance tests
  - Priority: 🟢 Medium
  - Target: v5.3

### Security Hardening
- [ ] **Implement Rate Limiting**
  - Currently available via build flag but not deployed
  - Add per-client/API key rate limiting
  - Configurable limits via environment variables
  - Priority: 🟢 Medium
  - Target: v5.3

- [ ] **Input Validation Enhancement**
  - Validate all request payloads
  - Sanitize error messages
  - Add request/response schema validation
  - Priority: 🟢 Medium
  - Target: v5.3

## 🔵 Low Priority Items

### Features & Enhancements
- [ ] **Response Caching**
  - Cache identical requests to reduce latency
  - TTL-based cache invalidation
  - Cache key generation for different formats
  - Requires Redis integration
  - Priority: 🔵 Low
  - Target: v6.0

- [ ] **CI/CD Pipeline**
  - Automated builds on code change
  - Automated testing pipeline
  - Image promotion to Harbor
  - Git-based deployment workflow
  - Priority: 🔵 Low
  - Target: v6.0

- [ ] **Advanced Features**
  - Request/Response transformation hooks
  - Plugin system for custom transformations
  - GraphQL API support
  - gRPC protocol support
  - Priority: 🔵 Low
  - Target: Future

## 📋 Test Cases to Implement

### Unit Tests
```go
// Format Conversion Tests
- OpenAI ↔ Anthropic conversion
- Anthropic ↔ Gemini conversion
- Gemini ↔ Cohere conversion
- All format combinations
- Edge cases: empty requests, malformed JSON

// Configuration Tests
- YAML parsing
- Environment variable overrides
- Route pattern matching
- Invalid configuration handling

// thought_signature Tests
- Extraction from tool calls
- Storage in Redis
- Retrieval for subsequent requests
- Separation from user responses
```

### Integration Tests
```bash
# Request Flow Tests
- POST /v1/chat/completions (OpenAI format)
- POST /v1/messages (Anthropic format)
- POST /v1beta/gemini (Gemini format)
- Streaming responses
- Error handling

# Provider Tests
- OpenRouter connectivity
- Direct provider connections
- Failover behavior
- Timeout handling
```

### Performance Tests
```bash
# Load Testing
- 100 concurrent requests
- 1000 concurrent requests
- Large payload handling
- Sustained load over time
```

## 🎯 Release Planning

### v5.1 (Next Release - Critical Fixes)
- [ ] Request size limits
- [ ] Basic unit test suite
- [ ] Deploy v5+ to production
- [ ] Basic integration tests

### v5.2 (Quality & Reliability)
- [ ] Circuit breaker implementation
- [ ] Comprehensive integration tests
- [ ] Error handling improvements
- [ ] Health check enhancements

### v5.3 (Observability)
- [ ] Structured logging
- [ ] Enhanced metrics
- [ ] Performance testing
- [ ] Rate limiting

### v6.0 (Future Features)
- [ ] Response caching
- [ ] CI/CD pipeline
- [ ] Advanced plugins
- [ ] Additional protocols

## 🔗 Useful References

- **Project Context & Status**: [AI_CONTEXT.md](AI_CONTEXT.md) - Current production state, deployed version details, and implementation status
- **Implementation Guide**: [PLAN.md](PLAN.md) - Architectural blueprint and technical specifications
- **Main Proxy**: [cmd/proxy/main.go](cmd/proxy/main.go) - Full-featured version with thought_signature support (v5+)
- **Simple Proxy**: [cmd/simple-proxy/main.go](cmd/simple-proxy/main.go) - Lightweight version currently deployed (v2.0)
- **Deployment**: `/home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/` - Kubernetes manifests and Flux configuration

## 📝 Notes

1. **Current Production**: v2.0 (simple-proxy) is stable and handling traffic
2. **v5+ Status**: Ready with thought_signature support and Redis integration
3. **Testing Gap**: 0% test coverage - highest priority item
4. **Security**: Request size limits are critical for DoS protection
5. **Deployment**: Manual process currently, automation planned for v6.0

---

**Last Updated**: 2025-12-20
**Next Review**: 2025-12-27
**Owner**: Development Team