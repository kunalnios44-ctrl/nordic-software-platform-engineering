# ADR-0006: Bind Policy Actor to Authenticated Principal

- **Status:** Accepted
- **Date:** 2026-12-14
- **Related:** ADR-0003, ADR-0005

## Context

A request-body actor could be different from the identity authenticated by bearer-token middleware. Trusting that field would let the client choose the identity used for policy evaluation.

## Decision

The HTTP handler must take the actor only from the authenticated principal in request context. The request body contains only action and resource. Missing or invalid principal identity fails closed.

## Consequences

The request contract no longer accepts a caller-selected actor. Clients sending an `actor` field must remove it. The configured shared-token principal still does not represent independently authenticated end users.

## Proof

- Principal context: `internal/api/middleware.go`
- Actor selection and request contract: `internal/api/handler.go`
- Regression test: `TestEvaluatePolicyUsesAuthenticatedPrincipal` in `internal/api/handler_test.go`
