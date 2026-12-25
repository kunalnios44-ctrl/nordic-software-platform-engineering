# ADR-0007: Bound and Validate JSON Requests

- **Status:** Accepted
- **Date:** 2026-12-14
- **Related:** ADR-0003, ADR-0006

## Context

Unbounded request bodies, unknown fields, and multiple JSON values make an HTTP contract harder to validate and can consume unnecessary resources.

## Decision

For policy evaluation, limit the body to 16 KiB, reject unknown JSON fields, and require exactly one JSON value. Return HTTP 413 for an oversized body and HTTP 400 for malformed or unexpected input.

## Consequences

The endpoint has a clear, bounded request contract. Clients must send only the documented fields and one JSON object.

## Proof

- Decoder and body limit: `internal/api/handler.go`
- Tests for unknown fields, extra values, malformed input, and oversized bodies: `internal/api/handler_test.go`
