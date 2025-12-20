#!/bin/bash

# Test script for LLM Dialect Proxy deployment
set -e

NAMESPACE="llm-gateway"
SERVICE_NAME="llm-dialect-proxy"

echo "Testing LLM Dialect Proxy deployment..."
echo "Namespace: ${NAMESPACE}"
echo "Service: ${SERVICE_NAME}"
echo ""

# Check if deployment exists
echo "1. Checking deployment status..."
kubectl get deployment -n ${NAMESPACE} ${SERVICE_NAME}

# Check pods
echo ""
echo "2. Checking pods..."
kubectl get pods -n ${NAMESPACE} -l app=${SERVICE_NAME}

# Wait for pods to be ready
echo ""
echo "3. Waiting for pods to be ready..."
kubectl wait --for=condition=available --timeout=300s deployment/${SERVICE_NAME} -n ${NAMESPACE}

# Check service
echo ""
echo "4. Checking service..."
kubectl get service -n ${NAMESPACE} ${SERVICE_NAME}

# Get pod logs
echo ""
echo "5. Getting pod logs..."
POD_NAME=$(kubectl get pods -n ${NAMESPACE} -l app=${SERVICE_NAME} -o jsonpath='{.items[0].metadata.name}')
echo "Logs for pod: ${POD_NAME}"
kubectl logs -n ${NAMESPACE} ${POD_NAME} --tail=20

# Test health endpoint
echo ""
echo "6. Testing health endpoint..."
kubectl port-forward -n ${NAMESPACE} svc/${SERVICE_NAME} 8080:8080 &
PF_PID=$!
sleep 5

echo "Health check response:"
curl -s http://localhost:8080/health | jq '.' 2>/dev/null || curl -s http://localhost:8080/health

echo ""
echo "7. Testing ready endpoint:"
curl -s http://localhost:8080/ready | jq '.' 2>/dev/null || curl -s http://localhost:8080/ready

# Clean up port forward
kill $PF_PID 2>/dev/null || true

echo ""
echo "✅ Deployment test completed!"
echo ""
echo "To test with a real request:"
echo "kubectl port-forward -n ${NAMESPACE} svc/${SERVICE_NAME} 8080:8080"
echo "curl -X POST http://localhost:8080/v1/chat/completions \\"
echo "  -H 'Content-Type: application/json' \\"
echo "  -H 'Authorization: Bearer YOUR-API-KEY' \\"
echo "  -d '{\"model\": \"gpt-3.5-turbo\", \"messages\": [{\"role\": \"user\", \"content\": \"Hello!\"}]}'"