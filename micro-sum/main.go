package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
)

const SERVICE_NAME = "micro-sum"

var tracer = otel.Tracer(SERVICE_NAME)

func sum(ctx context.Context, a, b int) int {
	_, span := tracer.Start(ctx, "sum")
	defer span.End()

	span.AddEvent("Calculating sum")
	result := a + b

	span.SetAttributes(
		attribute.Int("sum.a", a),
		attribute.Int("sum.b", b),
		attribute.Int("sum.result", result,),
	)

	return result
}

func handleSum(w http.ResponseWriter, r *http.Request) {
	// Extract trace context from incoming request headers
	ctx := otel.GetTextMapPropagator().Extract(r.Context(), propagation.HeaderCarrier(r.Header))
	ctx, span := tracer.Start(ctx, "handleSum")
	defer span.End()

	num1 := r.URL.Query().Get("num1")
	num2 := r.URL.Query().Get("num2")

	// For simplicity, we assume num1 and num2 are valid integers
	var a, b int
	fmt.Sscanf(num1, "%d", &a)
	fmt.Sscanf(num2, "%d", &b)

	span.AddEvent("Summing two numbers")
	sum := sum(ctx, a, b)

	// Simulate some work with random delay between 10ms and 600ms
	delay := time.Duration(10+rand.Intn(591)) * time.Millisecond
	time.Sleep(delay)

	resp := struct {
		Sum int `json:"sum"`
	}{
		Sum: sum,
	}

	span.SetAttributes(
		attribute.Int("handleSum.num1", a),
		attribute.Int("handleSum.num2", b),
		attribute.Int("handleSum.result", sum),
	)

	span.AddEvent("Sending response")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

func main() {
	ctx := context.Background()

	stdoutTraceExporter, _ := stdouttrace.New(stdouttrace.WithPrettyPrint())
	otlpTraceExporter, _ := otlptracehttp.New(ctx)
	traceResource, _ := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(SERVICE_NAME),
		),
	)
	tracerProvider := trace.NewTracerProvider(
		trace.WithBatcher(stdoutTraceExporter),
		trace.WithBatcher(otlpTraceExporter),
		trace.WithResource(traceResource),
	)
	defer func() { _ = tracerProvider.Shutdown(nil) }()
	otel.SetTracerProvider(tracerProvider)

	// Set up propagation (W3C Trace Context is the standard)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	http.HandleFunc("/sum", handleSum)
	fmt.Println("Starting server on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
