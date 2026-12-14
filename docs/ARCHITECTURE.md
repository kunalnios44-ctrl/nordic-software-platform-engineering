# System Architecture

- **Document status:** Current-state architecture with explicitly identified proposed and future capabilities
- **Last reviewed:** 2026-12-14
- **Related decisions:** [ADR-0001](adr/0001-project-scope-and-engineering-principles.md), [ADR-0005](adr/0005-architecture-style.md), [ADR-0003](adr/0003-security-model.md), [ADR-0010](adr/0010-bounded-http-server-lifecycle.md), [ADR-0011](adr/0011-separate-api-liveness-from-readiness.md), [ADR-0012](adr/0012-standardize-container-image-build-and-runtime-security.md)

## 1. Purpose and scope

This document describes the architecture that exists in the repository today, the boundaries established by accepted decisions, and the changes that remain proposed or planned. It is an engineering reference, not a claim that the system is deployed or production-ready.

The repository is a Go-based software and platform engineering portfolio. Its initial application architecture is a **modular monolith**: one Go module, explicit internal package boundaries, and independently executable processes where a separate lifecycle is justified.

Architecture claims in this document are limited to source code, configuration, tests, and documentation currently present in the repository. A Kubernetes manifest or deployment directory is not evidence of a live cluster deployment.

## 2. Architecture at a glance

```mermaid
flowchart TB
    Client[API Client]
    subgraph Runtime["Application processes"]
      API["platform-api<br/>cmd/platform-api"]
      Worker["security-worker<br/>cmd/security-worker"]
    end
    subgraph APIComponents["Platform API components"]
      Router["HTTP router and request ID middleware"]
      Auth["Bearer authentication and role authorization"]
      Handler["Policy HTTP handler"]
      Evaluator["Policy evaluator"]
      Audit["Audit logger"]
      Config["Validated configuration"]
    end
    subgraph WorkerComponents["Security worker responsibilities"]
      OPA["OPA policy validation"]
      Trivy["Trivy image scanning"]
    end
    Client --> Router
    Router --> Auth
    Auth --> Handler
    Handler --> Evaluator
    Evaluator --> Audit
    Config --> API
    Config --> Worker
    Worker --> OPA
    Worker --> Trivy
```

The diagram shows logical responsibilities and current wiring. It does not represent a network connection between the API and worker: they are separate processes, and no message broker or remote worker API is currently established.

## 3. Runtime entry points

### 3.1 Platform API

**Source:** `cmd/platform-api/main.go`

The API process currently:

1. Loads and validates configuration through `internal/config`.
2. Creates structured logging and an audit logger.
3. Constructs the policy evaluator with an empty rule set.
4. Creates a token authenticator with a configured service principal and `platform-admin` role.
5. Builds the HTTP router and starts an HTTP server.
6. Applies finite read, write, header-read, and idle timeouts.
7. Handles interrupt and SIGTERM through a signal-aware context.
8. Attempts bounded graceful shutdown, followed by a forced close if graceful shutdown fails.

The evaluator is currently initialized with no policy rules. Its default behavior is therefore deny. Do not interpret the existence of the evaluation endpoint as evidence that a production policy catalogue or policy loader exists.

### 3.2 Security worker

**Source:** `cmd/security-worker/main.go`

The worker is a separate periodic process. It:

- Loads the shared validated process configuration.
- Reads the policy directory from `OPA_POLICY_DIR`, defaulting to `security/policies`.
- Requires `CONTAINER_IMAGE`; it exits rather than starting without an explicit scan target.
- Runs OPA strict policy validation and Trivy image scanning.
- Repeats the scan cycle at the configured interval.
- Stops its loop on interrupt or SIGTERM.

OPA and Trivy must be installed in the worker's execution environment. The worker is not shown as a separately built container image by the root Dockerfile, which builds only the platform API.

## 4. Package and dependency boundaries

| Area | Responsibility | Current location |
|---|---|---|
| Process composition | Startup, dependency wiring, process lifecycle | `cmd/platform-api`, `cmd/security-worker` |
| HTTP transport | Routes, handlers, request middleware | `internal/api` |
| Authentication | Bearer token authentication and principal representation | `internal/auth` |
| Authorization | Role checks | `internal/auth` |
| Policy evaluation | Rule matching and default-deny decisions | `internal/policy` |
| Audit | Decision audit events | `internal/audit` |
| Configuration | Environment parsing and validation | `internal/config` |
| Security helpers | Identifier validation and related safeguards | `internal/security` |
| Shared utilities | Errors, logging, version metadata | `pkg/errors`, `pkg/logging`, `pkg/version` |
| API contract | OpenAPI description | `api/openapi` |

Dependency direction is inward:

- Commands may compose internal packages; internal packages must not import command packages.
- HTTP handlers translate transport requests and responses. They must not become the owner of policy rules.
- The policy evaluator receives an explicit policy request and remains independent of HTTP request/response types.
- Shared `pkg` code must not import application-specific `internal` packages.
- Package cycles are not permitted.
- Interfaces are introduced only where a real substitution, boundary, or testing need exists.

