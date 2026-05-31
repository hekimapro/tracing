package main

import (
    "context"
    "fmt"
    "net/http"
    "sync"
    "time"

    "github.com/hekimapro/tracing"
)

func main() {
    fmt.Println("=== Tracing Package Examples ===")

    // Example 1: Basic ID generation
    exampleBasicGeneration()

    // Example 2: Context propagation
    exampleContextPropagation()

    // Example 3: HTTP middleware simulation
    exampleHTTPMiddleware()

    // Example 4: Background goroutine with context copy
    exampleBackgroundGoroutine()

    // Example 5: Multi-service simulation
    exampleMultiService()
}

func exampleBasicGeneration() {
    fmt.Println("1. Basic ID Generation")
    fmt.Println("   ------------------")

    tracer := tracing.New()

    // Generate a trace ID for a business transaction
    traceID := tracer.NewTraceID()
    fmt.Printf("   Trace ID: %s (32 characters)\n", traceID)

    // Generate a request ID for a specific HTTP call
    requestID := tracer.NewRequestID()
    fmt.Printf("   Request ID: %s (16 characters)\n", requestID)

    // Generate a span ID for hierarchical tracing
    spanID := tracer.NewParentSpanID()
    fmt.Printf("   Span ID: %s (16 characters)\n", spanID)

    fmt.Println()
}

func exampleContextPropagation() {
    fmt.Println("2. Context Propagation")
    fmt.Println("   -------------------")

    tracer := tracing.New()

    // Start with empty context
    ctx := context.Background()

    // Add trace ID and request ID to context
    ctx = tracer.WithTraceID(ctx, tracer.NewTraceID())
    ctx = tracer.WithRequestID(ctx, tracer.NewRequestID())

    // Simulate passing through layers
    processRequest(ctx)

    fmt.Println()
}

func processRequest(ctx context.Context) {
    traceID := tracing.TraceIDFromContext(ctx)
    requestID := tracing.RequestIDFromContext(ctx)

    fmt.Printf("   Processing request - Trace: %s, Request: %s\n", traceID[:8], requestID[:8])

    // Simulate database layer
    queryDatabase(ctx)
}

func queryDatabase(ctx context.Context) {
    traceID := tracing.TraceIDFromContext(ctx)
    fmt.Printf("   Database query with trace ID: %s...\n", traceID[:8])
}

func exampleHTTPMiddleware() {
    fmt.Println("3. HTTP Middleware Simulation")
    fmt.Println("   --------------------------")

    tracer := tracing.New()

    // Create HTTP handler with tracing middleware
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Extract tracing information from request context
        traceID := tracing.TraceIDFromContext(r.Context())
        requestID := tracing.RequestIDFromContext(r.Context())

        fmt.Printf("   Handler received - Trace: %s, Request: %s\n", traceID[:8], requestID[:8])

        // Set response headers
        w.Header().Set("X-Trace-ID", traceID)
        w.Header().Set("X-Request-ID", requestID)
    })

    // Tracing middleware
    tracingMiddleware := func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            traceID := tracer.NewTraceID()
            requestID := tracer.NewRequestID()

            // Add to context
            ctx := tracer.WithTraceID(r.Context(), traceID)
            ctx = tracer.WithRequestID(ctx, requestID)

            // Set headers
            w.Header().Set("X-Trace-ID", traceID)
            w.Header().Set("X-Request-ID", requestID)

            // Call next handler with updated context
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }

    // Apply middleware
    wrappedHandler := tracingMiddleware(handler)

    // Simulate request
    req, _ := http.NewRequest("GET", "/api/users", nil)
    resp := &mockResponseWriter{headers: make(http.Header)}

    wrappedHandler.ServeHTTP(resp, req)

    fmt.Printf("   Response headers: Trace=%s, Request=%s\n",
        resp.headers.Get("X-Trace-ID")[:8],
        resp.headers.Get("X-Request-ID")[:8])

    fmt.Println()
}

func exampleBackgroundGoroutine() {
    fmt.Println("4. Background Goroutine with Context Copy")
    fmt.Println("   --------------------------------------")

    tracer := tracing.New()

    // Parent context with tracing
    parentCtx := context.Background()
    parentCtx = tracer.WithTraceID(parentCtx, tracer.NewTraceID())
    parentCtx = tracer.WithRequestID(parentCtx, tracer.NewRequestID())

    parentTraceID := tracing.TraceIDFromContext(parentCtx)
    fmt.Printf("   Parent trace ID: %s...\n", parentTraceID[:8])

    var waitGroup sync.WaitGroup
    waitGroup.Add(1)

    // Start background goroutine
    go func() {
        defer waitGroup.Done()

        // Copy tracing context to background
        backgroundCtx := tracing.Copy(parentCtx, context.Background())
        backgroundTraceID := tracing.TraceIDFromContext(backgroundCtx)

        fmt.Printf("   Background trace ID: %s... (inherited)\n", backgroundTraceID[:8])

        // Simulate work
        time.Sleep(10 * time.Millisecond)
    }()

    waitGroup.Wait()
    fmt.Println()
}

func exampleMultiService() {
    fmt.Println("5. Multi-Service Transaction Simulation")
    fmt.Println("   -----------------------------------")

    tracer := tracing.New()

    // API Gateway receives request
    gatewayTraceID := tracer.NewTraceID()
    gatewayRequestID := tracer.NewRequestID()
    fmt.Printf("   [API Gateway] Trace: %s, Request: %s\n", gatewayTraceID[:8], gatewayRequestID[:8])

    ctx := context.Background()
    ctx = tracer.WithTraceID(ctx, gatewayTraceID)
    ctx = tracer.WithRequestID(ctx, gatewayRequestID)

    // Call User Service
    userServiceResponse := callUserService(ctx, tracer)

    // Call Order Service with same trace ID
    orderServiceResponse := callOrderService(ctx, tracer)

    fmt.Printf("   Transaction completed: User=%s, Order=%s\n",
        userServiceResponse[:8], orderServiceResponse[:8])
    fmt.Println()
}

func callUserService(ctx context.Context, tracer *tracing.Tracer) string {
    traceID := tracing.TraceIDFromContext(ctx)
    serviceTraceID := tracer.NewTraceID() // New trace for internal call

    fmt.Printf("   [User Service] Received trace: %s..., using internal trace: %s...\n",
        traceID[:8], serviceTraceID[:8])

    // Simulate processing
    time.Sleep(5 * time.Millisecond)

    return serviceTraceID
}

func callOrderService(ctx context.Context, tracer *tracing.Tracer) string {
    traceID := tracing.TraceIDFromContext(ctx)
    serviceTraceID := tracer.NewTraceID()

    fmt.Printf("   [Order Service] Received trace: %s..., using internal trace: %s...\n",
        traceID[:8], serviceTraceID[:8])

    // Simulate processing
    time.Sleep(5 * time.Millisecond)

    return serviceTraceID
}

// mockResponseWriter implements http.ResponseWriter for testing
type mockResponseWriter struct {
    headers http.Header
    status  int
}

func (writer *mockResponseWriter) Header() http.Header {
    if writer.headers == nil {
        writer.headers = make(http.Header)
    }
    return writer.headers
}

func (writer *mockResponseWriter) Write(data []byte) (int, error) {
    return len(data), nil
}

func (writer *mockResponseWriter) WriteHeader(statusCode int) {
    writer.status = statusCode
}