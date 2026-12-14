# ADR-0011: Separate API Liveness from Readiness

- **Status:** Proposed
- **Date:** 2026-12-14
- **Decision owners:** Project maintainers
- **Related:** ADR-0003 — Security Model; ADR-0005 — Architecture Style; ADR-0010 — Bound HTTP Server Lifetime and Drain Requests Gracefully

## Context

The platform API currently exposes one public health route: `GET /healthz`. In `internal/api/handler.go`, the handler always returns HTTP 200 with a static `status: ok` field and the build version. The route is registered in `internal/api/routes.go` outside the bearer-token-protected policy endpoint.

That response confirms only that the handler was reached and could construct its response. It does not distinguish two operational questions:

- **Liveness:** Is the process alive and able to continue running, or should an orchestrator restart it?
- **Readiness:** Should this instance receive new application traffic right now?

These questions have different failure semantics. A process can be alive while intentionally not ready to receive traffic, such as during startup or graceful termination. Conversely, making liveness depend on every downstream dependency can cause restart loops during a dependency outage, even when restarting the API cannot repair that dependency.

The current API is a modular monolith whose policy evaluator is constructed in-process. The inspected API wiring does not establish a database, remote policy service, or other mandatory runtime dependency that a readiness probe could currently verify. The security worker has separate runtime prerequisites (OPA, Trivy, a policy directory, and a configured image), but it is a different process and currently exposes no HTTP health endpoint.

ADR-0010 defines bounded HTTP server shutdown and explicitly leaves liveness/readiness semantics outside its scope. This ADR records the missing API health contract without claiming that the service is deployed or orchestrated.

## Decision

Define separate liveness and readiness semantics for the platform API.

1. **Keep `GET /healthz` as the liveness endpoint for compatibility.** A successful response means the API process can execute its health handler. It must not perform remote dependency checks or report readiness.
2. **Add `GET /readyz` as the traffic-readiness endpoint.** Return HTTP 200 only after configuration has been validated, the API handler and router have been constructed, and the process has entered its serving phase.
3. **Make readiness process-state aware.** Once graceful shutdown begins, mark the instance not ready before draining the HTTP server. Readiness must remain false for the rest of that process lifetime.
4. **Use an explicit readiness state.** The state must be concurrency-safe because health requests and signal-driven shutdown can execute on different goroutines. Do not infer readiness from a mutable package-global flag without a clear owner and lifecycle.
5. **Keep liveness independent from readiness.** A not-ready response must not cause the liveness endpoint to fail. This prevents an intentional drain or a temporary dependency problem from automatically becoming a restart instruction.
6. **Check only dependencies that are actually required by the API request path.** If a future implementation introduces a mandatory database, remote policy service, or other dependency, readiness may include a bounded, context-aware check for that dependency. Optional integrations must not make the API unready.
7. **Do not invent dependency checks today.** The current evaluator is constructed in-process and no mandatory external API dependency is established in the inspected wiring. The initial readiness contract must not claim database, policy-backend, or external-service health that the application does not currently check.
8. **Keep health endpoints unauthenticated but minimal.** They must not return configuration values, credentials, environment secrets, internal error details, policy contents, or dependency connection strings. Detailed diagnostics belong in controlled logs or a separately secured diagnostic interface.
9. **Use stable machine-readable responses.** Liveness and readiness responses should expose a small status value and may include the build version where appropriate. HTTP status is authoritative: 200 means the relevant condition is satisfied; a non-2xx response means it is not.
10. **Do not make health probes mutate application state.** Probe requests must be bounded, side-effect free, and safe to call repeatedly.

## Probe Semantics

| Endpoint | HTTP 200 means | Failure meaning |
|---|---|---|
| `GET /healthz` | The process can answer its liveness handler | The process is not responding as expected; an orchestrator may consider restart |
| `GET /readyz` | The instance is initialized and may receive new traffic | The instance must not receive new traffic; do not infer that a restart will fix the condition |

During graceful shutdown, `/readyz` must return a non-2xx status while `/healthz` may continue returning HTTP 200 until the process exits or becomes unresponsive. The exact non-2xx readiness status should remain consistent and documented; HTTP 503 Service Unavailable is the selected response for a live but not-ready instance.

