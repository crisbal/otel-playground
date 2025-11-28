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

const SERVICE_NAME = "service-foobar"
const MICRO_RANDOM_HOST = "http://micro-random:8080/random"
const MICRO_SUM_HOST = "http://micro-sum:8081/sum"

var tracer = otel.Tracer(SERVICE_NAME)

func fakeWork(ctx context.Context) {
	_, span := tracer.Start(ctx, "fakeWork")
	defer span.End()

	// Simulate some work with random delay between 10ms and 600ms
	delay := time.Duration(10+rand.Intn(591)) * time.Millisecond
	time.Sleep(delay)
}

func handleFoobar(w http.ResponseWriter, r *http.Request) {
	// Inherit trace context from incoming request headers (nginx)
	ctx := otel.GetTextMapPropagator().Extract(r.Context(), propagation.HeaderCarrier(r.Header))
	ctx, span := tracer.Start(ctx, "handleFoobar")
	defer span.End()

	// Call micro-random twice to get two random numbers
	span.AddEvent("Calling micro-random for first number")
	req1, _ := http.NewRequestWithContext(ctx, "GET", MICRO_RANDOM_HOST, nil)
	// Inject trace context into the outgoing request
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req1.Header))
	resp1, err := http.DefaultClient.Do(req1)
	if err != nil {
		span.RecordError(err)
		http.Error(w, "Failed to get first random number", http.StatusInternalServerError)
		return
	}
	defer resp1.Body.Close()

	var randomResp1 struct {
		Roll int `json:"roll"`
	}
	json.NewDecoder(resp1.Body).Decode(&randomResp1)
	span.SetAttributes(attribute.Int("random.first", randomResp1.Roll))

	span.AddEvent("Calling micro-random for second number")
	req2, _ := http.NewRequestWithContext(ctx, "GET", MICRO_RANDOM_HOST, nil)
	// Inject trace context into the outgoing request
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req2.Header))
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		span.RecordError(err)
		http.Error(w, "Failed to get second random number", http.StatusInternalServerError)
		return
	}
	defer resp2.Body.Close()

	var randomResp2 struct {
		Roll int `json:"roll"`
	}
	json.NewDecoder(resp2.Body).Decode(&randomResp2)
	span.SetAttributes(attribute.Int("random.second", randomResp2.Roll))

	// Call micro-sum to sum the two random numbers
	span.AddEvent("Calling micro-sum to calculate sum")
	sumURL := fmt.Sprintf("%s?num1=%d&num2=%d", MICRO_SUM_HOST, randomResp1.Roll, randomResp2.Roll)
	req3, _ := http.NewRequestWithContext(ctx, "GET", sumURL, nil)
	// Inject trace context into the outgoing request
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req3.Header))
	resp3, err := http.DefaultClient.Do(req3)
	if err != nil {
		span.RecordError(err)
		http.Error(w, "Failed to get sum", http.StatusInternalServerError)
		return
	}
	defer resp3.Body.Close()

	// Fake some additional work with another span
	fakeWork(ctx)
	fakeWork(ctx)

	var sumResp struct {
		Sum int `json:"sum"`
	}
	json.NewDecoder(resp3.Body).Decode(&sumResp);
	span.SetAttributes(attribute.Int("sum.result", sumResp.Sum))

	// Return the final result
	span.AddEvent("Sending response")
	response := struct {
		FirstRoll  int `json:"first_roll"`
		SecondRoll int `json:"second_roll"`
		Sum        int `json:"sum"`
	}{
		FirstRoll:  randomResp1.Roll,
		SecondRoll: randomResp2.Roll,
		Sum:        sumResp.Sum,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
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

	http.HandleFunc("/foobar", handleFoobar)
	fmt.Println("Starting server on :8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}
