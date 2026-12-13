# ADR-0001: Project Scope and Engineering Principles

- **Status:** Accepted
- **Date:** 2026-12-13
- **Decision owners:** Project maintainers

## Context

This repository is a practical engineering portfolio for demonstrating software engineering and platform engineering capabilities through reviewable implementation, automated verification, and reproducible evidence.

The project targets engineering opportunities in Denmark, Finland, the Netherlands, and Sweden. The repository must remain useful as an engineering work sample: claims must be supported by source code, tests, configuration, documentation, or recorded CI results.

A directory, workflow, badge, or design document alone is not evidence that a capability has been implemented.

## Decision

The repository will be developed as one coherent software and platform engineering portfolio. Work will be delivered incrementally, with explicit scope, implementation, tests, and verification for each milestone.

### In scope

- Software engineering: Go and Python services, APIs, modular design, error handling, and maintainable interfaces.
- Distributed systems: messaging, asynchronous processing, idempotency, consistency, and failure handling where justified by a concrete use case.
- Platform engineering: CI/CD, infrastructure as code, containers, Kubernetes, deployment automation, and developer workflows.
- Security and supply chain: dependency review, static analysis, secret detection, container scanning, and least-privilege configuration.
- Reliability and operations: observability, health checks, resilience, backup and recovery considerations, and operational documentation.
- Quality engineering: unit tests, integration tests, reproducible builds, and automated verification.
- Architecture records: Architecture Decision Records (ADRs) that document real decisions, context, consequences, and status.

### Out of scope

- Empty placeholder directories presented as completed capabilities.
- Workflows that report success without executing meaningful checks.
- Tests that merely assert constants or mock away the behavior they claim to verify.
- Security badges or compliance claims without corresponding tooling, configuration, and results.
- Unsupported claims about production readiness, deployment, performance, or security.

## Engineering principles

1. **Evidence over appearance:** every capability claim must point to implementation or verifiable evidence.
2. **Incremental delivery:** implement a small, reviewable milestone before expanding scope.
3. **Correctness first:** tests and explicit failure handling are required for meaningful behavior.
4. **Secure by default:** use least privilege, minimize secrets exposure, and review dependencies.
5. **Reproducibility:** document toolchains and make builds and checks repeatable.
6. **Maintainability:** prefer clear interfaces, simple designs, and justified dependencies.
7. **Operational clarity:** document configuration, expected behavior, failure modes, and recovery where applicable.
8. **Honest verification:** failed, skipped, or unavailable checks must be reported accurately; failures are fixed rather than hidden.
9. **Traceable decisions:** record significant architectural choices and revisit them when evidence changes.

## Delivery and verification

Each implementation milestone should include, as applicable:

- Source code and configuration for the stated behavior.
- Unit tests and integration tests appropriate to the change.
- Formatting, linting, static analysis, and build checks for the languages used.
- Dependency and security checks whose scope is documented.
- Container checks when container artifacts are introduced.
- Documentation updated to match the actual implementation.
- A GitHub Actions run associated with the relevant commit.

A check is considered verified only when its run completed and its result is available. A green workflow does not by itself establish production readiness or prove checks that were not executed.

## Consequences

### Positive

- The repository has a clear and bounded purpose.
- Reviewers can distinguish implemented capabilities from planned work.
- Engineering decisions and verification evidence remain traceable.
- The portfolio can grow without presenting scaffolding as completed engineering.

### Trade-offs

- Evidence-driven delivery may be slower than creating a large directory structure or many badges at once.
- Some capabilities will remain explicitly planned until a real implementation and verification exist.
- Tooling and checks may need to evolve as the codebase grows.

## Follow-up

The next milestones should define the repository architecture and verification strategy, then introduce implementation in small, testable increments. Future ADRs must describe decisions actually made; they must not be backfilled as though unimplemented work already exists.