## Alternatives Considered

1. **Keep one static `/healthz` endpoint for both concerns:** Rejected because a single always-successful response cannot tell an orchestrator whether the instance should receive traffic.
2. **Make liveness fail whenever a dependency is unavailable:** Rejected because dependency outages can trigger synchronized restarts without repairing the dependency and can amplify an outage.
3. **Make readiness always return success after process startup:** Rejected because it cannot represent intentional draining and would continue advertising an instance that is shutting down.
4. **Probe every configured integration on every health request:** Rejected because optional or unrelated integrations would unnecessarily remove the API from service, and unbounded checks could make the probe itself a source of load.
5. **Expose detailed internal diagnostics publicly:** Rejected because health routes are intentionally unauthenticated and should not disclose sensitive operational information.
6. **Add a third-party health framework:** Rejected for the current small contract; the Go standard library and a concurrency-safe readiness state are sufficient.

## Consequences

### Positive

- Orchestrators and operators can distinguish process liveness from traffic eligibility.
- Graceful termination can stop new traffic before in-flight requests are drained.
- Temporary dependency failures need not trigger automatic process restarts.
- Health endpoints remain small, predictable, and free of secret-bearing diagnostics.
- Future mandatory dependencies have an explicit place in readiness evaluation, with bounded checks.

### Trade-offs and limitations

- The router and handler construction must receive or share an explicit readiness-state dependency.
- A readiness response proves only the checks that are actually implemented; it is not proof that every request will succeed.
- The initial API has no established external dependency to probe, so readiness initially reflects successful initialization and the serving/draining lifecycle only.
- The security worker has no HTTP health endpoint under this decision. Its process health and scan-cycle success semantics require a separate worker-specific design rather than being inferred from API probe behavior.
- Existing clients or deployment manifests that interpret `/healthz` as full service readiness must be reviewed before rollout.

## Implementation and Verification Status

**Not implemented by this ADR.** The current router registers only `GET /healthz`; that handler always returns HTTP 200 and does not expose a readiness state. No `GET /readyz` route or shutdown-aware readiness transition is currently established by the reviewed source.

Implementation must include, at minimum:

1. Add a concurrency-safe readiness state with explicit transitions from initializing to ready and from ready to not-ready.
2. Wire the state into the API handler/router without introducing package-global mutable state.
3. Add `GET /readyz` returning HTTP 200 only while ready and HTTP 503 while initializing or draining.
4. Preserve `GET /healthz` as a liveness-only endpoint that does not fail merely because readiness is false.
5. Mark the API not ready before calling `http.Server.Shutdown` in the signal-driven shutdown path.
6. Add handler tests for ready, not-ready, and liveness-independent behavior.
7. Add a concurrency/race test that exercises readiness reads while the state changes.
8. Add an integration test proving the actual router exposes both public probe routes and that the policy-evaluation route remains protected by its existing authentication and role middleware.
9. Update API documentation/OpenAPI and deployment probe examples only when those artifacts exist and match the implemented paths.
10. Run the repository's configured CI checks, including `go test -race ./...`, and inspect the resulting workflow run for the exact commit.

A passing CI run will prove only that the configured tests and checks executed successfully for that revision. It will not prove that a deployed orchestrator uses the probes correctly, that all future dependencies are healthy, or that production traffic is safe to route.

## Scope Boundaries

This decision defines API liveness and readiness semantics. It does not define worker health endpoints, scan freshness or scan-result policy, external dependency monitoring, metrics, tracing, alerting, restart policy, Kubernetes probe timings, deployment manifests, or a production service-level objective.

It does not claim that the API is currently deployed or that a Kubernetes readiness/liveness configuration exists.

## Revisit Conditions

Revisit this decision when the API gains a mandatory external dependency, when deployment orchestration establishes concrete probe timing requirements, or when the worker receives an independently operated health interface. Any extension must preserve the distinction between restart-worthy process failure and temporary inability to receive traffic, and must keep probe checks bounded and non-sensitive.
