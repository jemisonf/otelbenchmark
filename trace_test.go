package otelbenchmark

import (
	"context"
	"io"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

func setupTracer(b *testing.B, opts ...sdktrace.TracerProviderOption) func() {
	b.Helper()

	tp := sdktrace.NewTracerProvider(opts...)
	otel.SetTracerProvider(tp)

	return func() {
		_ = tp.Shutdown(context.Background())
	}
}

func newDiscardExporter(b *testing.B) sdktrace.SpanExporter {
	b.Helper()
	exp, err := stdouttrace.New(stdouttrace.WithWriter(io.Discard))
	if err != nil {
		b.Fatal(err)
	}
	return exp
}

// Use HighPriorityWrite as the benchmark request — exercises the most
// attribute-setting and event code paths (priority branching, tags, operation switch).
var benchReq = WorkRequest{
	UserID:    "user-456",
	Operation: "write",
	Priority:  8,
	Tags:      []string{"urgent", "batch", "retry", "flagged"},
}

type doWorkFunc func(context.Context, WorkRequest) error

func benchmarkWithProcessor(b *testing.B, fn doWorkFunc, opts ...sdktrace.TracerProviderOption) {
	b.Helper()
	cleanup := setupTracer(b, opts...)
	defer cleanup()

	tracer := otel.Tracer("otelbenchmark")
	baseCtx := context.Background()
	b.ResetTimer()
	for b.Loop() {
		ctx, span := tracer.Start(baseCtx, "DoWork")
		fn(ctx, benchReq)
		span.End()
	}
}

func BenchmarkNoopTracer(b *testing.B) {
	otel.SetTracerProvider(noop.NewTracerProvider())

	tracer := otel.Tracer("otelbenchmark")
	baseCtx := context.Background()
	for _, tc := range []struct {
		name string
		fn   doWorkFunc
	}{
		{"SetAttrs", DoWork},
		{"SyncPool", DoWorkSyncPool},
		{"NoEvents", DoWorkNoEvents},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				ctx, span := tracer.Start(baseCtx, "DoWork")
				tc.fn(ctx, benchReq)
				span.End()
			}
		})
	}
}

func BenchmarkBatchProcessor(b *testing.B) {
	for _, tc := range []struct {
		name string
		fn   doWorkFunc
	}{
		{"SetAttrs", DoWork},
		{"SyncPool", DoWorkSyncPool},
		{"NoEvents", DoWorkNoEvents},
	} {
		b.Run(tc.name, func(b *testing.B) {
			exp := newDiscardExporter(b)
			benchmarkWithProcessor(b, tc.fn, sdktrace.WithBatcher(exp))
		})
	}
}
