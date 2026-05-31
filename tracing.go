// Package tracing provides distributed request correlation through trace and request IDs.
// This package enables end-to-end observability by generating and propagating
// unique identifiers through context.Context.
//
// The package uses two types of identifiers:
//   - Trace ID: Follows a business transaction across service boundaries
//   - Request ID: Identifies a single HTTP request within a service
package tracing

import (
    "context"
    "crypto/rand"
    "encoding/hex"
)

// Internal context keys to prevent collisions with other packages
type contextKey string

const (
    traceIDKey   contextKey = "app_trace_id"
    requestIDKey contextKey = "app_request_id"
    parentSpanKey contextKey = "app_parent_span"
)

// Tracer generates and manages correlation identifiers.
// It is stateless and safe for concurrent use by multiple goroutines.
type Tracer struct {
    // No internal state - pure functions
}

// New creates a new tracer instance ready for use.
func New() *Tracer {
    return &Tracer{}
}

// NewTraceID generates a random trace identifier.
// Returns a 32-character hexadecimal string (16 random bytes).
func (tracer *Tracer) NewTraceID() string {
    randomBytes := make([]byte, 16)
    _, _ = rand.Read(randomBytes)
    return hex.EncodeToString(randomBytes)
}

// NewRequestID generates a random request identifier.
// Returns a 16-character hexadecimal string (8 random bytes).
func (tracer *Tracer) NewRequestID() string {
    randomBytes := make([]byte, 8)
    _, _ = rand.Read(randomBytes)
    return hex.EncodeToString(randomBytes)
}

// NewParentSpanID generates an identifier for a parent span.
func (tracer *Tracer) NewParentSpanID() string {
    randomBytes := make([]byte, 8)
    _, _ = rand.Read(randomBytes)
    return hex.EncodeToString(randomBytes)
}

// WithTraceID attaches a trace identifier to the context.
func (tracer *Tracer) WithTraceID(parentContext context.Context, traceIdentifier string) context.Context {
    return context.WithValue(parentContext, traceIDKey, traceIdentifier)
}

// WithRequestID attaches a request identifier to the context.
func (tracer *Tracer) WithRequestID(parentContext context.Context, requestIdentifier string) context.Context {
    return context.WithValue(parentContext, requestIDKey, requestIdentifier)
}

// WithParentSpan attaches a parent span identifier to the context.
func (tracer *Tracer) WithParentSpan(parentContext context.Context, spanIdentifier string) context.Context {
    return context.WithValue(parentContext, parentSpanKey, spanIdentifier)
}

// TraceIDFromContext extracts the trace identifier from the context.
func TraceIDFromContext(requestContext context.Context) string {
    if traceIdentifier, ok := requestContext.Value(traceIDKey).(string); ok {
        return traceIdentifier
    }
    return ""
}

// RequestIDFromContext extracts the request identifier from the context.
func RequestIDFromContext(requestContext context.Context) string {
    if requestIdentifier, ok := requestContext.Value(requestIDKey).(string); ok {
        return requestIdentifier
    }
    return ""
}

// ParentSpanFromContext extracts the parent span identifier from the context.
func ParentSpanFromContext(requestContext context.Context) string {
    if spanIdentifier, ok := requestContext.Value(parentSpanKey).(string); ok {
        return spanIdentifier
    }
    return ""
}

// Copy adds all tracing identifiers from source context to destination context.
// Useful when creating background goroutines that should inherit parent tracing.
func Copy(sourceContext, destinationContext context.Context) context.Context {
    result := destinationContext

    if traceID := TraceIDFromContext(sourceContext); traceID != "" {
        result = context.WithValue(result, traceIDKey, traceID)
    }

    if requestID := RequestIDFromContext(sourceContext); requestID != "" {
        result = context.WithValue(result, requestIDKey, requestID)
    }

    if parentSpan := ParentSpanFromContext(sourceContext); parentSpan != "" {
        result = context.WithValue(result, parentSpanKey, parentSpan)
    }

    return result
}