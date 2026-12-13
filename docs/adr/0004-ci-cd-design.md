# ADR-0004: Continuous Integration and Delivery Design

- **Status:** Accepted
- **Date:** 2026-12-13
- **Decision owners:** Project maintainers
- **Related:** ADR-0001 — Project Scope and Engineering Principles; ADR-0002 — Language Selection; ADR-0003 — Security Model; ADR-0005 — Architecture Style

## Context

The repository is an early-stage Go application and platform-engineering work sample. Its current GitHub Actions configuration contains one workflow at `.github/workflows/ci.yml`.

The workflow runs for pushes and pull requests targeting `main`. It downloads the repository archive for the triggering commit, configures Go using the version declared in `go.mod`, verifies downloaded module checksums with `go mod verify`, and runs `go build ./...` and `go test ./...` when Go source files are present.

The current workflow does not run formatting checks, `go vet`, race-enabled tests, static analysis, dependency vulnerability scanning, container builds, deployment, or release publication. There is no separate CD workflow in the inspected workflow directory. The README also states that the repository does not yet contain a runnable service entry point or production deployment.

The CI/CD design must therefore improve verification incrementally without claiming that deployment or production delivery already exists.

## Decision

Use GitHub Actions as the repository's automation platform. Keep continuous integration mandatory for changes targeting `main`, and introduce delivery automation only when there is a deployable artifact and a defined target environment.

### 1. Continuous integration

The CI workflow is the required quality gate for source changes.

The current baseline checks are:

1. Retrieve the source revision associated with the workflow event.
2. Configure the Go toolchain from `go.mod`.
3. Verify Go module integrity with `go mod verify`.
4. Compile all Go packages with `go build ./...`.
5. Execute Go tests with `go test ./...`.

The next quality improvements should be added as explicit, independently understandable checks when the repository's code and workflow environment support them:

- Formatting verification using `gofmt`.
- Static checks using `go vet ./...`.
- Race-enabled tests using `go test -race ./...` on supported runners.
- Dependency and vulnerability review using a maintained scanner.
- Workflow and configuration validation appropriate to the files introduced.

A check must not be documented as active until it is present in the workflow and its execution has been observed. If a check is unsupported by the current runner or toolchain, the limitation must be documented rather than hidden behind a successful placeholder step.

### 2. Pull request and main-branch behavior

- Pull requests targeting `main` must run the CI verification workflow.
- Pushes to `main` must run the same baseline verification.
- CI failures must be visible and must be resolved before describing the revision as verified.
- Changes should remain small enough that a failed check can be traced to a specific change.
- Branch protection or required-status-check enforcement is a repository setting and is not claimed to be enabled by this ADR.

### 3. Continuous delivery and deployment

Continuous delivery is a future capability, not part of the current implementation.

A separate delivery workflow may be introduced only after all of the following exist:

- A runnable application or other explicitly defined deliverable.
- A reproducible build artifact with a version or immutable revision identifier.
- A documented target environment and deployment procedure.
- A defined configuration and secret-delivery mechanism.
- A health or rollout verification strategy.
- A rollback or recovery procedure appropriate to the deployment target.

Deployment credentials must be stored in GitHub's protected secret or environment mechanisms, not committed to the repository or embedded in workflow files. Production deployment should use an explicitly protected environment and least-privilege credentials.

Until these prerequisites are implemented, no automated production deployment, release publication, or deployment safety guarantee is claimed.

### 4. Workflow security and maintainability

- Pin third-party actions to reviewed immutable commit SHAs when adopting them for security-sensitive workflows; document intentional update procedures.
- Grant each workflow only the minimum required GitHub token permissions.
- Do not expose secrets to untrusted pull-request code.
- Prefer explicit toolchain versions and reproducible commands.
- Keep CI steps deterministic and fail visibly when a required command fails.
- Avoid downloading or executing unverified scripts as part of the verification path.
- Keep CI focused on validation; do not add deployment side effects to pull-request verification.

The current workflow's repository archive download and its actual permission requirements should be reviewed as part of a future workflow-hardening change. This ADR does not assert that all of the above hardening controls are already present.

## Alternatives considered

1. **GitHub Actions:** Selected because it is already used by the repository and integrates directly with its GitHub pull-request workflow.
2. **External CI provider:** Deferred because introducing another service would add configuration and operational overhead without a current requirement.
3. **CI and deployment in one workflow:** Rejected for the current stage because build verification and deployment have different permissions, triggers, and failure consequences.
4. **Deploy on every push to main:** Rejected until a runnable service, target environment, release artifact, and rollback strategy exist.

## Consequences

### Positive

- Contributors have one visible, repeatable baseline for module verification, compilation, and tests.
- Pull-request and main-branch changes are checked through the same CI workflow.
- Delivery automation is kept separate from source validation.
- The repository can expand its quality gates as real code and tests are added.
- Documentation can distinguish active checks from planned checks.

### Trade-offs

- The current CI baseline is intentionally limited and does not establish security, formatting, race-safety, or deployment readiness.
- Additional checks increase workflow time and maintenance requirements.
- Deployment automation will remain unavailable until the application and operational prerequisites exist.

## Implementation status

| Capability | Status | Evidence or boundary |
|---|---|---|
| GitHub Actions CI | Implemented | `.github/workflows/ci.yml` |
| Push and pull-request triggers for `main` | Implemented | Workflow trigger configuration |
| Go toolchain from `go.mod` | Implemented | Setup Go step |
| Module verification | Implemented | `go mod verify` |
| Go build and unit tests | Implemented | `go build ./...` and `go test ./...` |
| Formatting and `go vet` gates | Not implemented in current workflow | Proposed quality improvements |
| Race-enabled test gate | Not implemented in current workflow | Proposed quality improvement |
| Dependency vulnerability scanning | Not implemented in current workflow | Future security-quality gate |
| Separate CD workflow | Not implemented | Requires a deployable artifact and target |
| Automated production deployment | Not implemented | No verified runnable service or production target |

## Verification and evidence rules

A workflow run is evidence only for the jobs and steps that actually executed in that run. A green CI result must not be described as proof of checks that are absent from the workflow.

Before adding a new required check:

1. Confirm the command works locally or on the intended runner.
2. Add the check as an explicit workflow step.
3. Confirm the workflow executes that step on a real commit or pull request.
4. Review the run result and preserve the run URL or commit SHA as evidence.
5. Update this ADR or the relevant engineering documentation if the active pipeline changes.

## Revisit conditions

Revisit this decision when the repository gains a runnable service, container image, release artifact, deployment environment, or additional language/toolchain. Any CI/CD expansion must be backed by workflow configuration and observed execution, not by directory names or planned files alone.
