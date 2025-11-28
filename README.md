# otel-playground

A simple playground project to experiment with OpenTelemetry instrumentation in Golang and nginx.

> Note: this is not quality code, it's just for learning purposes with lots of shortcuts, bad practices and copy-paste. The focus is on learning OpenTelemetry, not writing production-ready code.

![otel-playground](.readme/jaeger.png)

## How to run

**Prerequisites:** Docker and Docker Compose

```bash
# Start all services
docker-compose up --build -d

# `curl` to trigger the main service and generate traces
curl http://localhost:8080/foobar
curl http://localhost:8080/foobar

# Access Jaeger UI for traces at:
# http://localhost:16686

# To stop and remove all services
docker-compose down
```

## Architecture

The playground consists of:

- **nginx**: Entry point with OpenTelemetry instrumentation
- **service-foobar**: Main Go service that orchestrates calls
- **micro-random**: Go microservice that generates random numbers
- **micro-sum**: Go microservice that calculates sums
- **otel-collector**: Collects and exports telemetry data
- **jaeger**: Distributed tracing backend and UI
