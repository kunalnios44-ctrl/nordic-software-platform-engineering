# ADR-0004: CI and Delivery Design

- **Status:** Accepted
- **Date:** 2026-12-13
- **Related:** ADR-0001, ADR-0002, ADR-0003

## Context

The repository needs repeatable checks for code and infrastructure changes. It does not currently have an application deployment target or release process.

## Decision

Use one GitHub Actions workflow for changes to `main`, pull requests targeting `main`, and manual runs. The workflow checks Go formatting, module integrity, vet, race-enabled tests, builds, shell syntax, ADR numbering/sections, and container/Terraform validation.

Do not describe CI as deployment. Add delivery automation only after an artifact, target environment, credentials, health verification, and rollback process are defined.

## Consequences

Changes receive consistent automated checks. A workflow definition is not proof of a passing run; only completed results for the relevant commit count as evidence. Deployment and release publishing remain out of scope.

## Proof

- Workflow: `.github/workflows/pipeline.yml`
- Live results: GitHub Actions runs for the relevant commit
