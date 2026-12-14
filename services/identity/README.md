# Identity Service

## Purpose

Identity establishes the caller's authenticated identity. It answers **who is calling**, not whether that caller may perform a business operation. Authorization decisions belong to the policy-engine boundary.

This document records the intended service boundary and the code currently available in the repository. It does not claim that a standalone identity service is implemented or deployed.

## Existing implementation

Shared primitives currently live in `internal/auth`:

- `TokenAuthenticator` validates a configured bearer token with a constant-time comparison.
- A successful match returns a configured `Principal` containing an ID and roles.
- `AuthorizeRole` checks the principal against explicitly allowed roles.
- Principal role slices are copied to avoid callers mutating the authenticator's stored slice.

This is a static shared-token mechanism. It is not an identity provider, user directory, OAuth 2.0 / OpenID Connect implementation, or production identity platform.

## Responsibility boundary

The identity component is responsible for:

1. Verifying credentials at a defined trust boundary.
2. Producing a stable subject identifier and trusted claims.
3. Defining credential expiry, issuer, audience, rotation and revocation when token formats require them.
4. Returning safe authentication outcomes and emitting credential-free audit events.
5. Providing a narrow principal contract to API middleware and application services.

It must not trust identity or role claims supplied directly by an unauthenticated request body. Downstream services must not independently parse raw bearer tokens.

## Current principal contract

| Field | Current meaning |
|---|---|
| `Principal.ID` | Subject identifier |
| `Principal.Roles` | Roles attached to the configured principal |

Before this becomes a network contract, claim provenance, normalization, maximum sizes, duplicate handling and compatibility rules must be specified.

## Security requirements

- Fail closed when authentication configuration is absent or invalid.
- Never log credentials, authorization headers, access tokens or signing keys.
- Reject malformed, expired, incorrectly scoped or unverifiable credentials.
- Define issuer, audience, expiry, rotation and revocation before adopting signed tokens.
- Use TLS for network transport and a deployment secret mechanism for credentials.
- Keep external errors generic while preserving safe internal diagnostics.
- Bound header and request sizes.
- Test malformed headers, empty credentials, role-slice isolation, concurrent use and secret non-disclosure.

The current static-token primitive has no expiry, issuer/audience validation, revocation, key rotation, user lifecycle or external identity-provider integration. These are known gaps, not completed features.

## Integration and lifecycle

The API boundary should authenticate once and pass a verified principal through a typed request context or explicit interface. A future executable must define configuration, dependency wiring, health/readiness behavior, graceful shutdown and transport security. No dedicated identity executable is currently present.

## Verification gate

A service implementation is not complete until it has unit tests for credential parsing and rejection paths, HTTP middleware tests, production configuration tests, checks for secret leakage, and reproducible build/test evidence in the repository's single CI workflow.

## Maturity

**Shared authentication primitives exist. A dedicated identity service is planned.**

This document describes the boundary and outstanding engineering work; it is not a deployment or production-readiness claim.
