# GoProxy

> A lightweight HTTP reverse proxy and load balancer built from scratch in Go.
> GoProxy distributes incoming requests across multiple backend servers using round-robin scheduling, monitors backend health, and automatically handles backend failure and recovery.

<br>

## High-level overview

![GoProxy architecture](./goproxy.png)

## Key features

- **HTTP reverse proxy** using Go's standard library
- **Round-robin load balancing**
- **Active health checking** with automatic backend exclusion and recovery
- **Request and response forwarding** with headers, body, and status codes
- **Concurrent-safe backend management** using mutex synchronization
- **Context propagation** and upstream request timeouts
- **Command-line configuration**
- **Dockerized deployment** with multi-stage builds and Docker Compose
- **Unit, integration, and load testing**

## Load Test

GoProxy was tested locally with 1,000 HTTP requests across three backend servers.

| Metric | Result |
| --- | ---: |
| Requests | 1,000 |
| Concurrency | 50 |
| Successful | 1,000 |
| Failed | 0 |
| Average latency | ~11.8 ms |
| Throughput | **~4,123 requests/s** |

> Measured locally using lightweight HTTP backends. Performance depends on hardware, workload, and backend response times.

```bash
hey -n 1000 -c 50 http://localhost:8080/hello
```

## How It Works

1. **Receive** — Accept an incoming HTTP request.
2. **Select** — Choose the next healthy backend using round-robin scheduling.
3. **Forward** — Forward the request with its method, headers, body, and query parameters.
4. **Respond** — Stream the backend response to the client.
5. **Monitor** — Check backend health every five seconds and update availability.

Unavailable backends are automatically excluded and reintroduced upon recovery.

The proxy returns `502 Bad Gateway` on upstream request failure and `503 Service Unavailable` when no healthy backends remain.

## Run locally

### Start the stack

```bash
docker compose up --build -d
```

This starts the proxy and three backend servers on a shared Docker network.

```bash
curl http://localhost:8080/hello
```

Repeat the request to observe round-robin load balancing.

### Test backend failure and recovery

```bash
docker compose stop backend1
```

Requests are routed to the remaining healthy backends after failure detection.

```bash
docker compose start backend1
```

The recovered backend automatically rejoins the rotation.

### Stop the stack

```bash
docker compose down
```

## Configuration

| Flag | Description |
| --- | --- |
| `-port` | Proxy listening address (default `:8080`) |
| `-urls` | Comma-separated backend URLs |

```bash
go run ./cmd/proxy -port=:8080 -urls="http://localhost:8081,http://localhost:8082"
```

## Docker Image Optimization

Multi-stage builds with statically linked Go executables and `scratch` runtime images reduced reported image sizes by approximately **99%** during development.

| Image | Before | After |
| --- | ---: | ---: |
| Proxy | 1.43 GB | ~15 MB |
| Backend | 1.43 GB | ~14 MB |

## Tests

```bash
go test ./...
go test -race ./...
```

Tests cover round-robin selection, unhealthy backend exclusion, empty backend configurations, and HTTP request forwarding.

## Limitations

GoProxy is a learning-oriented implementation, not a production-grade reverse proxy. It does not implement TLS termination, upstream retries, explicit hop-by-hop header filtering, or dynamic backend configuration.

![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?style=flat-square&logo=go&logoColor=white)
![Docker Compose](https://img.shields.io/badge/Docker%20Compose-supported-2496ED?style=flat-square&logo=docker&logoColor=white)
![Dependencies](https://img.shields.io/badge/Dependencies-Standard%20Library-orange?style=flat-square)