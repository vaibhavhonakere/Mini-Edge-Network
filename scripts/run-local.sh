#!/usr/bin/env bash
set -euo pipefail

# Start registry
go run ./cmd/registry &
REGISTRY_PID=$!
sleep 1

# Start two workers
WORKER_ID=worker-1 WORKER_ADDR=:7101 WORKER_ADVERTISE_ADDR=http://localhost:7101 go run ./cmd/worker &
WORKER1_PID=$!
WORKER_ID=worker-2 WORKER_ADDR=:7102 WORKER_ADVERTISE_ADDR=http://localhost:7102 go run ./cmd/worker &
WORKER2_PID=$!
sleep 1

# Start gateway
go run ./cmd/gateway &
GATEWAY_PID=$!

cleanup() {
  kill "$GATEWAY_PID" "$WORKER1_PID" "$WORKER2_PID" "$REGISTRY_PID" 2>/dev/null || true
}
trap cleanup EXIT

sleep 2

curl -s -X POST http://localhost:7201/route \
  -H 'content-type: application/json' \
  -d '{"request_id":"r1","key":"demo","payload":"hello"}'
echo

wait
