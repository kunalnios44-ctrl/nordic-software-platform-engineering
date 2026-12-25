# ADR-0001: Project Scope and Engineering Principles

- **Status:** Accepted
- **Date:** 2026-12-13

## Context

This repository is an engineering portfolio. Its value depends on working code and verifiable evidence, not directory names, badges, or claims of production use.

## Decision

Keep the project focused on a small Go application and its supporting platform controls. Add a capability only when there is a concrete requirement, implementation, and suitable test or verification.

- Prefer simple, reviewable changes.
- Keep security and failure behavior explicit.
- Document planned work as planned, not implemented.
- Record important decisions when they affect architecture or operations.

## Consequences

The repository may show fewer capabilities than a broad reference architecture, but each claim is easier to inspect. Some ideas remain out of scope until real code and evidence justify them.

## Proof

- Go services: `cmd/platform-api`, `cmd/security-worker`
- Tests and packages: `internal/`, `pkg/`
- Automated checks: `.github/workflows/pipeline.yml`
- Decision records: `docs/adr/`
