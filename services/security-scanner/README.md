# Security Scanner

## Purpose

The security scanner is intended to inspect explicitly selected repository or build inputs and report reproducible security findings. Each finding must identify the inspected input, detection rule, location and evidence needed for engineering triage.

The scanner must not silently rewrite source files, hide failures as clean results or claim coverage for inputs it did not inspect.

## Existing implementation

The repository currently has helper functions in `internal/security` for:

- Constant-time comparison of non-empty strings.
- Redacting a secret for display.
- Validating identifiers at an API boundary.

These helpers are not a scanner. There is no implemented repository walker, secret-pattern engine, dependency vulnerability analyzer, container scanner, IaC scanner, finding model, suppression workflow or scanner command under this service path.

## Initial scope to define

The first implementation should declare its input scope before detection rules are added. A bounded first milestone can inspect text files under an explicitly supplied workspace path. Dependency, container-image, infrastructure-as-code and live-host analysis are separate capabilities with separate data sources and evidence requirements; a source-file scanner must not imply that it performs them.

## Proposed finding schema

This is a design contract, not an existing Go type.

| Field | Requirement |
|---|---|
| Rule ID | Stable identifier for the detection rule |
| Severity | Enumerated level with documented meaning |
| Path | Workspace-relative path |
| Location | Reproducible line/column when available |
| Summary | Concise description of the condition |
| Evidence | Minimal evidence, with secret values removed |
| Fingerprint | Stable deduplication key that does not expose sensitive content |
| Scanner/rule version | Version used to produce the finding |

## Safe scanning requirements

- Never print or persist discovered secret values.
- Redact evidence before logs, JSON output, CI annotations or artifacts.
- Do not follow symlinks outside the requested workspace.
- Define handling for binary, oversized, generated and ignored files.
- Bound file size, traversal depth and total work.
- Report unreadable or skipped required inputs as incomplete coverage, not as a clean scan.
- Keep rule IDs and severity semantics stable and versioned.
- Make suppressions narrow, reviewable, attributable and preferably time-bounded.
- Treat scanned content as untrusted data; never execute files under inspection.

The current redaction helper alone cannot guarantee safe evidence handling. Detection and redaction need joint tests using representative fixtures.

## CLI and CI contract

A future command must specify its input path, supported file types, deterministic output format, exit codes and incomplete-scan behavior. Findings must be distinguishable from scanner/runtime errors. Baselines and suppressions require schema validation and review history.

CI must fail or report an explicit incomplete result when required files could not be scanned. It must never label a failed scan as clean. Any future network-backed vulnerability data must identify its source and freshness. Network access should not be implicit.

## Verification gate

Before calling this a working scanner, implement positive and negative fixtures for every rule; test redaction in every output path; prove fingerprints do not contain secrets; test symlink boundaries, unreadable and oversized files, deterministic output, exit codes and incomplete-scan reporting.

## Maturity

**Security helper functions exist. The security-scanner service is planned and has no detection engine yet.**

This document defines scope and acceptance criteria. It does not claim scanning capability or security certification.
