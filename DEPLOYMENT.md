# Kubernetes Deployment Guide

## Overview

The LLM Dialect Proxy is deployed in the `uc1-dev1` Kubernetes cluster as a service that forwards all LLM requests to `llm-gateway.hahomelabs.com`.

## Configuration

### Current Setup

- **Namespace**: `llm-gateway`
- **Service**: `llm-dialect-proxy`
- **Upstream**: `https://llm-gateway.hahomelabs.com`
- **Port**: 8080
- **Replicas**: 2

### Key Features

1. **No API Keys Required**: The proxy acts as a transparent forwarder to the upstream gateway
2. **Universal Format Support**: Accepts requests in any LLM API format (OpenAI, Anthropic, etc.)
3. **Format Translation**: Automatically translates between different LLM API formats
4. **Health Checks**: `/health` and `/ready` endpoints for monitoring
5. **Istio Integration**: Configured with virtual service for mesh routing

## Deployment Files

- `deployment.yaml` - Main deployment configuration
- `service.yaml` - ClusterIP service exposing port 8080
- `virtualservice.yaml` - Istio routing configuration
- `podmonitor.yaml` - Prometheus monitoring
- `kustomization.yaml` - Kustomize configuration

## Environment Variables

```yaml
env:
  # Server configuration
  - name: PROXY_HOST
    value: "0.0.0.0"
  - name: PROXY_PORT
    value: "8080"
  - name: PROXY_READ_TIMEOUT
    value: "30s"
  - name: PROXY_WRITE_TIMEOUT
    value: "30s"

  # Routing configuration
  - name: ROUTES
    value: "*::https://llm-gateway.hahomelabs.com::passthrough::{model}::openai::openai"
```

## API Endpoints

### Health Checks

- **Health**: `GET /health`
- **Ready**: `GET /ready`

### LLM Endpoints

- **Chat Completions**: `POST /v1/chat/completions`
- **Text Completions**: `POST /v1/completions`
- **Models**: `GET /v1/models`

## Usage Examples

### OpenAI Format Request

```bash
kubectl port-forward -n llm-gateway svc/llm-dialect-proxy 8080:8080

curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-api-key" \
  -d '{
    "model": "gpt-3.5-turbo",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

### Anthropic Format Request

```bash
curl -X POST http://localhost:8080/v1/messages \
  -H "Content-Type: application/json" \
  -H "x-api-key: your-api-key" \
  -d '{
    "model": "claude-3-sonnet",
    "max_tokens": 1024,
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

## Monitoring

### Prometheus Metrics

The service exposes metrics at `/metrics` which are scraped by Prometheus.

### Health Monitoring

- Liveness probe checks `/health` every 10 seconds
- Readiness probe checks `/ready` every 5 seconds
- Pods restart after 3 failed liveness checks

## Deployment Commands

### Apply Configuration

```bash
kubectl apply -f /home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/
```

### Check Deployment Status

```bash
kubectl get deployment -n llm-gateway llm-dialect-proxy
kubectl get pods -n llm-gateway -l app=llm-dialect-proxy
```

### View Logs

```bash
kubectl logs -n llm-gateway -l app=llm-dialect-proxy --tail=100
```

### Scale Deployment

```bash
kubectl scale deployment -n llm-gateway llm-dialect-proxy --replicas=3
```

## Testing

Use the provided test script:

```bash
./test-deployment.sh
```

## Security Considerations

1. **Non-root User**: Container runs as user ID 1000
2. **Read-only Root Filesystem**: Configured for security
3. **Drop All Capabilities**: Minimal security profile
4. **Istio mTLS**: Protected by service mesh encryption

## Troubleshooting

### Common Issues

1. **Pod Not Starting**: Check resource limits and image pull status
2. **503 Errors**: Check readiness probe and upstream connectivity
3. **Format Conversion Errors**: Check request format compatibility

### Debug Commands

```bash
# Check events
kubectl get events -n llm-gateway --field-selector involvedObject.name=llm-dialect-proxy

# Port forward for debugging
kubectl port-forward -n llm-gateway svc/llm-dialect-proxy 8080:8080

# Exec into pod
kubectl exec -it -n llm-gateway deployment/llm-dialect-proxy -- /bin/sh
```

## Architecture Flow

```
Client Request → [Istio Ingress] → [llm-dialect-proxy] → [Format Detection] → [Format Translation] → [llm-gateway.hahomelabs.com]
                                                          ↑
                                                [Response Translation]
                                                          ←
```

The proxy acts as a middleware layer that:
1. Accepts requests in any LLM API format
2. Detects the incoming format
3. Translates to OpenAI format for the upstream gateway
4. Forwards the request to `llm-gateway.hahomelabs.com`
5. Translates the response back to the original format
6. Returns to the client