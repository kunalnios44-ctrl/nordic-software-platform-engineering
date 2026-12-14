# ADR-0007: Enforce Bounded and Strict JSON Request Parsing

- **Status:** Proposed
- **Date:** 2026-12-14
- **Decision owners:** Project maintainers
- **Related:** ADR-0003 — Security Model; ADR-0004 — Continuous Integration and Delivery Design; ADR-0006 — Bind Policy Actor Identity to the Authenticated Principal

## Context

The current policy-evaluation endpoint accepts a JSON request body in `internal/api/handler.go`. The handler decodes directly from `r.Body` with `json.NewDecoder(r.Body).Decode(&req)`.

The reviewed implementation does not currently:

- impose an application-level maximum request-body size before decoding;
- reject unknown JSON object fields, because the decoder does not enable `DisallowUnknownFields`;
- verify that the body contains exactly one JSON value, because it does not perform a second decode and require end-of-file;
- explicitly distinguish a request that exceeds a configured body limit from other malformed JSON.

The OpenAPI schema for `PolicyEvaluationRequest` declares `additionalProperties: false`, but the Go handler does not currently enforce that part of the contract. A schema declaration is not runtime enforcement.

The existing identifier validators constrain decoded identifier values, but they do not bound the number of bytes read from the HTTP request body. ADR-0003 already records request-body size limits and broader HTTP hardening as unverified. This ADR narrows that gap to deterministic JSON body parsing at the policy API boundary.

The endpoint currently has a small request shape consisting of identifiers with documented maximum lengths. A 16 KiB body limit leaves ample room for the current contract and modest compatible extensions while preventing an arbitrarily large body from being consumed by this handler. The limit is an API contract decision, not a claim derived from a measured production traffic profile.

## Decision

Adopt bounded, strict, single-document JSON decoding for the policy-evaluation HTTP endpoint.

The handler implementation should:

1. **Bound bytes before decoding.** Wrap the request body with `http.MaxBytesReader` using a documented limit of 16 KiB (16,384 bytes). The limit applies to the bytes read by the handler, not to the decoded object size.
2. **Reject oversized requests explicitly.** Detect `*http.MaxBytesError` and return HTTP `413 Payload Too Large`. Do not continue decoding a truncated body or pass partial input to policy evaluation.
3. **Reject unknown fields.** Use `json.Decoder.DisallowUnknownFields()` so the runtime contract matches the OpenAPI schema's `additionalProperties: false` declaration.
4. **Require exactly one JSON document.** Decode the expected request object once, then attempt a second decode. Accept only `io.EOF`; reject a second JSON value or any trailing non-whitespace data with HTTP `400 Bad Request`.
5. **Keep existing semantic validation.** Continue validating each supported identifier after successful decoding. Syntax and shape validation must complete before the policy evaluator is called.
6. **Keep failure responses bounded and non-sensitive.** Return a stable client error without echoing the submitted body, credentials, or parser internals. Do not log raw request bodies as part of error handling.
7. **Keep the policy package transport-independent.** Body limits and JSON decoding belong at the HTTP boundary; the evaluator continues to receive a typed policy request.

The request schema must remain aligned across the Go request type, OpenAPI document, and handler tests. When ADR-0006 changes the actor source, this ADR's strict-decoding rules apply to the resulting request schema; this ADR does not reintroduce a client-controlled actor field.

## Alternatives Considered

1. **Keep the current decoder behavior:** Rejected because the handler would continue accepting unknown fields and multiple JSON values, and would have no explicit application-level body limit.
2. **Rely only on identifier length validation:** Rejected because field validation happens after bytes have already been read and decoded; it does not bound the incoming body.
3. **Rely only on the OpenAPI schema:** Rejected because clients and documentation tools do not enforce the server's runtime behavior.
4. **Apply a very small limit such as 1 KiB:** Rejected for the initial contract because it leaves less room for harmless request metadata and future compatible fields without a demonstrated operational need.
5. **Apply a large generic upload limit:** Rejected because this endpoint accepts a small structured decision request, not file or bulk data. A separate upload endpoint would require its own explicit limit and processing model.

## Consequences

### Positive

- The handler has a deterministic upper bound on request-body bytes it will read.
- Runtime JSON parsing enforces the same unknown-field policy declared by the OpenAPI schema.
- Concatenated JSON documents and trailing garbage cannot be silently ignored.
- Oversized requests receive a distinct HTTP status and are rejected before policy evaluation.
- Tests can verify the HTTP boundary without adding a third-party dependency or coupling the policy evaluator to HTTP.

### Trade-offs

- Clients sending undocumented fields or multiple JSON values will receive HTTP 400 instead of having those inputs silently tolerated.
- Clients exceeding 16 KiB will receive HTTP 413 and must reduce the request or use a separately designed bulk interface.
- The limit may need revision if a future, justified request contract grows; changing it must update tests and API documentation together.
- Strict decoding can expose previously hidden client/server contract drift, so clients and OpenAPI examples must be kept in sync.

## Implementation and Verification Status

**Not implemented by this ADR.** The reviewed handler still uses the current direct JSON decoder. This decision record does not claim that oversized bodies, unknown fields, or trailing JSON are already rejected.

Implementation must include, at minimum:

1. A test proving a request larger than 16 KiB receives HTTP 413.
2. A test proving an unknown JSON field receives HTTP 400.
3. A test proving a second JSON value or trailing non-whitespace data receives HTTP 400.
4. A test proving a valid single JSON object with permitted whitespace is accepted and reaches normal semantic validation.
5. Tests proving malformed JSON and invalid identifiers remain rejected.
6. A test or assertion proving rejected input does not invoke policy evaluation.
7. An OpenAPI update documenting the 413 response and the enforced request contract.
8. CI verification through the existing `.github/workflows/pipeline.yml`: Go formatting, `go mod verify`, `go vet ./...`, `go test -race ./...`, `go build ./...`, ADR integrity validation, container builds, and Terraform validation.

A passing CI run will establish only that the configured checks completed successfully for the tested revision. It will not establish protection against every form of HTTP abuse, denial of service, or infrastructure-level resource exhaustion.

## Scope Boundaries

This decision does not introduce request rate limiting, connection limits, authentication changes, a general-purpose upload mechanism, streaming JSON, schema-generation tooling, or a new dependency. Those concerns require separate evidence and decisions rather than being implied by strict decoding.

The 16 KiB handler limit also does not replace reverse-proxy, load-balancer, or server-level connection and timeout controls. Those controls must be configured and verified at their actual deployment boundary.

## Revisit Conditions

Revisit the limit if measured request requirements demonstrate that 16 KiB is insufficient, if the endpoint gains a documented bulk-data use case, or if the API adopts a different serialization contract. Any change must preserve bounded reads, strict schema enforcement, and unambiguous single-document parsing.
