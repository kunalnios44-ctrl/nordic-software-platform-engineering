# ADR-0008: Validate Request IDs and Fail Safely

- **Status:** Accepted
- **Date:** 2026-12-14
- **Related:** ADR-0003, ADR-0005, ADR-0007

## Context

Client-supplied request IDs are copied into response and request context for correlation. Unbounded or malformed values should not flow into operational metadata. A constant fallback ID would also make unrelated requests indistinguishable if secure randomness failed.

## Decision

Accept only IDs matching `^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`. Generate a 16-character lowercase hexadecimal ID from cryptographic randomness when the header is missing or invalid. If generation fails, return HTTP 500 and do not call the next handler.

## Consequences

Request IDs have a bounded format and one canonical value per request. If the secure random source is unavailable, the request fails rather than receiving a shared fallback ID.

## Proof

- Middleware and generator: `internal/api/middleware.go`
- Middleware tests: `internal/api/middleware_test.go`
