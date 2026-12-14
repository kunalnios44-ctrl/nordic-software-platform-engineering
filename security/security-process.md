# Security process

## Purpose

This document defines baseline security practices for developing, configuring, reviewing, and operating this repository. It is an operational guide, not a claim of certification or a completed security audit.

## Secrets and configuration

- Never commit API tokens, passwords, private keys, certificates, or production environment files.
- Inject secrets at runtime through the deployment platform's secret-management facility.
- Treat `PLATFORM_AUTH_TOKEN` as a privileged secret. Production configuration requires at least 16 characters.
- Set `APP_ENV` to one of the supported values: `development`, `staging`, or `production`.
- Use valid Go duration values for timeout and scan-interval settings. Malformed values cause configuration loading to fail.

If a secret is exposed, revoke or rotate it promptly, identify affected environments, review relevant access logs, and record the incident and remediation.

## Authentication and authorization

The current API wiring constructs a token authenticator and assigns its configured service principal the `platform-admin` role. Protect the token and restrict distribution to the smallest set of workloads and operators possible.

The API currently initializes the policy evaluator without policy rules. The evaluator therefore denies policy requests until actual rules are supplied. Do not describe policy enforcement as fully configured, and do not add permissive fallback behavior simply to make requests succeed.

## Security-sensitive change review

For security-sensitive changes:

1. Identify affected assets, trust boundaries, and plausible abuse cases.
2. Keep the change narrowly scoped and document material design decisions.
3. Add tests for expected behavior and failure paths.
4. Run the available Go tests and static checks.
5. Review dependency and container-image changes before release.
6. Retain actual CI results and the deployed source revision as evidence.

Never report a command or workflow as passing unless it has actually run and its result has been checked.

## Container security

The root Dockerfile uses a multi-stage build and a distroless runtime image configured to run as the non-root `nonroot` user. Preserve this non-root runtime posture. Review base-image updates, build inputs, and published image digests as part of release review.

## Vulnerability and incident handling

- Triage reported vulnerabilities based on exploitability, exposure, and potential impact.
- Record the affected component, severity rationale, owner, and remediation target.
- Patch or mitigate the issue, add regression coverage where practical, and verify the fix.
- For suspected compromise, contain affected workloads and credentials first. Preserve relevant logs and evidence before rebuilding or deleting resources.
- Communicate material incidents to affected stakeholders through the organization's established process.

## Scope and current limitations

This document records a baseline process. It does not claim that automated vulnerability scanning, scheduled security assessments, a formal vulnerability disclosure program, an incident-response platform, or compliance certification is currently implemented. Update this document when such controls are added and verified.
