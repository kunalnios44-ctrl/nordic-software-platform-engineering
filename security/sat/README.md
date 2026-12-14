# Security Assessment Testing (SAT)

## Purpose

Define repeatable security checks for application behavior, authorization boundaries, policy decisions, and deployment configuration. This is a test approach, not a claim that a penetration test or external assessment has occurred.

## Assessment layers

| Layer | Verify | Evidence |
|---|---|---|
| Static review | Validation, error paths, secret handling, unsafe defaults | Review findings and code references |
| Authentication | Missing, malformed, expired, invalid credentials fail closed | Automated negative tests |
| Authorization | Low-privilege roles cannot perform privileged actions | Allow/deny policy tests |
| API security | Request size, parsing, content types, bounded errors | Handler tests |
| Container posture | Non-root, no escalation, read-only root FS, dropped capabilities | Policy evaluation |
| Dependency security | Known vulnerabilities and provenance | Scanner output and triage |
| Operations | Audit coverage, rotation, incident response | Exercise notes and actions |

## Minimum scenarios

1. Unauthenticated protected request is rejected.
2. Low-privilege identity cannot evaluate or modify privileged policy.
3. Unknown role, action, resource, or missing identity is denied.
4. Malformed policy input cannot produce an allow decision.
5. Container configuration violating a hardening control is rejected.
6. Secret-like values do not appear in application or assessment logs.

## Execution and reporting

Run the documented Go checks from the repository root: go test ./..., go vet ./..., and go build ./.... Run OPA tests with a project-selected OPA version once policy fixtures and tool pinning are integrated. Report a check as passed only when its command completed successfully and output or CI evidence is retained.

Each assessment record should include scope, commit SHA, tool/version, command, result, severity, affected component, remediation owner, and retest evidence. Never place credentials or sensitive production data in fixtures.

## Exit criteria

- Critical and high findings are fixed or have an approved, time-bounded exception.
- Negative authorization cases are covered.
- Policy and container checks are reproducible.
- Findings include retest evidence and a recorded disposition.
