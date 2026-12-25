# ADR-0010: Bound HTTP Server Lifecycle

- **Status:** Accepted
- **Date:** 2026-12-14
- **Related:** ADR-0004, ADR-0005, ADR-0009, ADR-0011

## Context

An HTTP server needs finite connection deadlines and a bounded shutdown path. Immediate closure can interrupt active requests; an unlimited drain can prevent process termination.

## Decision

Configure finite read-header, read, write, and idle timeouts. On SIGINT or SIGTERM, stop advertising readiness, call graceful shutdown with the configured deadline, then force-close if graceful shutdown fails.

The API currently uses a 60-second idle timeout. Server shutdown does not guarantee that every handler or background operation observes cancellation.

## Consequences

Slow connections and shutdown are bounded. The configured deadline limits the server drain, but does not replace timeouts in downstream work. Dedicated lifecycle behavior tests remain a verification gap.

## Proof

- Server configuration and signal handling: `cmd/platform-api/main.go`
- Readiness state: `internal/api/readiness.go`
