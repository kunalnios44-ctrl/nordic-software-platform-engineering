# ADR-0012: Standardize Container Image Build and Runtime Security

- **Status:** Proposed
- **Date:** 2026-12-14
- **Decision owners:** Project maintainers
- **Related:** ADR-0003 — Security Model; ADR-0004 — Continuous Integration and Delivery Design; ADR-0010 — Bound HTTP Server Lifetime and Drain Requests Gracefully; ADR-0011 — Separate API Liveness from Readiness

## Context

The repository contains a root-level `Dockerfile` for the platform API. It already uses a multi-stage build:

- The build stage uses `golang:1.23-alpine`, matching the Go language version declared in `go.mod`.
- The build sets `CGO_ENABLED=0` and `GOOS=linux`, and uses `-trimpath` plus linker flags to produce a smaller static Linux binary.
- The runtime stage uses `gcr.io/distroless/static-debian12:nonroot`.
- The binary is copied into the runtime image with non-root ownership, the image declares port 8080, and the process runs as `nonroot:nonroot`.

These are meaningful existing hardening choices, but the current Dockerfile does not pin either base image by digest. The tags can therefore resolve to different image contents over time. The repository's `.dockerignore` excludes Git metadata, documentation, tests, and common local artifacts, but the container build and release process still needs an explicit policy for provenance, vulnerability evidence, and immutable image promotion.

The security worker is a separate Go executable. Its entrypoint invokes the external `opa` and `trivy` commands and scans a configured container image. The inspected root Dockerfile builds only `cmd/platform-api`; it does not establish a container image for the security worker or prove that OPA and Trivy are installed in a worker runtime image. This ADR must not imply that the worker is already containerized.

A container image is both a build artifact and a runtime security boundary. A small image alone does not establish that its source, dependencies, base layers, or published artifact are trustworthy.

## Decision

Adopt a least-privilege, reproducible-by-policy container image baseline for deployable Go services. The existing API Dockerfile is the starting implementation; the additional controls below remain requirements to implement and verify.

1. **Keep builds multi-stage.** Compile Go binaries in a dedicated builder stage and copy only the required executable and explicitly required runtime assets into the final image. Build tools, source code, test files, and package managers must not be present in the final runtime image unless a documented runtime requirement justifies them.
2. **Run as non-root.** Runtime images must declare a non-root user explicitly. The application must not require root privileges for its normal operation. Any future need for elevated privileges must be justified and narrowly scoped.
3. **Prefer minimal runtime images.** Use a minimal runtime base appropriate to the binary's runtime requirements. Distroless is the current API baseline; do not add a shell or debugging utilities to production images by default.
4. **Make base-image inputs immutable for release builds.** Pin builder and runtime base images by verified digest in the release build path. Human-readable version tags may be retained alongside digests for maintainability, but tags alone are not an immutable release input.
5. **Keep the build aligned with the module toolchain.** The builder Go version must be compatible with the version declared in `go.mod`. Toolchain changes must update the module declaration and builder input together and be covered by CI.
6. **Build for the intended target explicitly.** Set the target operating system and architecture deliberately. Keep CGO disabled only while the application and all linked dependencies remain compatible with a static binary; revisit this choice if a real dependency requires CGO.
7. **Treat image scanning as a release gate, not as proof of safety.** Scan the exact image digest intended for promotion, define severity and exception policy, and retain machine-readable results. A successful scan means only that the configured scanner and policy found no blocking issue at that point in time.
8. **Preserve artifact identity across environments.** Build once, identify the artifact by digest, and promote that same digest between environments. Do not rebuild independently for each environment and assume the outputs are identical.
9. **Produce supply-chain evidence for published images.** The release pipeline should generate an SBOM and provenance tied to the source revision and image digest. Signing and verification should be added before an image is treated as a trusted deployment input. These controls are requirements, not claims about the current pipeline.
10. **Keep secrets out of image layers and build arguments.** Credentials and environment-specific configuration must be supplied at runtime through the deployment's secret/configuration mechanism. They must not be copied into the build context or persisted in image history.
11. **Give each executable an explicit image contract.** The platform API and security worker have different runtime needs. A future worker image must deliberately provide and version the OPA and Trivy executables it invokes, run with the least privileges needed for scanning, and document any host/container access it requires. Do not reuse the API image blindly.
12. **Do not claim deployment hardening from a Dockerfile alone.** Runtime controls such as read-only root filesystem, dropped Linux capabilities, seccomp profile, resource limits, and network restrictions belong to the deployment configuration and must be verified there when that configuration is introduced.

## Alternatives Considered

