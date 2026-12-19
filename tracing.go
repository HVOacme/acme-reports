package main

import (
	"context"
	"net/http"
	"os"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// tracing exports spans with the OTEL_* settings HVO gives every app, so
// each run shows in HVO with its calls to the API and the buckets. With no
// endpoint set (local runs) it does nothing.
func tracing(ctx context.Context) func() {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		return func() {}
	}
	exp, err := otlptracehttp.New(ctx)
	if err != nil {
		return func() {}
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp))
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	// A cron run is short: flush before the process ends.
	return func() { _ = tp.Shutdown(context.Background()) }
}

// traced is an HTTP transport whose calls are client spans.
var traced http.RoundTripper = otelhttp.NewTransport(http.DefaultTransport)

var tracer = otel.Tracer("acme-reports")
