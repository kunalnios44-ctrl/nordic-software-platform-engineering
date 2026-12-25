# ADR-0009: Reject Invalid Duration Configuration

- **Status:** Accepted
- **Date:** 2026-12-14
- **Related:** ADR-0001, ADR-0003, ADR-0005

## Context

Silently replacing a malformed duration setting with a default can make the running service behave differently from the operator's explicit configuration.

## Decision

Use defaults only when a duration variable is absent or blank. Reject malformed non-empty values during configuration loading. After parsing, reject zero or negative durations.

The affected settings are `HTTP_READ_TIMEOUT`, `HTTP_WRITE_TIMEOUT`, `SHUTDOWN_TIMEOUT`, and `SECURITY_SCAN_INTERVAL`.

## Consequences

Configuration mistakes stop startup with an error that identifies the setting. Operators must correct invalid values instead of unknowingly running with defaults.

## Proof

- Parsing and validation: `internal/config/config.go`
- Malformed, default, valid, and non-positive duration tests: `internal/config/config_test.go`
