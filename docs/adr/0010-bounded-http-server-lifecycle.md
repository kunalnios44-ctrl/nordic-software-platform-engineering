# ADR-0010: Bound HTTP Server Lifetime and Drain Requests Gracefully

- **Status:** Accepted
- **Date:** 2026-12-14
- **Decision owners:** Project maintainers
- **Related:** ADR-0004 — Continuous Integration and Delivery Design; ADR-0005 — Architecture Style; ADR-0009 — Reject Malformed Duration Configuration at Startup

## Context

The platform API is a long-running HTTP process. Its lifecycle has two distinct failure boundaries:

1. An individual connection or request can remain active longer than the service should permit.
2. A process termination signal can arrive while requests are being handled. Closing the listener and process immediately can interrupt in-flight work; waiting indefinitely can prevent deployment or host shutdown from completing.

The current `cmd/platform-api/main.go` already constructs an `http.Server` with explicit `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, and `IdleTimeout` values. The read and write limits are loaded from shared configuration. The idle timeout is currently fixed at 60 seconds.

The same entrypoint uses `signal.NotifyContext` for `os.Interrupt` and `SIGTERM`. On cancellation it creates a shutdown context using the configured `ShutdownTimeout`, calls `http.Server.Shutdown`, and attempts `Close` if graceful shutdown returns an error.

This is an existing implementation decision, not evidence of a deployed service or a measured production traffic profile. The repository currently has no dedicated lifecycle test proving signal handling, request draining, or forced-close behavior. Those gaps must remain visible rather than being described as verified.

## Decision

Use explicit, finite HTTP server timeouts and a bounded graceful-shutdown sequence for long-running API entrypoints.

1. **Bound request-header reads.** Set `ReadHeaderTimeout` so a client cannot hold a connection indefinitely while slowly sending headers. The current API uses the configured read timeout for this boundary.
2. **Bound request reads.** Set `ReadTimeout` from the validated service configuration. This is a server-level bound, not a substitute for endpoint-specific body-size limits.
3. **Bound response writes.** Set `WriteTimeout` from validated configuration so a response cannot keep a handler connection open indefinitely.
4. **Bound idle keep-alive connections.** Configure a finite `IdleTimeout`. The current platform API uses 60 seconds; changing that value requires evidence from client behavior and deployment constraints.
5. **Handle normal termination signals through context cancellation.** Subscribe to `os.Interrupt` and `SIGTERM` with `signal.NotifyContext`; do not treat a termination signal as an unexpected application error.
6. **Drain before force-closing.** On signal cancellation, call `http.Server.Shutdown` with a context bounded by `ShutdownTimeout`. This gives active handlers a finite opportunity to complete while the server stops accepting new connections.
7. **Retain a hard-stop path.** If graceful shutdown fails or its deadline expires, call `http.Server.Close` and report both shutdown and close errors. The process must not wait without a deadline.
8. **Keep timeout ownership in shared configuration where it is operator-tunable.** Read, write, and shutdown durations remain validated by `internal/config`. The fixed idle timeout remains an explicit entrypoint policy until a demonstrated need justifies a separate setting.
9. **Do not claim application-level cancellation guarantees.** A server shutdown deadline does not prove that every handler, background goroutine, external dependency, or downstream operation honors cancellation. Those components need their own context and timeout contracts.

## Alternatives Considered

1. **Use the zero-value HTTP server timeouts:** Rejected because several connection phases would have no explicit application-level deadline.
2. **Close the server immediately on SIGTERM:** Rejected as the normal path because it can interrupt requests that could otherwise finish within the deployment grace period.
3. **Wait indefinitely for active requests:** Rejected because a stuck handler could prevent process termination indefinitely.
4. **Use an unbounded or hard-coded shutdown wait:** Rejected because operators need a finite, validated upper bound aligned with the service's termination budget.
5. **Treat every server return as a successful shutdown:** Rejected because unexpected listener failures must remain distinguishable from the expected `http.ErrServerClosed` result.
6. **Add a separate configuration variable for every HTTP timeout immediately:** Deferred. The current code already has explicit read, write, and shutdown settings; a separate idle-timeout setting should be introduced only when operational requirements justify the additional configuration surface.
7. **Add a third-party HTTP server framework:** Rejected because the Go standard library provides the required timeout, signal, graceful-shutdown, and forced-close primitives.

## Consequences

### Positive

- Slow header reads, request reads, response writes, and idle connections have explicit finite limits.
- SIGTERM and interrupt use a predictable shutdown path rather than relying on abrupt process termination.
- Graceful draining has a configured deadline, preventing indefinite shutdown waits.
- A forced-close path remains available when the graceful deadline cannot be met.
- Timeout configuration remains centralized and subject to startup validation.

### Trade-offs and limitations

- Requests that exceed configured server deadlines may be terminated; values must be selected with actual handler and client behavior in mind.
- The current use of the same configured read duration for `ReadHeaderTimeout` and `ReadTimeout` couples two distinct phases. Separate tuning is intentionally deferred.
- The 60-second idle timeout is a code-level policy, not a value established by load testing.
- A graceful shutdown deadline does not guarantee that application work or external side effects are safely cancelled.
- The current entrypoint does not yet have dedicated automated tests for signal delivery, request draining, timeout expiry, or forced close.

## Implementation and Verification Status

**Implemented in the current platform API entrypoint, with lifecycle-test coverage still outstanding.**

The current implementation is visible in `cmd/platform-api/main.go`:

- `http.Server` sets `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, and `IdleTimeout`.
- `signal.NotifyContext` subscribes to interrupt and SIGTERM.
- `server.Shutdown` receives a context created with the configured `ShutdownTimeout`.
- A failed graceful shutdown is followed by `server.Close`, with errors logged.

This ADR does not claim that these paths have been exercised in a running deployment or that the current code has dedicated lifecycle tests.

Verification work should add focused tests or a small testable lifecycle seam for:

1. Confirming the server is configured with finite header, read, write, and idle timeouts.
2. Confirming a termination signal initiates graceful shutdown rather than immediately closing active requests.
3. Confirming an in-flight request can finish when it completes within the shutdown deadline.
4. Confirming shutdown deadline expiry triggers the forced-close path.
5. Confirming an unexpected `ListenAndServe` error is reported as a server failure and is not confused with `http.ErrServerClosed`.
6. Confirming shutdown and forced-close errors remain observable without logging secrets or request bodies.

The repository's existing CI workflow should be run after any implementation or test change. A passing CI run proves only the checks actually executed for that revision; it does not prove production drain behavior, deployment-platform grace-period alignment, or cancellation of downstream work.

## Scope Boundaries

This decision covers HTTP server connection timeouts and process-level shutdown for the platform API entrypoint. It does not define request-body limits, per-route deadlines, database or outbound-client timeouts, background-worker lifecycle, readiness or liveness probe semantics, orchestration termination grace periods, or exactly-once completion of side effects.

It does not claim that the API is deployed, load-tested, or production-ready. Those claims require independent implementation and operational evidence.

## Revisit Conditions

Revisit this decision when measured request-duration distributions, client keep-alive behavior, deployment termination budgets, or handler cancellation requirements change. Separate header and body-read settings if they need independent operational tuning. Any revision must preserve finite connection deadlines, a bounded graceful-drain period, an explicit forced-close path, and truthful verification of the behavior.