1. **Use one-stage Go images:** Rejected because compiler tooling and source material would remain in the runtime image, increasing image contents and attack surface.
2. **Run the application as root:** Rejected because the service does not require root for its normal HTTP operation and unnecessary privilege increases the impact of a process compromise.
3. **Use a general-purpose distribution image with a shell:** Rejected as the default because the current API is a statically linked Go binary and does not need an interactive operating-system environment at runtime.
4. **Use mutable tags as the only release reference:** Rejected because the same tag can resolve to different bytes at different times, weakening reproducibility and auditability.
5. **Rebuild separately for development, staging, and production:** Rejected because environment-specific rebuilds can produce different artifacts from the same source revision.
6. **Treat a clean vulnerability scan as a security guarantee:** Rejected because scanners have coverage limits, findings can emerge later, and image scanning does not validate application logic, runtime configuration, provenance, or deployment permissions.
7. **Put API and security-worker binaries into one image:** Rejected as the default because the processes have different responsibilities and runtime dependencies. Separate images allow narrower contents, privileges, and release lifecycles.
8. **Add every possible runtime hardening setting to the Dockerfile:** Rejected because several important controls are enforced by the container runtime or orchestrator, not by the image itself.

## Consequences

### Positive

- The API retains a small, non-root runtime image and a separate build stage.
- Immutable base-image references and artifact digests can improve release repeatability and traceability.
- Image scanning, SBOM, and provenance become explicit release evidence rather than informal assumptions.
- Separate service images can reduce unnecessary tools and privileges in each runtime.
- The policy distinguishes image-level controls from deployment-level controls.

### Trade-offs and limitations

- Digest pinning requires a deliberate update process so security fixes in base images are not missed.
- Minimal/distroless images make interactive debugging harder; diagnosis should use logs, metrics, traces, and controlled debug tooling rather than expanding production images by default.
- SBOMs and provenance add pipeline steps and artifact-retention requirements.
- A vulnerability scanner can produce false positives and false negatives; exceptions need ownership, rationale, and expiry.
- A non-root image can still be insecure if the application has excessive permissions, exposes unsafe endpoints, or receives an overly privileged runtime configuration.
- The current Dockerfile builds only the API. This ADR does not claim that the security worker has a completed image or that any image is currently published, signed, or promoted by digest.

## Implementation and Verification Status

**Partially present in the API Dockerfile; the complete policy is not yet implemented or verified.**

Observed in the current repository:

- Multi-stage API build using a Go 1.23 Alpine builder.
- Static Linux build with CGO disabled, path trimming, and linker stripping.
- Distroless Debian 12 non-root runtime image.
- Explicit non-root user and executable entrypoint.
- A root `.dockerignore` excluding common development-only content.

Not established by the inspected files:

- Base-image digest pinning.
- A verified image vulnerability-scan gate for the exact release digest.
- SBOM generation and retention.
- Build provenance and image signing/verification.
- Immutable digest promotion between environments.
- A dedicated security-worker image containing compatible OPA and Trivy binaries.
- Deployment-level read-only filesystem, capability, seccomp, resource, or network restrictions.

Verification required before marking this ADR Accepted:

1. Build the API image from a clean checkout using the declared Go toolchain.
2. Inspect the final image configuration and verify that the process runs as a non-root user.
3. Verify that the final image contains the API executable and required runtime assets, but not the Go compiler or build-stage source tree.
4. Pin and record the builder and runtime image digests used by the release build.
5. Scan the exact built image digest and retain the scanner version, policy, timestamp, and result.
6. Generate an SBOM and provenance record linked to the source commit and image digest.
7. If a worker image is introduced, test that its OPA and Trivy versions are available and that its runtime permissions are limited to the documented scan workflow.
8. Validate deployment-level hardening independently from image-level checks.
9. Run the repository's configured CI checks and inspect the workflow result for the exact commit. Do not infer a passing CI run from a successful image build alone.

## Scope Boundaries

This decision covers container image construction, image contents, image identity, and evidence associated with image release. It does not select a container registry, Kubernetes distribution, deployment platform, image promotion product, vulnerability exception service, or secret-management provider. It does not define a complete Kubernetes Pod security policy.

It does not claim that the API or worker is deployed, that images are published, or that the proposed supply-chain controls are active.

## Revisit Conditions

Revisit this decision when the application introduces CGO-dependent libraries, requires additional runtime assets, adopts a different deployment platform, or establishes a registry and release pipeline with concrete signing and provenance capabilities. Reassess base-image choices when the selected image family changes its support lifecycle. Any revision must preserve least privilege, immutable artifact identity, and verifiable release evidence.
