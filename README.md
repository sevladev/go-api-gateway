# Go API Gateway

API Gateway from scratch in Go using only the standard library.

## Features

- **Reverse Proxy** with prefix-based routing and path stripping
- **Load Balancer** with Round Robin and Weighted Round Robin strategies
- **Rate Limiter** using Token Bucket algorithm (per client IP)
- **Circuit Breaker** with Closed/Open/Half-Open states (per target)
- **JWT Authentication** with HMAC-SHA256 validation and public paths
- **Response Cache** for GET requests with TTL and eviction
- **Health Checks** with automatic target removal/recovery
- **Middleware Chain** with Logger and CORS support
- **Graceful Shutdown** on SIGINT/SIGTERM

## Requirements

- Go 1.21+

## Quick Start

### 1. Start backend services

```bash
go run ./cmd/testserver -port 3001 -name users-1
go run ./cmd/testserver -port 3002 -name users-2
go run ./cmd/testserver -port 4001 -name orders-1
```

### 2. Start the gateway

```bash
JWT_SECRET=my-secret-key go run ./cmd/gateway -config config.yaml
```

### 3. Test requests

```bash
# Public route (no auth)
curl http://localhost:8080/api/users/login

# Protected route (requires JWT)
TOKEN=$(JWT_SECRET=my-secret-key go run ./cmd/gen-token -user user-123)
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/users/1

# Health check endpoint
curl http://localhost:8080/gateway/health
```

## Configuration

All settings are defined in `config.yaml`:

```yaml
server:
  port: 8080
  read_timeout: 5s
  write_timeout: 10s

auth:
  issuer: go-api-gateway
  # secret is read from JWT_SECRET env var

rate_limit:
  requests_per_second: 100
  burst: 20

circuit_breaker:
  failure_threshold: 5
  timeout: 30s

cache:
  enabled: true
  ttl: 60s
  max_entries: 10000

health_check:
  enabled: true
  path: /health
  interval: 10s
  timeout: 2s
  unhealthy_threshold: 3

services:
  - name: users-api
    prefix: /api/users
    strip_prefix: true
    strategy: round-robin       # round-robin | weighted-round-robin
    auth_required: true
    public_paths:
      - /api/users/login
      - /api/users/register
    targets:
      - url: http://localhost:3001
        weight: 1
      - url: http://localhost:3002
        weight: 1
```

## Environment Variables

| Variable | Description |
|---|---|
| `JWT_SECRET` | Secret key for JWT signature validation (required if `auth_required` is set) |

## Generate JWT Tokens

```bash
JWT_SECRET=my-secret-key go run ./cmd/gen-token -user user-123 -issuer go-api-gateway -ttl 1h
```

## Project Structure

```
go-api-gateway/
├── cmd/
│   ├── gateway/          # gateway entrypoint
│   ├── gen-token/        # JWT token generator
│   └── testserver/       # mock backend for testing
├── internal/
│   ├── auth/             # JWT signing and validation
│   ├── balancer/         # round robin and weighted round robin
│   ├── cache/            # in-memory response cache
│   ├── circuitbreaker/   # circuit breaker per target
│   ├── config/           # YAML config parsing
│   ├── health/           # health check monitoring
│   ├── middleware/        # logger, cors, rate limiter, auth, cache
│   ├── proxy/            # reverse proxy pool
│   └── router/           # prefix-based request routing
├── config.yaml
├── client.http           # REST Client test requests
└── go.mod
```

## Request Flow

```
Client Request
  │
  ├─ Logger          (logs method, path, status, latency, request ID)
  ├─ CORS            (sets Access-Control headers, handles preflight)
  ├─ Rate Limiter    (token bucket per IP, returns 429 if exceeded)
  ├─ Cache           (serves cached GET responses, sets X-Cache header)
  ├─ Router          (matches prefix, selects service)
  │   ├─ Auth        (validates JWT, injects X-User-ID header)
  │   └─ Proxy Pool  (load balances across targets)
  │       ├─ Circuit Breaker  (blocks failing targets, auto-recovery)
  │       └─ Reverse Proxy    (forwards request to backend)
  │
  └─ Response → Client
```
