# Platform Threat Model

**Status:** Initial baseline. Review after material changes to trust boundaries, data flows, or deployment topology.

## Scope and assumptions

Covers the Go API and policy components, identity and role checks, audit events, configuration and secrets, container workloads, dependencies, and CI/release path. This is an engineering baseline, not a claim of certification or production deployment.

Assume an attacker may control an unauthenticated client, possess a low-privilege account, submit malformed requests or policy inputs, exploit a vulnerable dependency, or compromise a build credential. Network location alone is not trusted.

## Assets

| Asset | Security objective |
|---|---|
| User and service identities | Prevent impersonation and unauthorized use |
| Policy rules and inputs | Preserve integrity; deny by default |
| Secrets and tokens | Confidentiality, rotation, least privilege |
| Audit records | Integrity and attributable actions |
| Build artifacts and dependencies | Provenance and integrity |
| Runtime configuration | Integrity and safe failure |

## Trust boundaries

1. External client to HTTP handler: untrusted bytes enter parsing and validation.
2. Handler to authentication: credentials must be verified before identity is trusted.
3. Identity to authorization: every sensitive action and resource needs an explicit decision.
4. Application to audit sink: record security decisions without credentials or secret values.
5. CI/build to artifact/runtime: dependencies, tools, credentials, and artifacts cross a supply-chain boundary.

## Threat register

| ID | Threat | Impact | Required controls |
|---|---|---|---|
| T-01 | Credential theft or replay | Impersonation | Secure transport, scoped credentials, rotation, redaction |
| T-02 | Broken object/action authorization | Unauthorized access | Server-side checks on every request; default deny; negative tests |
| T-03 | Policy manipulation or ambiguous matching | Privilege escalation | Reviewed changes, schema validation, deterministic evaluation, tests |
| T-04 | Secret disclosure in logs/config | Credential compromise | Secret manager at deployment, no secret logging, restricted access |
| T-05 | Vulnerable or malicious dependency | Code/data compromise | Dependency review, scanning, pinned versions, reproducible builds |
| T-06 | Unsafe container configuration | Runtime compromise | Non-root, dropped capabilities, read-only filesystem, resource limits |
| T-07 | Audit tampering or gaps | Loss of accountability | Restricted centralized sink, integrity controls, request correlation |
| T-08 | CI credential compromise | Malicious artifact | Least-privilege tokens, protected release permissions, provenance |

## Security requirements

- Authenticate before trusting caller identity; authorize every sensitive action and resource.
- Deny when identity, action, resource, policy data, or evaluation state is absent or invalid.
- Validate inputs at boundaries and bound request size and execution cost.
- Never log passwords, bearer tokens, private keys, or raw secret material.
- Keep runtime and CI credentials scoped and out of source control.
- Build and run containers with least privilege; pin and review base images.
- Record security-relevant allow/deny outcomes with correlation identifiers while minimizing personal data.
- Triage dependency and image findings by severity, exploitability, reachability, and exposure.

## Residual risk and validation

This baseline does not establish that every control is implemented. Mark a control effective only when linked to code, configuration, tests, or an operational procedure. Validate authorization-negative tests, policy tests, container checks, dependency scans, and incident exercises. Revisit after architecture changes and during each security review cycle.

## Review checklist

- [ ] Trust boundaries and data flows match implementation.
- [ ] Assets have owners and access requirements.
- [ ] Threats map to controls, tests, and owners.
- [ ] Residual risks and exceptions are recorded.
- [ ] Review date and changes are captured in version control.
