# NetMesh MVP (Starter)

This is the first runnable MVP for a mini edge-network project.

Current scope:
- `registry`: tracks workers, heartbeats, health status
- `worker`: registers with registry, sends periodic heartbeats, processes requests
- `gateway`: accepts client traffic and routes to healthy workers using round robin
- `proto/`: gRPC/protobuf contracts for the next iteration

## Architecture (MVP)

Client -> Gateway (`/route`) -> Worker (`/process`)

Gateway -> Registry (`/workers?healthy=true`)

Worker -> Registry (`/register`, `/heartbeat`)

## Run locally

```bash
make run-local
```

The script starts:
- registry on `:7001`
- worker-1 on `:7101`
- worker-2 on `:7102`
- gateway on `:7201`

Then it sends one test request to the gateway.

## Manual test

```bash
curl -s -X POST http://localhost:7201/route \
  -H 'content-type: application/json' \
  -d '{"request_id":"r1","key":"demo","payload":"hello"}'
```

## Next step: enable gRPC

1. Install `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`
2. Generate Go stubs:

```bash
bash scripts/gen-proto.sh
```

3. Replace internal HTTP service-to-service calls with gRPC.
