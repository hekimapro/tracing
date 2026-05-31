package tracing

import (
	"context"
	"testing"
)

func TestNewTracer(t *testing.T) {
	tracer := New()
	if tracer == nil {
		t.Errorf("Expected non-nil tracer")
	}
}

func TestNewTraceID(t *testing.T) {
	tracer := New()

	traceID := tracer.NewTraceID()

	// Should be 32 characters (16 bytes hex encoded)
	if len(traceID) != 32 {
		t.Errorf("Expected trace ID length 32, got %d", len(traceID))
	}

	// Should be different each time
	secondTraceID := tracer.NewTraceID()
	if traceID == secondTraceID {
		t.Errorf("Expected different trace IDs, got same: %s", traceID)
	}
}

func TestNewRequestID(t *testing.T) {
	tracer := New()

	requestID := tracer.NewRequestID()

	// Should be 16 characters (8 bytes hex encoded)
	if len(requestID) != 16 {
		t.Errorf("Expected request ID length 16, got %d", len(requestID))
	}

	// Should be different each time
	secondRequestID := tracer.NewRequestID()
	if requestID == secondRequestID {
		t.Errorf("Expected different request IDs, got same: %s", requestID)
	}
}

func TestWithTraceID(t *testing.T) {
	tracer := New()
	ctx := context.Background()

	expectedTraceID := "abc123def456"
	updatedContext := tracer.WithTraceID(ctx, expectedTraceID)

	extractedTraceID := TraceIDFromContext(updatedContext)
	if extractedTraceID != expectedTraceID {
		t.Errorf("Expected trace ID %s, got %s", expectedTraceID, extractedTraceID)
	}

	// Original context should not be modified
	originalTraceID := TraceIDFromContext(ctx)
	if originalTraceID != "" {
		t.Errorf("Original context was modified, got %s", originalTraceID)
	}
}

func TestWithRequestID(t *testing.T) {
	tracer := New()
	ctx := context.Background()

	expectedRequestID := "req123456"
	updatedContext := tracer.WithRequestID(ctx, expectedRequestID)

	extractedRequestID := RequestIDFromContext(updatedContext)
	if extractedRequestID != expectedRequestID {
		t.Errorf("Expected request ID %s, got %s", expectedRequestID, extractedRequestID)
	}
}

func TestWithParentSpan(t *testing.T) {
	tracer := New()
	ctx := context.Background()

	expectedSpanID := "span789012"
	updatedContext := tracer.WithParentSpan(ctx, expectedSpanID)

	extractedSpanID := ParentSpanFromContext(updatedContext)
	if extractedSpanID != expectedSpanID {
		t.Errorf("Expected span ID %s, got %s", expectedSpanID, extractedSpanID)
	}
}

func TestTraceIDFromContextEmpty(t *testing.T) {
	ctx := context.Background()

	traceID := TraceIDFromContext(ctx)
	if traceID != "" {
		t.Errorf("Expected empty trace ID, got %s", traceID)
	}
}

func TestRequestIDFromContextEmpty(t *testing.T) {
	ctx := context.Background()

	requestID := RequestIDFromContext(ctx)
	if requestID != "" {
		t.Errorf("Expected empty request ID, got %s", requestID)
	}
}

func TestMultipleIDsInContext(t *testing.T) {
	tracer := New()
	ctx := context.Background()

	expectedTraceID := "trace-123"
	expectedRequestID := "request-456"
	expectedSpanID := "span-789"

	ctx = tracer.WithTraceID(ctx, expectedTraceID)
	ctx = tracer.WithRequestID(ctx, expectedRequestID)
	ctx = tracer.WithParentSpan(ctx, expectedSpanID)

	extractedTraceID := TraceIDFromContext(ctx)
	extractedRequestID := RequestIDFromContext(ctx)
	extractedSpanID := ParentSpanFromContext(ctx)

	if extractedTraceID != expectedTraceID {
		t.Errorf("Trace ID mismatch: expected %s, got %s", expectedTraceID, extractedTraceID)
	}

	if extractedRequestID != expectedRequestID {
		t.Errorf("Request ID mismatch: expected %s, got %s", expectedRequestID, extractedRequestID)
	}

	if extractedSpanID != expectedSpanID {
		t.Errorf("Span ID mismatch: expected %s, got %s", expectedSpanID, extractedSpanID)
	}
}

