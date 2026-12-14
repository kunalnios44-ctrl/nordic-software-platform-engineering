# Observability

## Current implementation

The platform currently emits structured JSON application logs through Go's `log/slog` package. Request IDs are attached by the API middleware, and policy decisions are written to the audit logger.

A Prometheus-compatible metrics endpoint and distributed tracing are **not implemented yet**. Do not configure dashboards or alerts against metrics that the service does not emit.

## Instrumentation contract

When metrics instrumentation is introduced, expose only bounded-cardinality dimensions. Do not use actor IDs, request IDs, resource names, tokens, or other user-controlled values as metric labels.

Initial metric candidates:

- HTTP request count by method, route template, and status class.
- HTTP request duration histogram by method and route template.
- In-flight HTTP requests.
- Policy evaluation count by decision outcome.

Keep health checks separate from user-facing request traffic. Never include credentials or sensitive request payloads in logs.
