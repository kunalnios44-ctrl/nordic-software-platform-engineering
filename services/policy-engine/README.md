# Policy Engine

## Purpose

The policy engine evaluates whether a verified principal may perform an action on a resource. It answers **is this action allowed?** It does not authenticate credentials or establish caller identity.

The decision point must be deterministic, fail closed, auditable and explicit about rule conflicts.

## Existing implementation

An in-process evaluator currently lives in `internal/policy`:

- `Rule` contains an ID, subject, action, resource and allow/deny effect.
- `Rule.Validate` checks the required ID, action and resource fields and accepts only the declared effects.
- `Evaluator.Evaluate` matches subject, action and resource. Matching is case-insensitive; the literal `*` matches any non-empty value.
- No matching rule produces a deny decision.
- An optional audit logger receives the decision and request context.

### Known semantic constraints

- Rules are evaluated in slice order; the **first matching rule wins**.
- The evaluator constructor copies the rule slice but does not validate the entire policy set.
- A later deny rule does not override an earlier matching allow rule.
- Matching supports exact values and a single whole-field wildcard, not a general policy expression language.
- There is no policy persistence, versioning, distribution, reload protocol or standalone service executable.

Callers must not assume deny-overrides behavior or describe this implementation as a complete RBAC, ABAC, Rego or Cedar engine.

## Decision contract

| Request field | Meaning |
|---|---|
| `Actor` | Subject identifier from the trusted application boundary |
| `Action` | Requested operation |
| `Resource` | Target resource identifier |
| `RequestID` | Correlation identifier for audit |

| Decision field | Meaning |
|---|---|
| `Allowed` | Whether the request is permitted |
| `MatchedID` | ID of the first matching rule, if any |
| `Reason` | Human-readable decision explanation |

The actor must originate from an authenticated principal. The current HTTP handler accepts an actor value in its JSON request; integration must bind the decision to trusted identity rather than trusting that client-controlled field.

## Decisions required before expansion

The following semantics must be selected, documented and tested before the engine grows:

1. Conflict algorithm: first-match, deny-overrides or another explicit strategy.
2. Stable ordering and policy activation behavior.
3. Fail-closed behavior for missing, invalid or unavailable policy.
4. Exact wildcard scope; partial wildcard behavior should not be implicit.
5. Subject, action and resource normalization.
6. Whole-policy validation and atomic activation.
7. Policy version identifiers attached to decisions.
8. Audit schema, retention ownership and sensitive-data exclusions.

Until those decisions are made, current first-match behavior remains the contract.

## Security and reliability

- Reject invalid policy sets before activation.
- Keep active policy state immutable or safely synchronized.
- Bound policy size, rule count and identifier lengths.
- Make evaluation deterministic and table-test allow, deny and no-match paths.
- Record request ID, policy version, matched rule and outcome when available.
- Do not place credentials or unnecessary personal data in audit events.
- Choose and test what happens when audit recording fails; silent loss must not be accidental.

## Integration

The API/application layer supplies a verified principal and normalized request attributes. The engine returns a decision; it does not authenticate the network caller.

A future transport adapter requires a versioned schema and compatibility policy. Existing in-process Go structs are not yet a stable external API.

## Verification gate

Tests must cover rule validation, allow/deny behavior, no-match default deny, multiple matches and conflict semantics, wildcard boundaries, normalization, invalid policy activation, audit content and concurrency. If policy reload is introduced, tests must prove readers never observe a partially activated policy.

## Maturity

**An in-process first-match evaluator and rule validator exist. A standalone policy-engine service is planned.**

This README records observed behavior and unresolved design choices; it does not claim a complete policy platform.
