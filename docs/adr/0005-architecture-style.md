# ADR-0005: Architecture Style

- **Status:** Accepted
- **Date:** 2026-12-13
- **Related:** ADR-0001, ADR-0002

## Context

The application has two executable processes but shares one Go module and application codebase. Splitting every capability into a service would add operational complexity without a demonstrated need.

## Decision

Use a modular monolith with explicit package boundaries.

- Put process entry points in `cmd/`.
- Keep application-specific code in `internal/`.
- Keep `pkg/` limited to intentionally reusable utilities.
- Keep HTTP, authentication, policy, configuration, and audit responsibilities separate.
- Add another process or service only for a concrete operational or domain reason.

## Consequences

The current system is simpler to build and operate than a distributed set of services. The API and worker can run independently, but no broker or API-to-worker network integration is implied.

## Proof

- Processes: `cmd/platform-api`, `cmd/security-worker`
- Package boundaries: `internal/`, `pkg/`
- Current architecture: `docs/ARCHITECTURE.md`
