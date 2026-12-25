# ADR-0013: Kubernetes Deployment Architecture

- **Status:** Proposed
- **Date:** 2026-12-25
- **Related:** ADR-0003, ADR-0004, ADR-0010, ADR-0011, ADR-0012

## Context

The repository deploys `platform-api` with Kubernetes manifests organized as a reusable Kustomize base and separate development and production overlays. The deployment needs a consistent internal service endpoint, controlled rollout behavior, health checks, resource boundaries, and a restricted container runtime.

The current manifests define these deployment settings. They do not establish every production Kubernetes capability, so this ADR records only the architecture that is present in the repository.

## Decision

1. **Workload:** Run the API as an `apps/v1 Deployment` named `platform-api`. The base declares one replica and retains five rollout revisions.
2. **Rollouts:** Use `RollingUpdate` with `maxSurge: 1` and `maxUnavailable: 0`.
3. **Internal networking:** Expose the workload through a `ClusterIP Service` named `platform-api`, on TCP port `8080`, targeting the named container port `http`. No public ingress is defined here.
4. **Manifest composition:** Keep common Deployment and Service resources in `kubernetes/base`. Use Kustomize overlays to apply environment-specific namespace, replica count, image, and configuration.
5. **Environment separation:** The development overlay targets namespace `platform-development`, one replica, and `APP_ENV=development`. The production overlay targets namespace `platform-production`, three replicas, and `APP_ENV=production`.
6. **Production configuration:** Supply `PLATFORM_AUTH_TOKEN` through the `platform-api-auth` Secret key `token`; do not place the token value in the manifest.
7. **Health management:** Use `/healthz` for startup and liveness probes and `/readyz` for readiness. The readiness probe controls whether the pod receives Service traffic.
8. **Resource boundaries:** Set base requests to 100m CPU and 128Mi memory, with limits of 500m CPU and 256Mi memory. The production overlay raises requests to 500m CPU and 256Mi memory, with limits of 1 CPU and 512Mi memory.
9. **Runtime security:** Disable service-account token automounting; run as UID/GID 65532 and non-root; use the RuntimeDefault seccomp profile; disallow privilege escalation; make the root filesystem read-only; and drop all Linux capabilities.

## Consequences

- A single base keeps common workload and service configuration consistent across environments.
- Overlays make environment-specific differences explicit without duplicating the base manifests.
- The internal ClusterIP Service provides stable in-cluster access without exposing the API publicly.
- Startup, readiness, and liveness checks give Kubernetes distinct signals for initialization, traffic eligibility, and process health.
- Resource requests and limits establish declared scheduling and runtime boundaries; they do not guarantee application capacity.
- The security context reduces container privileges, but does not by itself prove the whole cluster or application is secure.
- Production expects the `platform-api-auth` Secret to exist in the `platform-production` namespace before the pod can start successfully.

## Out of Scope

The current manifests do not define or prove Horizontal Pod Autoscaling, PodDisruptionBudget, Ingress, NetworkPolicy, persistent storage, multi-zone placement, or an automated deployment/release process. These must not be described as implemented until corresponding configuration and validation evidence exist.

## Proof

- Base Deployment: `kubernetes/base/deployment.yaml`
- Base Service: `kubernetes/base/service.yaml`
- Base Kustomization: `kubernetes/base/kustomization.yaml`
- Development overlay: `kubernetes/overlays/development/kustomization.yaml`
- Production overlay: `kubernetes/overlays/production/kustomization.yaml`
