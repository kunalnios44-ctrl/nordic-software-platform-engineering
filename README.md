<!-- Nordic Software & Platform Engineering | README -->

<div align="center">
  <img src="https://capsule-render.vercel.app/api?type=waving&color=0:0B1220,45:123B52,100:087E8B&height=230&section=header&text=Nordic%20Software%20%26%20Platform%20Engineering&fontSize=29&fontColor=F8FAFC&fontAlignY=38&desc=Secure%20Software%20%7C%20Platform%20Engineering%20%7C%20Reliability&descAlignY=59&descSize=14" alt="Nordic Software and Platform Engineering banner" width="100%" />
  <br/>

  **A practical engineering portfolio focused on building secure, reliable and maintainable systems.**

  <p>
    <img src="https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white" alt="Go 1.23" />
    <img src="https://img.shields.io/badge/License-Apache--2.0-blue" alt="Apache 2.0 license" />
    <img src="https://img.shields.io/badge/Status-Under%20Development-orange" alt="Under development" />
    <img src="https://img.shields.io/badge/Focus-Software%20%26%20Platform%20Engineering-0F766E" alt="Software and platform engineering" />
  </p>
</div>

---

## Overview

This repository is a hands-on engineering portfolio for designing, implementing, testing, and operating software and platform capabilities. It emphasizes clear architecture, secure defaults, reproducible verification, operational thinking, and honest documentation.

The project is developed in small, reviewable milestones. A capability is described as implemented only when its source code, tests, configuration, or reproducible evidence supports that claim.

## Engineering principles

- **Security by default:** explicit authentication and authorization boundaries, default-deny policy behavior, careful secret handling.
- **Maintainable design:** small packages, clear interfaces, predictable errors, and documented trade-offs.
- **Evidence over claims:** tests and verification should support every implementation statement.
- **Operational readiness:** reliability, observability, automation, and deployment practices introduced alongside working examples.
- **Incremental delivery:** focused changes that can be reviewed, tested, and understood.

## Current implementation

The current Go codebase includes foundational packages for:

- HTTP API handler logic for health responses and policy evaluation.
- Request ID and bearer-token/role middleware.
- Token authentication and role authorization.
- Policy rule validation and a default-deny policy evaluator.
- Structured audit logging.
- Configuration loading and validation.
- Identifier validation, secret comparison, and secret redaction.
- Structured JSON logging and build-version metadata.

### Current maturity and limitations

This is an early implementation milestone, not a production service. The repository does not yet provide a complete runnable service entry point, complete route registration, production deployment, or a fully integrated platform/security toolchain. Roadmap items below remain planned until implemented and verified.

## Architecture at a glance

The diagram shows the intended high-level separation. It is an architectural direction, not a claim that every layer is already integrated.

```mermaid
flowchart TB
    Client[API Client] --> API[HTTP API Layer]
    API --> Middleware[Request ID / Authentication Middleware]
    Middleware --> Auth[Authentication & Authorization]
    Middleware --> Policy[Policy Validation & Evaluation]
    Policy --> Audit[Audit Logging]
    API --> Config[Configuration & Validation]
    API --> Observability[Structured Logs & Build Metadata]
```

### Repository structure

```text
.
├── cmd/                 # Executable entry points (planned)
├── internal/            # Application and domain implementation
├── pkg/                 # Reusable supporting packages
├── docs/
│   └── adr/             # Architecture Decision Records
├── infrastructure/      # Infrastructure examples and evolution
├── Dockerfile
├── compose.yaml
├── go.mod
└── README.md
```

The structure will evolve with concrete implementation. A directory or design note alone is not treated as a delivered capability.

## Technology

| Area | Current / intended technology |
|---|---|
| Primary language | Go 1.23 (module declaration) |
| Current implementation | Go standard library |
| Source control | Git and GitHub |
| Architecture documentation | Markdown and ADRs |
| CI/CD | Planned for verified, automated repository checks |
| Containers and infrastructure | Docker / Compose and infrastructure examples, evolving with implementation |

Only tools backed by actual repository files and working examples should be described as implemented.

## Local verification

Run these commands from the repository root:

```bash
go mod verify
go build ./...
go test ./...
```

These are the baseline local checks. No passing CI status is claimed in this README; automated workflow status should be displayed only after a workflow exists and a run has completed successfully.

## Architecture Decision Records

Technical decisions and their rationale are documented in [`docs/adr/`](docs/adr/). The current ADR set records foundational project and architecture decisions. Each decision should make its status clear and capture context, the decision, and relevant consequences.

## Roadmap

Items below are planned areas of work, not completed features.

- [ ] Complete the runnable service entry point and route registration.
- [ ] Expand API and domain-level tests.
- [ ] Establish a verified GitHub Actions pipeline for formatting, module verification, build, and tests.
- [ ] Add dependency and security checks with documented scope.
- [ ] Develop container and local environment workflows.
- [ ] Add infrastructure-as-code and deployment examples.
- [ ] Expand observability, reliability, and operational documentation.
- [ ] Record significant design changes through reviewed ADRs.

## Development workflow

1. Define a small engineering milestone.
2. Implement the behavior with relevant tests.
3. Run formatting, build, tests, and applicable checks.
4. Update documentation to match the code.
5. Review the change and retain reproducible verification evidence.

## Scope and integrity

This repository is an engineering work sample. It does not claim production deployment, external certification, or regulatory compliance. All implementation and maturity claims should be traceable to code, configuration, tests, documentation, or recorded verification results.

---

<div align="center">
  **Built with a focus on clarity, security, reliability, and engineering evidence.**
  <br/>
  <sub>Nordic Software & Platform Engineering · Work in progress</sub>
</div>
