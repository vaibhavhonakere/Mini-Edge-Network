#!/usr/bin/env bash
set -euo pipefail

# Requires:
# 1) protoc
# 2) protoc-gen-go
# 3) protoc-gen-go-grpc

protoc \
  --go_out=. \
  --go-grpc_out=. \
  proto/registry.proto \
  proto/worker.proto
