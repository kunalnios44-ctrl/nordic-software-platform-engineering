# ADR-0005: Architecture Style

- **Status:** Accepted
- **Date:** 2026-12-13
- **Decision owners:** Project maintainers
- **Related:** ADR-0001 — Project Scope and Engineering Principles
- **Supersedes filename:** `0002-system-architecture-and-module-boundaries.md` (content preserved; numbering aligned to the ADR roadmap)

## Context

The repository currently contains one Go module and an initial set of packages under `internal/` and `pkg/`. The inspected implementation includes HTTP handlers and middleware, authentication and role authorization, policy evaluation, configuration loading, audit logging, security helpers, structured logging, and version metadata.

The repository now includes two executable Go commands: `cmd/platform-api` and `cmd/security-worker`. The API command wires configuration, logging, audit recording, policy evaluation, bearer authentication, HTTP routes, server timeouts, and graceful shutdown. The security worker periodically invokes OPA policy validation and Trivy image scanning; those external tools and a configured image are runtime prerequisites. These entry points are implemented in source, but their existence does not establish production deployment, high availability, or operational validation in a live environment. No Python service is present.

The project needs boundaries that let software and platform capabilities grow without creating artificial services, circular dependencies, or directories that imply unfinished work is complete.

## Decision

Adopt a **modular monolith as the initial application architecture**, organized around explicit Go package boundaries. Introduce separate processes or deployable services only when a concrete operational or domain requirement justifies the additional complexity.

The architecture will follow these boundaries:

### 1. Application entry points

- Executable programs belong under `cmd/<program-name>/`; the current commands are `cmd/platform-api` and `cmd/security-worker`.
- Each command owns process startup, configuration loading, dependency construction, lifecycle management, and shutdown handling.
- The API command currently configures bounded HTTP timeouts and signal-driven graceful shutdown. The worker uses a signal-aware context and a configured scan interval.
- Business and policy behavior remain outside command packages.
- New command directories require a working entry point and appropriate tests or verification.

### 2. Internal application packages

- `internal/` contains application-specific implementation that must not be imported by external Go modules.
- Packages should have one clear responsibility and expose the smallest practical API.
- HTTP transport concerns remain in the API layer; authentication, policy evaluation, audit recording, configuration, and security behavior remain in their respective packages.
- Dependencies should point toward the behavior being used, not toward transport or process entry points.
- Package-level cycles are not permitted.

### 3. Shared Go packages

- `pkg/` is reserved for small, intentionally reusable Go utilities whose public API is suitable for reuse outside this repository.
- Application-specific behavior must not be moved into `pkg/` merely to make it appear generally reusable.
- If a component has no demonstrated external reuse case, keep it under `internal/`.

### 4. Transport and application flow

- HTTP handlers translate requests into application-level inputs and translate results into protocol responses.
- Middleware handles cross-cutting HTTP concerns such as request correlation and authentication.
- Policy decisions must be made by the policy component, not duplicated in handlers.
- Audit events should be emitted at the application decision boundary with the relevant request correlation data.
- Transport code must not become the owner of domain rules.

### 5. Configuration and process lifecycle

- Configuration is loaded at process startup and validated before the service accepts traffic.
- Secrets are supplied at runtime through the deployment environment or an approved secret-management integration; secret values must not be committed.
- Runtime components receive explicit dependencies rather than reading process-global state throughout the application.
- Network servers must have bounded timeouts and a defined graceful-shutdown path before being considered operationally complete.

### 6. Python boundary

- Python is not introduced as a second implementation of existing Go packages.
- A Python component may be added only for a separately justified workload, automation task, or integration with a documented input/output contract.
- Cross-language communication must use an explicit, versioned interface such as an HTTP API or a documented message contract.
- Until such a use case exists, the repository remains a single Go module; no Python service or dependency is implied by this ADR.

### 7. Platform and deployment boundary

- CI workflows verify code and configuration; they do not substitute for runtime deployment.
- Infrastructure, container, and Kubernetes definitions are introduced alongside a real application workload and documented operational requirements.
- Deployment configuration must consume the application's documented configuration contract and must not embed credentials.
- Platform automation must remain separate from application business logic.

## Dependency rules

The following rules govern future changes:

1. Command packages may depend on internal application packages; application packages must not depend on command packages.
2. HTTP handlers may call application components through their package APIs; application components must not depend on HTTP request or response types.
3. Policy evaluation must not depend on HTTP transport.
4. Audit recording may be called by application components through its defined API; audit code must not call back into policy or transport packages.
5. Shared packages must not import application-specific `internal/` packages.
6. Cross-cutting concerns must be introduced through explicit interfaces or constructor dependencies where that reduces coupling; interfaces must not be added without a real substitution or testing need.

## Consequences

### Positive

- The initial system remains simple to build, test, and operate.
- Package ownership and dependency direction are explicit.
- New services and languages require a concrete reason and a documented contract.
- The repository can demonstrate incremental engineering evidence without presenting planned components as implemented.

### Trade-offs

- A modular monolith does not provide independent deployment or scaling for each module.
- Package boundaries require discipline as the codebase grows.
- Extracting a module into a separate service later will require an explicit interface and operational design.

## Implementation status

- **Implemented:** single Go module; `internal/` application packages; `pkg/` shared utilities; `cmd/platform-api`; `cmd/security-worker`; HTTP router and middleware; Go unit tests; CI verification and container/Terraform validation in `.github/workflows/pipeline.yml`.
- **Not established:** independently deployable microservices, a Python service, production deployment, live operational monitoring, or high-availability behavior.
- **Runtime boundary:** the security worker requires OPA, Trivy, a policy directory containing `.rego` files, and `CONTAINER_IMAGE`; the source entry point alone does not prove those external prerequisites are available in a deployed environment.

## Verification criteria

This decision is considered implemented only as corresponding code and checks are added. Relevant verification includes:

- Go package compilation and tests.
- Static analysis and formatting checks.
- Tests for application behavior independent of HTTP transport.
- Architecture or dependency checks if package boundaries become difficult to enforce through normal code review.
- A runnable command with startup, configuration validation, server timeouts, and graceful shutdown before claiming an operational HTTP service.
- Separate verification for any future Python, container, infrastructure, or Kubernetes component.

A passing CI run proves only the checks that actually ran. It does not prove that unimplemented deployment targets or runtime capabilities exist.

## Revisit conditions

Revisit this decision when a workload needs independent deployment or scaling, a Python component has a concrete ownership boundary, package dependencies become difficult to test, or operational evidence shows that the modular monolith is no longer the simplest reliable design.