These boundaries follow [ADR-0005](adr/0005-architecture-style.md).

## 5. Request path and trust boundaries

The currently registered API routes are:

| Method and path | Current behavior |
|---|---|
| `GET /healthz` | Unauthenticated process health response with status and build version |
| `POST /v1/policies/evaluate` | Bearer-authenticated and role-protected policy evaluation |

The policy request path is:

```mermaid
sequenceDiagram
    participant C as Client
    participant M as Request middleware
    participant A as Auth and role middleware
    participant H as API handler
    participant P as Policy evaluator
    participant L as Audit logger

    C->>M: POST /v1/policies/evaluate
    M->>M: Attach request correlation ID
    M->>A: Forward request
    A->>A: Validate bearer token and role
    A->>H: Authorized request
    H->>H: Decode and validate identifiers
    H->>P: Evaluate actor, action, resource, request ID
    P->>P: Match rules or apply default deny
    P->>L: Record decision
    P-->>H: Decision
    H-->>C: JSON response
```

### Current security properties

- Bearer-token comparison uses constant-time comparison.
- Authorization checks the authenticated principal's roles.
- Request correlation IDs are added by API middleware.
- Policy evaluation defaults to deny when no rule matches.
- Decisions are sent to the audit logger.
- Configuration is validated before the process starts.
- API server timeouts and bounded shutdown are configured.

### Known implementation gaps

These are deliberately visible because the architecture document must not turn proposed work into a completed security claim:

1. The policy HTTP handler currently accepts an `actor` value from the JSON body. [ADR-0006](adr/0006-bind-policy-actor-to-authenticated-principal.md) proposes deriving the actor from the authenticated principal; that change is not implemented in the inspected handler.
2. The handler currently uses a basic JSON decoder. [ADR-0007](adr/0007-bounded-strict-json-request-parsing.md) proposes a bounded, strict, single-document request contract; do not assume that contract is already enforced.
3. The API currently exposes `/healthz` only. [ADR-0011](adr/0011-separate-api-liveness-from-readiness.md) proposes a separate readiness endpoint and lifecycle-aware readiness state.
4. The current API process constructs the evaluator with no rules. A real policy loading and lifecycle design remains future implementation work.
5. The current authenticator represents a configured service principal behind a shared bearer token. It is not an end-user identity provider and does not provide token expiry, rotation, or per-user identity by itself.

## 6. Configuration and secrets

Configuration is loaded through `internal/config` at process startup. Current settings include:

| Variable | Purpose |
|---|---|
| `SERVICE_NAME` | Process/service name |
| `APP_ENV` | Environment: development, staging, or production |
| `HTTP_ADDR` | API listen address |
| `LOG_LEVEL` | Logging level |
| `HTTP_READ_TIMEOUT` | HTTP read and header-read timeout |
| `HTTP_WRITE_TIMEOUT` | HTTP response-write timeout |
| `SHUTDOWN_TIMEOUT` | Graceful-shutdown deadline |
| `PLATFORM_AUTH_TOKEN` | API bearer token |
| `SECURITY_SCAN_INTERVAL` | Security worker scan interval |
| `OPA_POLICY_DIR` | Worker policy directory |
| `CONTAINER_IMAGE` | Required image scan target for the worker |

Duration values are parsed and validated as positive durations. Production configuration requires a minimum token length. These checks do not replace secret management, token rotation, or deployment-specific access controls.

Secrets must be injected at runtime through an approved environment or secret-management mechanism. They must not be committed to source control, embedded in container layers, or placed in build arguments.

## 7. Container and Kubernetes deployment shape

### Container

The root `Dockerfile` currently builds `cmd/platform-api` in a Go 1.23 Alpine build stage and copies the static binary into a Distroless non-root runtime image. The image declares port 8080 and runs as `nonroot`.

The current Dockerfile does not pin base images by digest. [ADR-0012](adr/0012-standardize-container-image-build-and-runtime-security.md) records digest pinning, image provenance, SBOM generation, scanning policy, and artifact promotion as requirements or follow-up controls—not as completed evidence.

### Kubernetes

The repository contains:

- `kubernetes/base/deployment.yaml`
- `kubernetes/base/service.yaml`
- `kubernetes/base/kustomization.yaml`
- `kubernetes/overlays/development/`
- `kubernetes/overlays/production/`

The base Deployment describes one API replica, non-root execution, a RuntimeDefault seccomp profile, dropped Linux capabilities, a read-only root filesystem, resource requests/limits, and HTTP probes. The Service is a ClusterIP service targeting the API container.

**Probe alignment gap:** the current Deployment uses `/healthz` for startup, readiness, and liveness. This does not yet implement the distinct readiness semantics proposed in ADR-0011. Update the manifest only when the corresponding application endpoint and lifecycle behavior are implemented and tested.

