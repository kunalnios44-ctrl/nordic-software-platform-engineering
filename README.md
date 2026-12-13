# Nordic Software & Platform Engineering

A practical engineering portfolio for designing, implementing, testing, and operating secure software and platform capabilities.

The repository is being developed incrementally. Every capability is documented as implemented only when source code, tests, configuration, or reproducible verification supports that claim.

## Project goals

- Build maintainable Go services and APIs with explicit interfaces and error handling.
- Demonstrate authentication, authorization, policy evaluation, and audit events.
- Establish reproducible CI, code-quality, dependency, and security checks.
- Introduce container, Kubernetes, infrastructure-as-code, observability, and reliability practices when backed by working examples.
- Record significant technical decisions as Architecture Decision Records (ADRs).

## Current implementation

The current codebase contains foundational Go packages for:

- HTTP API handler logic for health responses and policy evaluation.
- Request ID and bearer-token/role middleware.
- Token authentication and role authorization.
- Policy rule validation and a default-deny policy evaluator.
- Structured audit logging.
- Configuration loading and validation.
- Identifier validation, secret comparison, and secret redaction.
- Structured JSON logging and build-version metadata.

**Current limitations:** the repository is an early implementation milestone. It does not yet contain a runnable service entry point, a complete route registration layer, a production deployment, or the broader platform/security workflows described in the roadmap. These will be added only with implementation and verification.

## Repository layout

```text
cmd/                 Planned executable entry points
internal/            Application and domain implementation
pkg/                 Reusable supporting packages
docs/adr/            Accepted and proposed architecture decisions
.github/workflows/   Automated repository verification
```

The layout will expand as concrete components are implemented; empty directories are not treated as delivered capabilities.

## Technology

- Go (module toolchain declared in `go.mod`)
- Go standard library for the current implementation
- GitHub Actions for continuous integration

Additional languages, tools, and infrastructure will be introduced only when a specific use case justifies them.

## Local verification

Run from the repository root:

```bash
go mod verify
go build ./...
go test ./...
```

The current GitHub Actions workflow runs module verification, build, and tests on pushes and pull requests targeting `main`.

A successful workflow confirms only the checks that it actually executes. It is not, by itself, evidence of production readiness or of security controls that have not yet been implemented.

## Architecture decisions

Architecture decisions are recorded in [`docs/adr/`](docs/adr/). The initial accepted decision defines the project scope and evidence-based engineering principles.

New ADRs will document decisions as they are made; planned work will not be represented as an already accepted or implemented decision.

## Development approach

1. Define a small, reviewable milestone.
2. Implement the behavior and relevant tests.
3. Run formatting, build, tests, and applicable security checks.
4. Update documentation to match the actual behavior.
5. Commit the milestone and verify its GitHub Actions result.

See [`CONTRIBUTING.md`](CONTRIBUTING.md) when available; contribution guidance is part of the planned repository foundation.

## Scope and integrity

This repository is an engineering work sample, not a claim of production deployment, certification, or compliance. All claims should be traceable to code, configuration, tests, documentation, or recorded CI evidence.
