# ADR-0003: Security Model

- **Status:** Accepted
- **Date:** 2026-12-13
- **Related:** ADR-0001, ADR-0005, ADR-0006

## Context

The API accepts authenticated policy requests. Authentication, role checks, input validation, policy decisions, and audit logging have different responsibilities and must not be treated as one control.

## Decision

Use layered security with deny-by-default policy evaluation:

- Authenticate requests with the configured bearer token.
- Enforce the required role on the policy route.
- Derive the policy actor from the authenticated principal.
- Validate request data before evaluation.
- Deny when no policy rule matches.
- Record decisions through structured audit logging.
- Keep secrets out of source and logs.

The current identity mechanism is a shared configured token and principal. It is not an end-user identity provider.

## Consequences

The controls remain small and separable. The shared-token model does not provide per-user credentials, token rotation, or revocation. Audit logging is not a durable or tamper-evident store, and production transport/secret management are not established here.

## Proof

- Authentication and roles: `internal/auth/`, `internal/api/middleware.go`
- Request identity and validation: `internal/api/handler.go`
- Policy default deny: `internal/policy/`
- Audit events: `internal/audit/`
