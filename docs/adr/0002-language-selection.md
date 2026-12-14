# ADR-0002: Language Selection

- **Status:** Accepted
- **Date:** 2026-12-13
- **Decision owners:** Project maintainers
- **Related:** ADR-0001 — Project Scope and Engineering Principles; ADR-0005 — Architecture Style

## Context

The repository is an early-stage software and platform engineering portfolio. Its current implementation is a single Go module declared in `go.mod` with the module path `github.com/kunalnios44-ctrl/nordic-software-platform-engineering` and language version `go 1.23`.

The existing source tree contains Go packages for HTTP handlers and middleware, authentication and authorization, configuration, policy evaluation, audit logging, security helpers, shared errors, structured logging, and version metadata. The module declares `go 1.23` in `go.mod`. Executable Go commands currently exist at `cmd/platform-api` and `cmd/security-worker`. No Python project manifest (`pyproject.toml`) or Python source implementation is currently present.

The project roadmap includes both software engineering and platform engineering. Language choices must support maintainable services, clear interfaces, testability, and operationally simple builds without introducing a second runtime before there is a concrete need.

## Decision

### Go — primary application language

Go is the primary language for the platform's core application services and backend components.

Reasons:
- The repository already has a working Go module and implemented Go packages.
- Go's compiled binaries and standard tooling support straightforward builds, testing, and deployment.
- The standard library currently provides the capabilities needed by the implemented foundation without requiring additional runtime dependencies.
- A single primary language keeps the initial service architecture and CI pipeline simpler.

New Go components should follow the module's declared language version, use explicit package boundaries, include behavior-focused tests, and avoid dependencies unless a clear requirement justifies them.

### Python — selective supporting language

Python is permitted for separately justified supporting workloads, such as platform automation, operational tooling, security or infrastructure integrations, and data-processing tasks where its ecosystem provides a material advantage.

Python is not selected as a parallel implementation language for existing Go application packages. A Python component must have:
- A specific responsibility that is better served by Python than by extending the Go implementation.
- A documented input/output contract and ownership boundary.
- A separately managed dependency and test configuration.
- Appropriate CI checks and security/dependency review.
- An explicit integration mechanism when communicating with Go components, such as a versioned HTTP API or documented message contract.

Python adoption is deferred until such a concrete workload is approved and implemented. This ADR does not claim that Python code or tooling currently exists in the repository.

## Alternatives Considered

1. **Go only:** Simplest initial toolchain and consistent with the current implementation, but does not rule out Python for future automation where it is demonstrably useful.
2. **Go and Python for all application services:** Rejected because it introduces multiple runtimes, dependency ecosystems, and operational paths without a current requirement.
3. **Python as the primary backend language:** Rejected because the repository already has a Go module and meaningful Go implementation; replacing it would add migration cost without a demonstrated benefit.
4. **Choose languages independently for every component:** Rejected because unrestricted choice would weaken consistency and increase maintenance overhead.

## Consequences

### Positive
- The current Go implementation remains the foundation rather than being duplicated or rewritten.
- The project has a clear default for new backend services.
- Python remains available for use cases where it offers a concrete engineering advantage.
- Cross-language boundaries must be explicit and testable.

### Trade-offs
- Go is not necessarily the most convenient choice for every automation or data-oriented task.
- A future Python component will add a separate toolchain, dependency-management process, and CI responsibility.
- The decision must be revisited if actual workload requirements show that the current language split is inefficient.

## Implementation Status and Verification

- **Implemented:** Go 1.23 module, current Go source packages, and the `platform-api` and `security-worker` command entry points.
- **Not implemented:** Python project configuration, Python source code, and Python CI checks.
- **Verification:** `.github/workflows/pipeline.yml` configures Go from `go.mod` and runs formatting, module verification, `go vet`, race-enabled tests, and `go build ./...`. Python checks become applicable only when a Python component is introduced.

The existence of this ADR is not evidence that Python has been adopted. Any future Python adoption must update the repository structure, developer setup, and CI configuration alongside the actual implementation.

## Revisit Conditions

Revisit this decision if a concrete Python workload is approved, if cross-language integration becomes a recurring source of complexity, or if the Go toolchain no longer meets the platform's documented requirements.
