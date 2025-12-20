#!/bin/bash

# Build and push script for LLM Dialect Proxy
# Usage: ./build-and-push.sh [tag]

set -e

# Configuration
REGISTRY="harbor.hahomelabs.com"
PROJECT="llm-dialect-proxy"
IMAGE_NAME="${PROJECT}/${PROJECT}"
TAG=${1:-v1.0.0-echo}
FULL_IMAGE="${REGISTRY}/${IMAGE_NAME}:${TAG}"

echo "Building LLM Dialect Proxy..."
echo "Registry: ${REGISTRY}"
echo "Image: ${FULL_IMAGE}"

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "Error: Docker is not installed"
    exit 1
fi

# Check if we're logged into the registry
echo "Checking Docker registry authentication..."
if ! docker info | grep -q "${REGISTRY}"; then
    echo "Please log into the registry first:"
    echo "docker login ${REGISTRY}"
    exit 1
fi

# Build the image
echo "Building Docker image..."
docker build -t ${FULL_IMAGE} .
docker tag ${FULL_IMAGE} ${REGISTRY}/${IMAGE_NAME}:latest

# Push the image
echo "Pushing Docker image..."
docker push ${FULL_IMAGE}
docker push ${REGISTRY}/${IMAGE_NAME}:latest

echo "Done! Image pushed: ${FULL_IMAGE}"
echo ""
echo "To deploy to Kubernetes, run:"
echo "kubectl apply -f /home/coder/flux/apps/base/llm-gateway/llm-dialect-proxy/"