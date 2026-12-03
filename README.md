# observability

Shared observability helpers for Edamsop Go services.

## Packages

- `tracing` initializes OpenTelemetry, instruments incoming and outgoing HTTP,
  traces PostgreSQL queries, and provides trace context helpers.
- `logging` provides a best-effort structured Logrus hook for Loki.

Message-broker trace propagation remains in `github.com/edamasop/messaging`,
where Kafka headers are injected and extracted as part of producing and
consuming messages.
