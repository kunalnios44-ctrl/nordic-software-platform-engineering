# ADR-0006: Bind Policy Actor Identity to the Authenticated Principal

- **Status:** Proposed
- **Date:** 2026-12-14
- **Decision owners:** Project maintainers
- **Related:** ADR-0003 — Security Model; ADR-0005 — Architecture Style

## Context

The current API protects `POST /v1/policies/evaluate` with bearer authentication and the `platform-admin` role. The authentication middleware places the authenticated `auth.Principal` in the request context.

However, `internal/api/handler.go` currently decodes an `actor` field from the client-supplied JSON body and passes that value directly to `policy.Evaluator`. The handler does not read the principal from the request context when constructing the policy request.

Consequently, a caller with a valid shared bearer token can submit a different actor identifier in the request body. The current role check proves that the configured principal has an allowed role; it does not prove that the body-supplied actor is that principal. This is an identity-binding gap, not a claim that an exploit has been demonstrated against a deployed service.

Relevant source evidence:

- `internal/api/routes.go` applies `AuthAndRoleMiddleware` to the policy-evaluation route.
- `internal/api/middleware.go` stores the authenticated principal in request context under `principalContextKey`.
- `internal/api/handler.go` currently accepts `Actor` in `evaluateRequest` and forwards `req.Actor` to the policy evaluator.
- `internal/api/routes_test.go` verifies authentication is required, but does not verify that the evaluated actor is derived from the authenticated principal.

## Decision

Propose making the authenticated principal the sole source of actor identity for HTTP policy-evaluation requests.

The implementation should:

1. Remove the client-controlled `actor` field from the HTTP request contract.
2. Read the authenticated `auth.Principal` from request context in the handler.
3. Use the principal's ID as `policy.Request.Actor`; never accept a caller-provided actor as an identity assertion.
4. Fail closed if the principal is absent or has an empty ID. Do not fall back to a request-body value.
5. Keep the policy evaluator independent of HTTP and authentication transport details; it should continue receiving an explicit actor string in its existing request type.
6. Update API documentation and tests to reflect the revised request contract.

This change is scoped to the HTTP boundary. It does not introduce a new identity provider, token format, user directory, or authorization model.

## Alternatives Considered

1. **Continue trusting the request-body actor:** Rejected because authentication of the caller does not establish the truth of a separately supplied actor field.
2. **Compare the body actor with the principal ID:** Safer than the current behavior, but retains a redundant client-controlled identity field and creates an unnecessary mismatch case in the public contract.
3. **Pass the complete principal into the policy package:** Rejected because it would couple policy evaluation to the authentication model when the evaluator only needs an actor identifier.
4. **Introduce JWT/OIDC identity immediately:** Deferred. The current repository uses a configured shared bearer token; replacing the identity mechanism is a separate decision with credential lifecycle, issuer, audience, key rotation, and operational implications.

## Consequences

### Positive

- The policy actor is derived from the identity established by authentication middleware.
- A request payload can no longer select an arbitrary actor for evaluation.
- The policy package remains independent of HTTP and authentication implementation details.
- The HTTP contract becomes smaller and has one authoritative source for actor identity.

### Trade-offs

- Existing clients that send an `actor` field will need to update their request payloads.
- Handler tests will need an authenticated principal in context when exercising the protected handler directly.
- The current shared-token authenticator still represents a configured principal rather than independently authenticated end users; this decision does not solve that broader limitation.
- This change alone does not provide token expiry, revocation, per-user identity, or resource-level authorization.

## Implementation and Verification Status

**Not implemented by this ADR.** The current source still accepts the body-supplied actor. This record documents the proposed correction and must not be treated as evidence that the identity-binding gap has already been closed.

After implementation, verification should include:

1. A handler test proving the evaluator receives the principal ID, not a body-supplied actor.
2. A test proving a missing or empty principal fails closed.
3. A route-level test proving unauthenticated requests remain rejected.
4. A route-level test proving a valid authenticated principal is the actor used for evaluation.
5. `gofmt`, `go vet ./...`, `go test -race ./...`, and `go build ./...` through the repository's CI workflow.

The current CI workflow validates Go formatting, static analysis, race-enabled tests, builds, ADR numbering/required sections, and container/Terraform validation. A passing run will prove only the checks that actually execute; it will not by itself establish production identity security.

## Revisit Conditions

Revisit this decision if the API adopts a different authenticated identity model, if policy evaluation requires a distinct service or delegated actor, or if a versioned API contract is introduced. Any such change must preserve an explicit, testable trust boundary between authenticated identity and policy input.