func TestCopy(t *testing.T) {
	tracer := New()
	sourceContext := context.Background()

	// Add IDs to source context
	traceID := "trace-source-123"
	requestID := "request-source-456"
	spanID := "span-source-789"

	sourceContext = tracer.WithTraceID(sourceContext, traceID)
	sourceContext = tracer.WithRequestID(sourceContext, requestID)
	sourceContext = tracer.WithParentSpan(sourceContext, spanID)

	// Create destination context
	destinationContext := context.Background()

	// Copy to destination
	copiedContext := Copy(sourceContext, destinationContext)

	// Verify IDs were copied
	copiedTraceID := TraceIDFromContext(copiedContext)
	copiedRequestID := RequestIDFromContext(copiedContext)
	copiedSpanID := ParentSpanFromContext(copiedContext)

	if copiedTraceID != traceID {
		t.Errorf("Trace ID not copied: expected %s, got %s", traceID, copiedTraceID)
	}

	if copiedRequestID != requestID {
		t.Errorf("Request ID not copied: expected %s, got %s", requestID, copiedRequestID)
	}

	if copiedSpanID != spanID {
		t.Errorf("Span ID not copied: expected %s, got %s", spanID, copiedSpanID)
	}
}

func TestCopyEmptySource(t *testing.T) {
	sourceContext := context.Background()
	destinationContext := context.Background()

	copiedContext := Copy(sourceContext, destinationContext)

	// Should still be a valid context
	if copiedContext == nil {
		t.Errorf("Expected non-nil context")
	}

	traceID := TraceIDFromContext(copiedContext)
	if traceID != "" {
		t.Errorf("Expected empty trace ID, got %s", traceID)
	}
}

func TestTraceIDUniqueness(t *testing.T) {
	tracer := New()

	generatedIDs := make(map[string]bool)
	const iterations = 10000

	for i := 0; i < iterations; i++ {
		traceID := tracer.NewTraceID()
		if generatedIDs[traceID] {
			t.Errorf("Duplicate trace ID generated: %s", traceID)
		}
		generatedIDs[traceID] = true
	}
}

func TestRequestIDUniqueness(t *testing.T) {
	tracer := New()

	generatedIDs := make(map[string]bool)
	const iterations = 10000

	for i := 0; i < iterations; i++ {
		requestID := tracer.NewRequestID()
		if generatedIDs[requestID] {
			t.Errorf("Duplicate request ID generated: %s", requestID)
		}
		generatedIDs[requestID] = true
	}
}

func TestContextValueTypes(t *testing.T) {
	ctx := context.Background()

	// Wrong type should not be extracted
	ctx = context.WithValue(ctx, traceIDKey, 12345) // Store int instead of string

	traceID := TraceIDFromContext(ctx)
	if traceID != "" {
		t.Errorf("Expected empty string for wrong type, got %s", traceID)
	}
}

func TestChainedContextOperations(t *testing.T) {
	tracer := New()
	ctx := context.Background()

	// Chain operations
	ctx = tracer.WithTraceID(ctx, "trace-1")
	ctx = tracer.WithRequestID(ctx, "request-1")
	ctx = tracer.WithTraceID(ctx, "trace-2")     // Overwrite trace ID
	ctx = tracer.WithRequestID(ctx, "request-2") // Overwrite request ID

	finalTraceID := TraceIDFromContext(ctx)
	finalRequestID := RequestIDFromContext(ctx)

	if finalTraceID != "trace-2" {
		t.Errorf("Expected trace ID 'trace-2', got '%s'", finalTraceID)
	}

	if finalRequestID != "request-2" {
		t.Errorf("Expected request ID 'request-2', got '%s'", finalRequestID)
	}
}
