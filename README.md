# LGTM Observability SDK (Go)

A "plug-and-play" observability SDK for Go services using the Gin framework, pre-configured for the Grafana LGTM stack.

## Features

- **Zero-config OTel**: Automatic setup for Traces, Metrics, and Logs via gRPC.
- **Hexagonal Architecture**: Core logic isolated from OpenTelemetry dependencies.
- **Fail-Fast**: Panics on startup if mandatory configuration is missing.
- **Canonical Logging**: Structured JSON logs for every request with TraceID/SpanID.
- **Sanitization**: Automatic redaction of sensitive data in query parameters.
- **Tail-based Sampling**: High-priority marking for error traces (5xx or explicit errors).
- **Graceful Shutdown**: Ensures all buffered telemetry is flushed before exit.

## Installation

```bash
go get github.com/alanfranciscos/lgtm-observability-sdk-go
```

## Quick Start

```go
package main

import (
    "context"
    "github.com/alanfranciscos/lgtm-observability-sdk-go/pkg/telemetry"
    "github.com/alanfranciscos/lgtm-observability-sdk-go/pkg/telemetry/middleware"
    "github.com/gin-gonic/gin"
)

func main() {
    ctx := context.Background()

    // 1. Initialize SDK (requires env vars)
    telemetry.Init(ctx)
    defer telemetry.Shutdown(ctx)

    r := gin.New()
    
    // 2. Use Middleware
    r.Use(middleware.GinMiddleware("my-service"))
    
    r.GET("/ping", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "pong"})
    })

    r.Run()
}
```

## Mandatory Environment Variables

| Variable | Description | Example |
| :--- | :--- | :--- |
| `OTEL_SERVICE_NAME` | Name of the service | `user-api` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | OTLP gRPC collector endpoint | `localhost:4317` |

## Development

Use the provided `Makefile`:

- `make build`: Compile the SDK.
- `make test`: Run unit tests.
- `make lint`: Run golangci-lint.
- `make example`: Run the Gin example.
