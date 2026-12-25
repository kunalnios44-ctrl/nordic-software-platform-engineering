# ADR-0011: Separate API Liveness from Readiness

- **Status:** Accepted
- **Date:** 2026-12-14
- **Related:** ADR-0003, ADR-0005, ADR-0010

## Context

A process can be alive but not ready to receive traffic, especially while starting or shutting down. One health endpoint cannot express both states clearly.

## Decision

Keep `GET /healthz` as liveness and add `GET /readyz` for traffic readiness. Readiness uses concurrency-safe process state, becomes true when the API starts serving, and becomes false before graceful shutdown. Liveness remains independent.

No external dependency checks are added because the current API request path has no established mandatory remote dependency.

## Consequences

Orchestrators can distinguish restart health from traffic eligibility. The probes do not claim database, external policy service, or production-cluster health.

## Proof

- Routes and handlers: `internal/api/routes.go`, `internal/api/handler.go`
- Atomic readiness state: `internal/api/readiness.go`
- Probe tests: `TestHealthAndReadiness` in `internal/api/handler_test.go`
- Kubernetes probes: `kubernetes/base/deployment.yaml`
