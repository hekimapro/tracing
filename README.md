# tracing

A Go package for distributed request correlation through trace and request IDs. Enables end-to-end observability by generating and propagating unique identifiers via `context.Context` — across HTTP handlers, services, background goroutines, and service boundaries.

## Installation

```bash
go get github.com/hekimapro/tracing
```

## Concepts

The package manages three identifiers:

| Identifier | Length | Purpose |
|---|---|---|
| **Trace ID** | 32 hex chars (16 bytes) | Follows a business transaction across service boundaries |
| **Request ID** | 16 hex chars (8 bytes) | Identifies a single HTTP request within a service |
| **Parent Span ID** | 16 hex chars (8 bytes) | Links a child operation back to its parent span |

All IDs are generated from `crypto/rand` — cryptographically random and collision-resistant.

## Quick Start

```go
import "github.com/hekimapro/tracing"

tracer := tracing.New()

// Generate IDs
traceID   := tracer.NewTraceID()
requestID := tracer.NewRequestID()

// Attach to context
ctx := tracer.WithTraceID(context.Background(), traceID)
ctx  = tracer.WithRequestID(ctx, requestID)

// Extract anywhere downstream
tracing.TraceIDFromContext(ctx)   // "a3f1c9..."
tracing.RequestIDFromContext(ctx) // "7b2e4d..."
```

## HTTP Middleware

The most common pattern is to generate IDs at the edge and propagate them through the request context:

```go
func tracingMiddleware(tracer *tracing.Tracer, next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Honour incoming trace ID from upstream service, or start a new trace
        traceID := r.Header.Get("X-Trace-ID")
        if traceID == "" {
            traceID = tracer.NewTraceID()
        }

        requestID := tracer.NewRequestID()

        ctx := tracer.WithTraceID(r.Context(), traceID)
        ctx  = tracer.WithRequestID(ctx, requestID)

        // Echo IDs back in response headers for clients and load balancers
        w.Header().Set("X-Trace-ID", traceID)
        w.Header().Set("X-Request-ID", requestID)

        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

## Extracting IDs

Three package-level functions read IDs from any context. They return an empty string if the ID is not present — no error to handle.

```go
traceID   := tracing.TraceIDFromContext(ctx)
requestID := tracing.RequestIDFromContext(ctx)
spanID    := tracing.ParentSpanFromContext(ctx)
```

## Parent Spans

Use `WithParentSpan` when fanning out to downstream calls so each child operation can be linked back to its origin:

```go
func (s *OrderService) PlaceOrder(ctx context.Context, order Order) error {
    spanID := s.tracer.NewParentSpanID()
    ctx     = s.tracer.WithParentSpan(ctx, spanID)

    // Both calls now carry the same parent span
    if err := s.inventory.Reserve(ctx, order.Items); err != nil {
        return err
    }
    return s.payment.Charge(ctx, order.Total)
}
```

## Propagating to Background Goroutines

When spawning goroutines, the original request context will be cancelled when the HTTP handler returns. Use `tracing.Copy` to carry tracing IDs into a fresh background context:

```go
func (s *NotificationService) SendAsync(ctx context.Context, userID int) {
    bgCtx := tracing.Copy(ctx, context.Background())

    go func() {
        // bgCtx carries traceID, requestID, and parentSpan
        // but is not tied to the HTTP request lifecycle
        s.send(bgCtx, userID)
    }()
}
```

## Integration with Structured Logging

IDs become most useful when attached to every log line. Combine with a structured logger (such as [`github.com/hekimapro/logger`](https://github.com/hekimapro/logger)) to correlate all log entries for a request:

```go
func handleGetUser(log logger.Logger, tracer *tracing.Tracer) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        ctx := r.Context()

        // Create a child logger with tracing fields baked in
        requestLog := log.With(
            "trace_id",   tracing.TraceIDFromContext(ctx),
            "request_id", tracing.RequestIDFromContext(ctx),
        )

        requestLog.Info(ctx, "Fetching user", "user_id", 42)
        // {"trace_id":"a3f1c9...","request_id":"7b2e4d...","msg":"Fetching user","user_id":42}
    }
}
```

## API Reference

### `Tracer`

| Method | Returns | Description |
|---|---|---|
| `New()` | `*Tracer` | Creates a new stateless tracer |
| `NewTraceID()` | `string` | Generates a 32-char hex trace ID |
| `NewRequestID()` | `string` | Generates a 16-char hex request ID |
| `NewParentSpanID()` | `string` | Generates a 16-char hex span ID |
| `WithTraceID(ctx, id)` | `context.Context` | Attaches trace ID to context |
| `WithRequestID(ctx, id)` | `context.Context` | Attaches request ID to context |
| `WithParentSpan(ctx, id)` | `context.Context` | Attaches parent span ID to context |

### Package-Level Functions

| Function | Returns | Description |
|---|---|---|
| `TraceIDFromContext(ctx)` | `string` | Extracts trace ID, or `""` if absent |
| `RequestIDFromContext(ctx)` | `string` | Extracts request ID, or `""` if absent |
| `ParentSpanFromContext(ctx)` | `string` | Extracts parent span ID, or `""` if absent |
| `Copy(src, dst)` | `context.Context` | Copies all tracing IDs from one context to another |

`Tracer` is stateless and safe for concurrent use by multiple goroutines.

## License

See [LICENSE](LICENSE).
