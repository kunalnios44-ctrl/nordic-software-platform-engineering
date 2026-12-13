# ADR-0003: Security Model

- **Status:** Accepted
- **Date:** 2026-12-13
- **Decision owners:** Project maintainers
- **Related:** ADR-0001 — Project Scope and Engineering Principles; ADR-0005 — Architecture Style

## Context

The repository currently contains an initial Go security foundation. The reviewed implementation includes bearer-token authentication, role checks, HTTP middleware, policy evaluation, identifier validation, secret-redaction helpers, configuration validation, and structured audit-event logging.

These components are library-level implementation, not proof of a fully secured running service. The repository does not yet have a verified executable service entry point or complete route wiring. This ADR therefore distinguishes implemented behavior from security controls that remain future work.

Security decisions must be grounded in the current code and must fail safely where identity or policy cannot be established.

## Decision

Adopt a layered, deny-by-default security model for the application. Security responsibilities remain separated into authentication, authorization, policy evaluation, input validation, configuration and secret handling, and audit recording.

### 1. Authentication

**Current implementation**

- `internal/auth/authentication.go` provides `TokenAuthenticator` and `AuthenticateBearer`.
- Authentication accepts a Bearer authorization header and compares the supplied token with the configured token using constant-time comparison.
- An empty configured token, missing Bearer prefix, empty supplied token, or mismatch returns the unauthorized error.
- A configured default `Principal` is returned after successful token comparison. Its roles are defensively copied.
- `internal/config/config.go` reads `PLATFORM_AUTH_TOKEN`; production configuration rejects tokens shorter than 16 characters.

**Current limitations**

- This is a single configured shared-token mechanism, not per-user credential management.
- The implementation does not validate JWTs, OAuth2, or OIDC identities and claims.
- Token expiry, rotation, revocation, and multiple independently managed credentials are not implemented.
- No verified server entry point currently demonstrates that every protected route uses this authenticator.

### 2. Authorization

**Current implementation**

- `internal/auth/authorization.go` provides role-based authorization through `AuthorizeRole`.
- A principal without an ID is unauthorized. A principal without a matching allowed role is forbidden.
- Role matching is case-insensitive.
- `internal/api/middleware.go` provides `AuthAndRoleMiddleware`, which authenticates a request, optionally checks the configured allowed roles, and places the principal in request context.

**Current limitations**

- Role authorization is coarse-grained; a resource-ownership or attribute-based authorization model is not implemented.
- The middleware's route coverage cannot be established until application routes are wired in a runnable server.
- The policy evaluation handler currently reads the policy actor from its request payload. It does not derive or enforce that actor from the authenticated principal in request context. This identity-binding gap must be resolved before treating the endpoint as safe for a real deployment.

### 3. Policy enforcement

**Current implementation**

- `internal/policy/evaluator.go` evaluates subject, action, and resource fields against configured rules.
- The evaluator returns the first matching rule's effect.
- If no rule matches, the decision is deny.
- Policy decisions can be recorded through the audit logger when one is supplied.

**Current limitations**

- The evaluator is an in-process component; a complete policy administration, persistence, distribution, or change-approval mechanism is not implemented.
- Rule ordering is significant because evaluation stops at the first match.
- Policy evaluation must not be treated as an authorization boundary until trusted actor identity is bound to the authenticated principal and all relevant routes enforce the result.

### 4. Input validation and request handling

**Current implementation**

- `internal/security/validation.go` validates identifiers for non-empty values, maximum length, and an allowed character set.
- The policy evaluation handler applies identifier validation to actor, action, and resource fields.
- Invalid JSON and invalid identifiers are rejected by the handler.

**Current limitations**

- These helpers do not constitute comprehensive request-schema validation, rate limiting, or abuse protection.
- Request body size limits and a complete HTTP hardening policy have not been verified.
- Request ID middleware accepts a caller-provided `X-Request-ID` without validating its format.

### 5. Secrets and configuration

**Current implementation**

- The authentication token is read from the `PLATFORM_AUTH_TOKEN` environment variable rather than being hard-coded in the reviewed source.
- Production configuration requires a token of at least 16 characters.
- `internal/security/secrets.go` provides constant-time string comparison and a secret-redaction helper.

**Current limitations**

- A dedicated secret manager, encrypted secret storage, automated rotation, and secret delivery integration are not implemented.
- Redaction helpers do not prove that every logging path or error path is free of secret exposure.
- TLS termination and transport encryption are not configured or verified by the reviewed application code.

### 6. Audit and security-relevant events

**Current implementation**

- `internal/audit/logger.go` emits structured audit events through Go's `slog` logger.
- Policy evaluation records allow and deny outcomes when an audit logger is configured.
- Events can include actor, action, resource, outcome, request ID, timestamp, and decision detail.

**Current limitations**

- The current logger does not provide a durable audit store, tamper-evident records, retention enforcement, or remote log delivery.
- Audit delivery and completeness have not been verified in a running service.
- Sensitive credentials and token values must never be included in audit events.

### 7. Failure behavior

- Missing or invalid credentials must be rejected.
- Missing identity must not be treated as an authenticated principal.
- A role mismatch must be rejected.
- A policy request with no matching rule must be denied.
- Invalid request data must be rejected before policy evaluation.
- Security controls must not silently turn an unavailable or invalid security configuration into an allow decision.

## Security boundaries and deployment assumptions

- Authentication establishes the principal represented by the configured token authenticator; it does not by itself authorize every operation.
- Role middleware and policy evaluation are distinct controls and must be composed deliberately at protected route boundaries.
- Application handlers must not trust caller-supplied identity fields as proof of authenticated identity.
- Secrets must not be committed to source control or written to logs.
- A production deployment must provide an explicitly configured secure transport boundary, protected secret delivery, and operational logging controls. These are requirements, not claims about current implementation.

## Consequences

### Positive

- Security responsibilities have explicit package boundaries.
- Authentication failures, role failures, and policy denials have distinct behavior.
- Policy evaluation defaults to deny when no rule matches.
- Current capabilities and known gaps are documented without overstating deployment readiness.

### Trade-offs

- A shared static token is suitable only as an initial foundation and has limited identity and lifecycle capabilities.
- Route-level security requires deliberate wiring and integration tests.
- Stronger identity, secret-management, transport, and audit guarantees will require additional implementation and operational dependencies.

## Verification requirements

Before claiming a secured runnable service, implementation and verification must demonstrate at least:

1. Every protected route requires authentication.
2. Authenticated identity is bound to the actor used for authorization and policy evaluation; request payloads cannot impersonate another actor.
3. Role checks are applied to the intended routes and reject unauthorized roles.
4. Policy evaluation denies unmatched requests and has tested rule-order semantics.
5. Invalid credentials, malformed requests, and invalid security configuration fail closed.
6. Secrets are not exposed through responses, logs, or audit events.
7. HTTP server configuration provides bounded timeouts and a documented secure transport boundary.
8. Security behavior is covered by unit and HTTP integration tests.

Passing existing unit tests or CI jobs proves only the checks that actually execute. It does not establish that the listed future requirements are implemented or that the service is production-ready.

## Revisit conditions

Revisit this decision when the application introduces a real identity provider, multiple users or services, externally managed policies, a durable audit backend, or a production deployment boundary. Any such change must be supported by implementation, tests, and updated documentation.
