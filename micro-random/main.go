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

const serviceName = "otel-playground-server"

var tracer = otel.Tracer(serviceName)

func getRandomNumber(ctx context.Context, min, max int) int {
	_, span := tracer.Start(ctx, "getRandomNumber")
	defer span.End()

	span.AddEvent("Generating random number")
	result := min + rand.Intn(max-min+1)

	span.SetAttributes(
		attribute.Int("random.min", min),
		attribute.Int("random.max", max),
		attribute.Int("random.result", result),
	)

	return result
}

func handleRandom(w http.ResponseWriter, r *http.Request) {
	// Extract trace context from incoming request headers
	ctx := otel.GetTextMapPropagator().Extract(r.Context(), propagation.HeaderCarrier(r.Header))
	ctx, span := tracer.Start(ctx, "handleRandom")
	defer span.End()

	span.AddEvent("Rolling a 100-sided dice")
	randomNumber := getRandomNumber(ctx, 1, 100)

	// Simulate some work with random delay between 10ms and 600ms
	delay := time.Duration(10+rand.Intn(591)) * time.Millisecond
	time.Sleep(delay)

	resp := struct {
		Roll int `json:"roll"`
	}{
		Roll: randomNumber,
	}

	span.SetAttributes(
		attribute.Int("dice.roll", randomNumber),
		attribute.String("dice.sides", "100"),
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
			semconv.ServiceName("micro-random"),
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

	http.HandleFunc("/random", handleRandom)
	fmt.Println("Starting server on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
