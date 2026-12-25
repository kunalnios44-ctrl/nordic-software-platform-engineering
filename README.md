# Nordic Software & Platform Engineering

**A Go-based engineering portfolio exploring secure application services, policy evaluation, and platform delivery practices.**

[![CI pipeline](https://github.com/kunalnios44-ctrl/nordic-software-platform-engineering/actions/workflows/pipeline.yml/badge.svg?branch=main)](https://github.com/kunalnios44-ctrl/nordic-software-platform-engineering/actions/workflows/pipeline.yml)
[![Go version](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

> The Actions badge is live and reflects GitHub's current workflow status for `main`. A workflow definition or badge is not proof that every commit passed; inspect the linked run for the exact commit and jobs.

## 1. Overview

This repository is a practical software and platform engineering portfolio. Its application foundation is a **modular monolith** implemented as one Go module, with explicit package boundaries and two separately executable processes:

- **platform-api** — an HTTP API with bearer-token authentication, role checks, policy evaluation, audit logging, and bounded server lifecycle behavior.
- **security-worker** — a periodic worker that validates Rego policies with OPA and scans a configured container image with Trivy.

The repository also contains Kubernetes manifests, Terraform-related infrastructure, security policies, operational material, and an automated GitHub Actions verification pipeline.

The project favors reviewable implementation and recorded evidence over claims based on directory names or diagrams. The architecture and implementation status are documented in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

### Current implementation at a glance

| Area | Current state |
|---|---|
| Go application | One Go 1.23 module |
| Application processes | `cmd/platform-api` and `cmd/security-worker` |
| API authentication | Shared bearer token, constant-time comparison, configured service principal |
| Authorization | Role middleware; API route requires `platform-admin` |
| Policy evaluation | In-process evaluator; no rules are wired into the API yet, so decisions default to deny |
| Audit | Structured decision logging |
| Security worker | OPA strict policy check and Trivy HIGH/CRITICAL image scan |
| Container | Multi-stage API image with Distroless non-root runtime |
| Kubernetes | Deployment and internal ClusterIP Service, Kustomize base, and development/production overlays |
| Delivery | CI verification and container/Terraform validation builds; no application deployment or release publishing |

## 2. Architecture

The diagram shows the current process and request boundaries. The API and worker are separate executables; no message broker or API-to-worker network integration is currently established.

```mermaid
flowchart TB
    Client[API Client] --> Router[HTTP Router]
    subgraph API["platform-api · cmd/platform-api"]
      Router --> Auth["Bearer Authentication"]
      Auth --> Role["Role Authorization"]
      Role --> Handler["Policy HTTP Handler"]
      Handler --> Evaluator["Policy Evaluator"]
      Evaluator --> Audit["Audit Logger"]
      ConfigA["Validated Configuration"] --> APIStart["API Server Lifecycle"]
    end
    subgraph Worker["security-worker · cmd/security-worker"]
      ConfigW["Validated Configuration"] --> Loop["Periodic Scan Loop"]
      Loop --> OPA["OPA strict policy validation"]
      Loop --> Trivy["Trivy image scan"]
    end
    Handler --> Response["JSON Decision"]
```

### API routes

| Method | Route | Behavior |
|---|---|---|
| `GET` | `/healthz` | Unauthenticated liveness response |
| `GET` | `/readyz` | Unauthenticated traffic-readiness response |
| `POST` | `/v1/policies/evaluate` | Requires bearer authentication and the `platform-admin` role |

The policy evaluator currently receives an empty rule set from API startup. The endpoint is therefore an implemented evaluation path, but it does **not** demonstrate a configured production policy catalogue or allow decision.

### Main repository map

| Path | Purpose |
|---|---|
| `cmd/` | Executable entry points for the API and security worker |
| `internal/api/` | HTTP routes, handlers, and middleware |
| `internal/auth/` | Bearer authentication and role authorization |
| `internal/policy/` | Policy request evaluation and default-deny behavior |
| `internal/audit/` | Audit event logging |
| `internal/config/` | Environment configuration and validation |
| `pkg/` | Shared logging, errors, and version utilities |
| `api/openapi/` | API contract material |
| `docs/adr/` | Architecture Decision Records |
| `kubernetes/` | Base manifests and environment overlays |
| `infrastructure/` | Infrastructure and Terraform validation assets |
| `security/policies/` | Rego policy files checked by the worker |
| `.github/workflows/` | CI workflow definitions |
| `operations/`, `reliability/`, `observability/` | Operational and platform engineering material |

## 3. Quick start

### Requirements

- Go **1.23** (matches `go.mod` and the Docker build stage).
- Git.
- OpenSSL (only for generating a local development token).
- For the security worker: OPA CLI and Trivy installed and available on `PATH`.

### Run the API locally

From the repository root:

```bash
export APP_ENV=development
export HTTP_ADDR=:8080
export PLATFORM_AUTH_TOKEN="$(openssl rand -hex 32)"

go run ./cmd/platform-api
```

In a second terminal, use the same token value:

```bash
export PLATFORM_AUTH_TOKEN="<the same token from the API terminal>"

curl --fail-with-body http://localhost:8080/healthz

curl --fail-with-body \
  -X POST http://localhost:8080/v1/policies/evaluate \
  -H "Authorization: Bearer $PLATFORM_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "action": "read",
    "resource": "example-resource"
  }'
```

The health route should return HTTP 200 when the API is running. The policy request is expected to return a deny decision while the API is wired to an empty rule set. That is the current default-deny behavior, not a successful authorization example.

The API derives the policy actor from the authenticated principal; clients send only `action` and `resource`. The handler enforces a 16 KiB body limit, rejects unknown fields, and requires exactly one JSON value.

### Run tests and static checks

```bash
go test -race ./...
go vet ./...
go build ./...
```

The repository CI workflow runs these checks alongside formatting, module verification, infrastructure script syntax, ADR integrity, and container validation.

### Run the security worker

The worker requires both external tools and a target image:

```bash
export APP_ENV=development
export OPA_POLICY_DIR=security/policies
export CONTAINER_IMAGE=alpine:3.21
export SECURITY_SCAN_INTERVAL=30s

go run ./cmd/security-worker
```

The worker executes `opa check --strict` against the policy directory and runs Trivy against `CONTAINER_IMAGE`, failing a scan command for HIGH or CRITICAL findings. Use an image appropriate to your own test environment; scan results depend on the selected image and current vulnerability database.

### Configuration reference

All values below are read by `internal/config` or the security worker:

| Variable | Used by | Default / requirement |
|---|---|---|
| `SERVICE_NAME` | Both processes | Process-specific default |
| `APP_ENV` | Both | `development`; allowed: development, staging, production |
| `HTTP_ADDR` | API | `:8080` |
| `LOG_LEVEL` | Both | `info` |
| `HTTP_READ_TIMEOUT` | Shared config | `10s` |
| `HTTP_WRITE_TIMEOUT` | Shared config | `15s` |
| `SHUTDOWN_TIMEOUT` | Shared config | `10s` |
| `PLATFORM_AUTH_TOKEN` | API | Required for successful bearer authentication; production requires at least 16 characters |
| `SECURITY_SCAN_INTERVAL` | Worker | `30s` |
| `OPA_POLICY_DIR` | Worker | `security/policies` |
| `CONTAINER_IMAGE` | Worker | Required; worker exits if unset |

Never commit real tokens or other secrets. The local token above is generated for development only; use an appropriate secret-management mechanism in deployed environments.

## 4. Kubernetes deployment model

Kubernetes configuration is organized as a shared Kustomize base with environment-specific overlays.

- **Base:** An `apps/v1 Deployment` for `platform-api` and an internal `ClusterIP Service` on TCP port `8080`.
- **Rollout:** RollingUpdate with `maxSurge: 1`, `maxUnavailable: 0`, and a revision history limit of five.
- **Development overlay:** Namespace `platform-development`, one replica, and `APP_ENV=development`.
- **Production overlay:** Namespace `platform-production`, three replicas, production image tag `0.1.0`, and `APP_ENV=production`.
- **Health checks:** Startup and liveness use `/healthz`; readiness uses `/readyz`.
- **Resources:** Base requests are 100m CPU/128Mi memory and limits are 500m CPU/256Mi memory. Production overrides these to 500m CPU/256Mi memory requests and 1 CPU/512Mi memory limits.
- **Pod/container security:** Non-root UID/GID 65532, RuntimeDefault seccomp, no service-account token automount, no privilege escalation, read-only root filesystem, and all Linux capabilities dropped.
- **Production secret:** `PLATFORM_AUTH_TOKEN` is sourced from the `platform-api-auth` Secret key `token`.

These are manifest-level settings, not evidence of a live cluster deployment. The manifests do not currently define HPA, PDB, Ingress, NetworkPolicy, or automated application deployment.

## 5. Security and engineering controls

Implemented in the current source/configuration:

- **Default deny:** the policy evaluator denies requests when no rule matches; the API currently starts with no configured rules.
- **Constant-time token comparison:** bearer token equality is checked with Go's constant-time comparison.
- **Role authorization:** the policy route is protected by authentication and the configured `platform-admin` role.
- **Input validation:** authenticated actor, action, and resource identifiers are validated; JSON bodies are bounded and strictly decoded.
- **Bounded HTTP lifecycle:** read/header/write/idle timeouts and signal-aware graceful shutdown are configured in the API process.
- **Container runtime hardening:** the API Dockerfile uses a Distroless non-root runtime; the Kubernetes Deployment also specifies non-root execution, RuntimeDefault seccomp, dropped capabilities, and a read-only root filesystem.
- **Security worker checks:** OPA strict policy validation and Trivy HIGH/CRITICAL image scanning are implemented as worker commands.
- **CI verification:** formatting, module integrity, `go vet`, race tests, builds, script syntax, ADR structure, and container/Terraform validation are defined in the pipeline.

These controls are not a claim of complete production security. In particular, the API currently uses a shared configured service principal; token rotation, an end-user identity provider, a live policy-loading lifecycle, and a durable audit backend are not established by the current implementation.

## 6. Architecture Decision Records

The repository contains 13 sequential ADRs. ADRs 0001–0011 are Accepted and document decisions reflected in the current implementation. ADR-0012 and ADR-0013 are Proposed; they record intended container supply-chain and Kubernetes deployment architecture decisions, not completed release or production deployment guarantees.

| ADR | Decision | Status |
|---|---|---|
| [0001](docs/adr/0001-project-scope-and-engineering-principles.md) | Project scope and engineering principles | Accepted |
| [0002](docs/adr/0002-language-selection.md) | Language selection | Accepted |
| [0003](docs/adr/0003-security-model.md) | Security model | Accepted |
| [0004](docs/adr/0004-ci-cd-design.md) | Continuous integration and delivery design | Accepted |
| [0005](docs/adr/0005-architecture-style.md) | Architecture style | Accepted |
| [0006](docs/adr/0006-bind-policy-actor-to-authenticated-principal.md) | Bind policy actor to authenticated principal | Accepted |
| [0007](docs/adr/0007-bounded-strict-json-request-parsing.md) | Bounded and strict JSON request parsing | Accepted |
| [0008](docs/adr/0008-validate-request-id-and-fail-safe-generation.md) | Validate request IDs and fail safely on generation errors | Accepted |
| [0009](docs/adr/0009-reject-malformed-duration-configuration.md) | Reject malformed duration configuration | Accepted |
| [0010](docs/adr/0010-bounded-http-server-lifecycle.md) | Bound HTTP server lifecycle and graceful shutdown | Accepted |
| [0011](docs/adr/0011-separate-api-liveness-from-readiness.md) | Separate API liveness from readiness | Accepted |
| [0012](docs/adr/0012-standardize-container-image-build-and-runtime-security.md) | Standardize container image build and runtime security | Proposed |
| [0013](docs/adr/0013-kubernetes-deployment-architecture.md) | Kubernetes deployment architecture | Proposed |

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the current-state architecture, request flow, and known implementation gaps.

## 7. CI and live evidence

The GitHub Actions workflow is [`.github/workflows/pipeline.yml`](.github/workflows/pipeline.yml). It runs on pushes and pull requests targeting `main`, and supports manual dispatch.

- [Live workflow status](https://github.com/kunalnios44-ctrl/nordic-software-platform-engineering/actions/workflows/pipeline.yml)
- [All workflow runs](https://github.com/kunalnios44-ctrl/nordic-software-platform-engineering/actions)

The badge at the top updates from GitHub Actions. For engineering review, open a specific completed run and verify its commit SHA, trigger, and job results. Do not treat the badge alone as evidence for a particular commit.

## 8. Honest project status and boundaries

This is an **engineering portfolio reference**, not a deployed commercial service.

- No live production Kubernetes cluster deployment is claimed.
- Kubernetes manifests and Terraform-related assets are repository artifacts; they do not prove that infrastructure has been provisioned.
- The CI workflow verifies code and build artifacts; it does not deploy the application or publish a release.
- The API's policy evaluator currently has no rules configured and therefore denies requests by default.
- ADRs marked Proposed describe intended decisions and constraints, not completed implementation.
- The root Dockerfile builds the API image only. The security worker requires OPA and Trivy in its execution environment.
- The API exposes `/healthz` liveness and `/readyz` readiness; neither proves a live production deployment.
- No production database, durable audit store, message broker, or external identity provider is established by the current request path.

The project's engineering standard is straightforward: describe only what source, tests, configuration, and recorded CI evidence can support; update the documentation when implementation changes.

## License

Licensed under the [MIT License](LICENSE).