The presence of manifests proves that deployment configuration exists in the repository; it does not prove that a cluster has applied them or that a live deployment has been validated.

## 8. CI and verification architecture

The current GitHub Actions workflow is `.github/workflows/pipeline.yml`. It runs on pushes and pull requests targeting `main`, and on manual dispatch.

The workflow currently defines verification responsibilities including:

- Go formatting checks.
- Go module verification.
- `go vet ./...`.
- Race-enabled Go tests.
- Go package builds.
- Infrastructure shell syntax validation.
- ADR numbering and required-section validation.
- Container build validation.

A workflow definition is not itself a passing result. Verification claims must reference an actual completed Actions run for the relevant commit. A green run proves only the checks that executed in that run; it does not prove a live deployment, production security, load capacity, or unexecuted controls.

## 9. Operational and observability boundaries

The repository contains operational and observability documentation/configuration under:

- `operations/`
- `reliability/`
- `observability/`
- `security/`

These areas are intended to document deployment, incident response, reliability practices, metrics, alerts, dashboards, security processes, and supply-chain controls. Their presence must not be represented as proof that telemetry is connected to a running environment, alerts are routed, backups are exercised, or recovery objectives have been measured.

Operational behavior must be documented against the actual process and deployment contract. External dependencies, timeouts, failure modes, and recovery steps must be explicit.

## 10. Data and persistence

The currently inspected API path evaluates policy in-process and writes audit events through the configured logger. This architecture document does not establish a production database, durable audit store, message broker, distributed cache, or external policy service.

Directories or future configuration for data-related work must not be treated as evidence of a working persistence layer. Any future persistence component must define ownership, schema and migration strategy, consistency requirements, backup/restore behavior, access control, and integration tests before being described as implemented.

## 11. Architecture status

| Capability | Status | Evidence or limitation |
|---|---|---|
| Go modular-monolith structure | Implemented | One Go module; command and internal package boundaries |
| Platform API process | Implemented | `cmd/platform-api` |
| Security worker process | Implemented | `cmd/security-worker`; OPA and Trivy are runtime prerequisites |
| Bearer authentication and role checks | Implemented | `internal/auth`, API middleware |
| Policy evaluation and default deny | Implemented | `internal/policy`; API currently supplies an empty rule set |
| Audit logging | Implemented | `internal/audit` and evaluator integration |
| Bounded HTTP lifecycle | Implemented in API entrypoint | Dedicated lifecycle tests remain outstanding per ADR-0010 |
| Authenticated-principal actor binding | Proposed | ADR-0006; handler still accepts body actor |
| Bounded strict JSON parsing | Proposed | ADR-0007; handler currently uses basic decoder |
| Separate readiness endpoint | Proposed | ADR-0011; current API has `/healthz` only |
| Hardened image release controls | Partially implemented / follow-up required | Non-root Distroless API image exists; digest pinning and supply-chain evidence remain |
| Kubernetes deployment manifests | Present in repository | No live-cluster deployment claim |
| Durable persistence or message broker | Not established | No such runtime component is established by the inspected request path |

## 12. Evolution rules

Future architecture changes must:

1. Start from a concrete requirement or observed limitation.
2. Update or add an ADR when a significant design decision is made.
3. Implement the behavior before describing it as implemented.
4. Add tests at the boundary where the behavior can fail.
5. Update API contracts, deployment configuration, and operational documentation together when their contracts change.
6. Preserve least privilege, bounded resource use, explicit lifecycle behavior, and secure defaults.
7. Record actual CI evidence and unresolved gaps without hiding failures.
8. Introduce a new process, service, datastore, broker, or language only when the operational or domain benefit justifies its complexity.

## 13. Related architecture decisions

- [ADR-0001 — Project Scope and Engineering Principles](adr/0001-project-scope-and-engineering-principles.md)
- [ADR-0002 — Language Selection](adr/0002-language-selection.md)
- [ADR-0003 — Security Model](adr/0003-security-model.md)
- [ADR-0004 — CI/CD Design](adr/0004-ci-cd-design.md)
- [ADR-0005 — Architecture Style](adr/0005-architecture-style.md)
- [ADR-0006 — Bind Policy Actor to Authenticated Principal](adr/0006-bind-policy-actor-to-authenticated-principal.md)
- [ADR-0007 — Bounded Strict JSON Request Parsing](adr/0007-bounded-strict-json-request-parsing.md)
- [ADR-0008 — Validate Request ID and Fail-Safe Generation](adr/0008-validate-request-id-and-fail-safe-generation.md)
- [ADR-0009 — Reject Malformed Duration Configuration](adr/0009-reject-malformed-duration-configuration.md)
- [ADR-0010 — Bounded HTTP Server Lifecycle](adr/0010-bounded-http-server-lifecycle.md)
- [ADR-0011 — Separate API Liveness from Readiness](adr/0011-separate-api-liveness-from-readiness.md)
- [ADR-0012 — Standardize Container Image Build and Runtime Security](adr/0012-standardize-container-image-build-and-runtime-security.md)
