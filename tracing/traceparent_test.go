package tracing

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

func TestTraceParentRoundTrip(t *testing.T) {
	previous := otel.GetTextMapPropagator()
	_, err := Init(context.Background(), Config{ServiceName: "test"})
	if err != nil {
		t.Fatalf("initialize propagator: %v", err)
	}
	t.Cleanup(func() { otel.SetTextMapPropagator(previous) })

	traceID, err := trace.TraceIDFromHex("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	spanID, err := trace.SpanIDFromHex("0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	want := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: traceID,
		SpanID:  spanID,
		Remote:  true,
	})

	ctx := trace.ContextWithRemoteSpanContext(context.Background(), want)
	parent := TraceParent(ctx)
	got := trace.SpanContextFromContext(ContextWithTraceParent(context.Background(), parent))

	if got.TraceID() != want.TraceID() || got.SpanID() != want.SpanID() {
		t.Fatalf("restored span context = %s/%s, want %s/%s", got.TraceID(), got.SpanID(), want.TraceID(), want.SpanID())
	}
}
