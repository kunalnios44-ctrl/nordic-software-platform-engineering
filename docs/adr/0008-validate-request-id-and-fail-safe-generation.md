# ADR-0008: Validate Client-Supplied Request IDs and Fail Safely on Generation Errors

- **Status:** Proposed
- **Date:** 2026-12-14
- **Decision owners:** Project maintainers
- **Related:** ADR-0003 — Security Model; ADR-0005 — Architecture Style; ADR-0007 — Bounded and Strict JSON Request Parsing

## Context

The current `RequestIDMiddleware` in `internal/api/middleware.go` reads the caller-provided `X-Request-ID` header. When the header is non-empty, the middleware copies its value into the response header and request context without validating its length or character set.

The request ID is subsequently available to handlers and is included in policy-evaluation responses and audit events. An arbitrary client-supplied value can therefore enter operational and audit correlation fields. In particular, an unbounded value can increase log/event size, and unexpected characters can make downstream querying or log processing less predictable. A request ID is correlation metadata; it is not authenticated identity and must never be used as an authorization credential.

The existing generator uses eight random bytes and encodes them as 16 lowercase hexadecimal characters. However, if `crypto/rand.Read` fails, `generateRequestID` returns the constant string `req-fallback`. Multiple unrelated requests could then share the same fallback identifier, defeating correlation and making audit trails ambiguous precisely when the secure random source is unavailable.

The current middleware test verifies that an ordinary supplied ID is preserved and that a missing ID produces a 16-character hexadecimal value. It does not cover malformed, oversized, or control-character input, nor random-source failure.

ADR-0003 explicitly records that request ID middleware accepts a caller-provided `X-Request-ID` without validating its format. This ADR addresses that documented gap and the observed constant fallback behavior. It does not claim that either behavior has caused an incident.

## Decision

Adopt a bounded request-ID contract at the HTTP middleware boundary.

1. **Define the accepted client format.** Accept a non-empty `X-Request-ID` only when it is at most 64 ASCII characters and matches `^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`.
2. **Replace invalid or missing values.** If the header is absent, empty, too long, or contains characters outside the accepted format, generate a new server-side request ID. Do not reflect the invalid value into the response, request context, or audit metadata.
3. **Keep generated IDs predictable in shape, not value.** Generate 16 lowercase hexadecimal characters from eight bytes returned by `crypto/rand`. Do not use timestamps, counters, process IDs, or a constant string as a substitute for random bytes.
4. **Fail closed when secure generation fails.** Change request-ID generation to return an error. If `crypto/rand.Read` fails, stop request processing and return HTTP 500 with a stable, non-sensitive error response. Do not invoke the downstream handler and do not install a shared fallback ID.
5. **Use one canonical value per request.** For a valid supplied value or a successfully generated value, set that exact value in the response `X-Request-ID` header and request context. Handlers and audit events must use the context value rather than rereading the raw request header.
6. **Treat IDs only as correlation data.** A syntactically valid client-provided ID remains caller-controlled and may be duplicated. It must not establish identity, permissions, trust, or proof that two events came from the same authenticated principal.
7. **Keep the policy and audit packages transport-independent.** Validation and generation remain in the HTTP middleware. The policy evaluator and audit event model continue to receive a plain request ID string.

The accepted character set intentionally excludes whitespace, control characters, separators such as commas, and non-ASCII bytes. The 64-character maximum bounds caller-controlled correlation metadata while allowing common trace identifiers and readable request references.

## Alternatives Considered

1. **Continue accepting any non-empty header:** Rejected because it leaves caller-controlled, unbounded data in response and audit correlation fields.
2. **Always discard the incoming header and generate a new ID:** Not selected for this initial contract because valid caller-provided IDs can support correlation across a trusted gateway and service boundary. This choice does not make the ID trustworthy or unique.
3. **Silently truncate invalid or oversized values:** Rejected because truncation can create collisions and makes the identifier observed by the caller differ from the identifier supplied.
4. **Use a constant fallback when randomness fails:** Rejected because unrelated requests would share an identifier and audit correlation would become ambiguous.
5. **Use a timestamp or sequential counter as a fallback:** Rejected because it introduces predictable identifiers and additional concurrency/state semantics without solving the secure-randomness failure.
6. **Adopt distributed tracing infrastructure now:** Deferred. A full trace context model, propagation rules, sampling, and trace backend are separate capabilities and are not required to validate the existing single request-ID header.

## Consequences

### Positive

- Caller-controlled request IDs have a documented size and character bound.
- Invalid values cannot be reflected into response headers, context, or audit events.
- Random-source failure no longer causes unrelated requests to share a constant identifier.
- The request-ID value used by the handler, response, and audit event remains consistent.
- Tests can exercise the behavior deterministically without introducing a third-party dependency.

### Trade-offs

- Clients sending values outside the accepted format will receive a newly generated ID rather than their supplied value.
- A client-provided ID that passes validation can still be duplicated or deliberately chosen; format validation is not authentication or uniqueness enforcement.
- If secure random generation fails, the request receives HTTP 500 instead of continuing with degraded correlation.
- Gateways that generate request IDs must follow the documented format if they expect the application to preserve those IDs.

## Implementation and Verification Status

**Not implemented by this ADR.** The currently reviewed middleware still accepts any non-empty `X-Request-ID` and the generator still returns the constant `req-fallback` when random-byte generation fails. This record does not claim that validation or fail-safe generation is already active.

Implementation must include, at minimum:

1. Unit tests accepting valid boundary values, including a one-character ID and a 64-character ID.
2. Tests replacing an empty, 65-character, whitespace-containing, control-character, non-ASCII, or otherwise malformed value with a generated ID.
3. Tests proving the invalid supplied value is not present in the response header or request context.
4. Tests proving the response header and request-context ID are identical for both accepted and generated values.
5. A deterministic test for random-source failure proving HTTP 500 is returned and the downstream handler is not called. The random source should be injectable through a narrow internal seam or equivalent testable design, without adding a public dependency solely for testing.
6. Tests proving valid client-supplied IDs remain correlation metadata and are not used as authenticated identity or authorization input.
7. Updated package comments or API/operations documentation describing the accepted format and the fact that client-supplied IDs are not trusted identities.
8. CI verification through the existing `.github/workflows/pipeline.yml`: Go formatting, `go mod verify`, `go vet ./...`, `go test -race ./...`, `go build ./...`, ADR integrity validation, container builds, and Terraform validation.

A passing CI run will establish only that the configured checks completed for the tested revision. It will not prove end-to-end trace propagation, uniqueness across distributed systems, log retention, or tamper-evident audit storage.

## Scope Boundaries

This decision does not introduce W3C Trace Context, OpenTelemetry, distributed tracing, a trace backend, request authentication changes, rate limiting, or a durable audit store. It does not make client-provided request IDs secret, unique, or trustworthy.

The middleware remains responsible only for assigning a bounded correlation value to an HTTP request. Any future distributed tracing design must define its own propagation and trust rules rather than assuming that a validated request ID is a trace identity.

## Revisit Conditions

Revisit this decision if the API adopts a standard distributed tracing context, if a trusted ingress proxy becomes the authoritative request-ID issuer, or if operational evidence requires a different maximum length or character set. Any change must preserve bounded metadata, one canonical value per request, and fail-safe behavior when secure ID generation is unavailable.
