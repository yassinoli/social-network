#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
NETWORK_NAME="social-network-net"
BACKEND_IMAGE="social-network-backend"
FRONTEND_IMAGE="social-network-frontend"
BACKEND_CONTAINER="social-network-backend"
FRONTEND_CONTAINER="social-network-frontend"

echo "Creating docker network if needed..."
docker network inspect "$NETWORK_NAME" >/dev/null 2>&1 || docker network create "$NETWORK_NAME" >/dev/null

echo "Stopping old containers if they exist..."
docker rm -f "$BACKEND_CONTAINER" "$FRONTEND_CONTAINER" >/dev/null 2>&1 || true

echo "Building backend image..."
docker build -t "$BACKEND_IMAGE" "$ROOT_DIR/backend"

echo "Building frontend image..."
docker build -t "$FRONTEND_IMAGE" "$ROOT_DIR/frontend"

echo "Starting backend on http://localhost:8080 ..."
docker run -d \
  --name "$BACKEND_CONTAINER" \
  --network "$NETWORK_NAME" \
  -p 8080:8080 \
  "$BACKEND_IMAGE"

echo "Starting frontend on http://localhost:5173 ..."
docker run -d \
  --name "$FRONTEND_CONTAINER" \
  --network "$NETWORK_NAME" \
  -p 5173:5173 \
  "$FRONTEND_IMAGE"

echo ""
echo "Frontend: http://localhost:5173"
echo "Backend:  http://localhost:8080"
echo ""
echo "The frontend can talk to the backend because the browser will call localhost:8080."
