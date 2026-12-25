# ADR-0002: Language Selection

- **Status:** Accepted
- **Date:** 2026-12-13
- **Related:** ADR-0001, ADR-0005

## Context

The repository has one Go module using Go 1.23. Both executable services and the current application packages are written in Go. No Python implementation or project manifest exists.

## Decision

Use Go as the primary language for application services. Consider another language only for a specific workload where it provides a clear advantage and has its own tests, dependencies, and integration contract.

## Consequences

One language keeps the current build and runtime model simple. A future second language will add another toolchain and maintenance responsibility, so it needs a concrete justification.

## Proof

- Module version: `go.mod`
- API: `cmd/platform-api`
- Worker: `cmd/security-worker`
- CI uses the Go version declared in `go.mod`.
