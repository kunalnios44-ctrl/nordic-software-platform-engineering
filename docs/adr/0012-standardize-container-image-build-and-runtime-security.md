# ADR-0012: Container Build and Runtime Security

- **Status:** Proposed
- **Date:** 2026-12-14
- **Related:** ADR-0003, ADR-0004, ADR-0010, ADR-0011

## Context

The API image already uses a multi-stage Go build and a Distroless non-root runtime. However, the base images are tag-based rather than digest-pinned. The repository does not yet establish image SBOM/provenance, digest-based promotion, or a release scan gate. The worker is not built by the root Dockerfile.

## Decision

Retain the multi-stage, minimal, non-root API image as the baseline. Before treating container delivery as release-ready, add verified digest pinning, scan the exact image digest with a documented severity/exception policy, retain SBOM and provenance evidence, and promote the same digest between environments.

Do not claim that the security worker has a container image until its build and runtime requirements are implemented.

## Consequences

The current API image has a smaller, non-root runtime, but reproducible release inputs and supply-chain evidence remain incomplete. These controls are proposed work, not completed guarantees.

## Proof

- Current API image: `Dockerfile`
- Current container build check: `container-build` job in `.github/workflows/pipeline.yml`
- Missing release controls: digest pinning, SBOM/provenance, digest promotion, and worker image
