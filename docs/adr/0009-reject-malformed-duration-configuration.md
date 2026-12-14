# ADR-0009: Reject Malformed Duration Configuration at Startup

- **Status:** Proposed
- **Date:** 2026-12-14
- **Decision owners:** Project maintainers
- **Related:** ADR-0001 — Project Scope and Engineering Principles; ADR-0003 — Security Model; ADR-0005 — Architecture Style

## Context

The current configuration loader in `internal/config/config.go` reads four duration-valued environment variables:

- `HTTP_READ_TIMEOUT`
- `HTTP_WRITE_TIMEOUT`
- `SHUTDOWN_TIMEOUT`
- `SECURITY_SCAN_INTERVAL`

The helper `getDurationEnv` currently returns the configured default both when a variable is unset/blank and when a non-empty value cannot be parsed by `time.ParseDuration`. For example, a value such as `HTTP_READ_TIMEOUT=ten-seconds` is silently replaced with the default duration. The caller receives no indication that the supplied configuration was malformed.

The subsequent `Config.Validate` method rejects non-positive durations, but malformed non-empty strings never reach that validation as an error: the parsing helper has already replaced them with defaults. This makes the validation ineffective for detecting syntax errors in explicitly supplied duration settings.

This behavior creates an operational ambiguity. An operator may believe a requested timeout or scan interval is active when the process is actually running with a default. A typo in a production environment variable can therefore change runtime behavior without preventing startup or producing a configuration error. This is a fail-open configuration parsing behavior, even though the current defaults themselves are positive.

The issue is directly visible in the current source. This ADR does not claim that a production incident has occurred or that the service is currently deployed.

## Decision

Make duration configuration parsing explicit and fail fast when a non-empty operator-supplied value is malformed.

1. **Use defaults only for absent or blank values.** If a duration environment variable is unset or contains only whitespace, retain its documented default.
2. **Reject malformed explicit values.** If a non-empty value cannot be parsed by `time.ParseDuration`, return a configuration error from `config.Load`. Do not silently substitute the default.
3. **Identify the setting, not its supplied value.** The error must name the environment variable and wrap or preserve the parse failure for diagnosis, but must not echo arbitrary environment-variable contents. This avoids accidentally exposing values copied into deployment logs.
4. **Keep semantic validation separate.** Successfully parsed durations must still pass `Config.Validate`. Read timeout, write timeout, shutdown timeout, and scan interval must remain strictly greater than zero.
5. **Do not invent undocumented limits.** This change does not introduce new minimum or maximum duration bounds. Any operational upper/lower bound must be justified by server behavior, workload requirements, and an explicit later decision.
6. **Fail startup before serving traffic.** Commands must continue to treat a configuration-load error as a startup failure. They must not partially initialize the server with a mixture of requested and defaulted values.
7. **Keep parsing centralized.** The duration parser remains in `internal/config`; command packages must not independently parse the same environment variables or reapply defaults.

The expected behavior is:

| Environment value | Result |
|---|---|
| Unset | Use the documented default |
| Empty or whitespace-only | Use the documented default |
| Valid positive duration, e.g. `750ms` | Use the parsed duration |
| Malformed non-empty value, e.g. `ten-seconds` | Return a configuration error |
| Valid but zero or negative duration | Reject through configuration validation |

## Alternatives Considered

1. **Keep silently falling back to defaults:** Rejected because it hides operator mistakes and makes the effective runtime configuration differ from the explicitly supplied configuration.
2. **Treat malformed values as zero:** Rejected because it obscures the original parse error and relies on a later validation failure to communicate a syntax problem.
3. **Ignore malformed values only in development:** Rejected for the initial contract because environment-specific parsing behavior makes local and deployed behavior harder to reason about. Defaults already provide a convenient development path when values are omitted.
4. **Introduce arbitrary maximum timeout values now:** Deferred. Appropriate upper bounds depend on endpoint behavior, infrastructure limits, and operational objectives; this ADR addresses parsing correctness, not timeout policy design.
5. **Add a configuration framework dependency:** Rejected because the standard library already provides the required parsing and error-wrapping behavior.

## Consequences

### Positive

- Explicitly malformed duration settings cannot be mistaken for successfully applied configuration.
- Startup errors identify the exact setting that needs correction without echoing its raw value.
- Defaults remain available for omitted settings.
- Syntax parsing and semantic validation have distinct, testable responsibilities.
- All commands using the shared configuration package receive consistent behavior.

### Trade-offs

- A deployment that currently relies on malformed values silently falling back to defaults will fail at startup after implementation; the environment value must be corrected.
- Operators must distinguish an omitted value (default) from an explicitly malformed value (error).
- Configuration tests must isolate environment-variable state to avoid cross-test contamination.

## Implementation and Verification Status

**Not implemented by this ADR.** The current `getDurationEnv` helper still silently returns its fallback when `time.ParseDuration` fails. This ADR records the desired behavior; it does not claim that malformed values are currently rejected.

Implementation must include, at minimum:

1. Refactor duration parsing so it can distinguish an unset/blank variable from a malformed non-empty value and return an error for the latter.
2. Propagate parsing errors through `config.Load` with the relevant environment-variable name and without including the raw value.
3. Preserve the current defaults for unset and whitespace-only values.
4. Preserve `Config.Validate` checks for strictly positive durations.
5. Add table-driven tests for each duration variable covering unset, blank, valid positive, malformed, zero, and negative values.
6. Add a test proving a malformed value for one setting causes `config.Load` to fail rather than silently using the default.
7. Add tests asserting error messages identify the setting but do not contain the supplied malformed value.
8. Ensure tests restore environment variables and do not use parallel execution where shared process environment mutation would race.
9. Run the repository's configured CI checks: formatting, module verification, `go vet ./...`, `go test -race ./...`, `go build ./...`, ADR integrity validation, container builds, and Terraform validation.

A successful CI run will prove only that the configured checks passed for the tested revision. It will not prove that deployed environments use the intended values, that timeout values are operationally optimal, or that external infrastructure honors application-level timeout settings.

## Scope Boundaries

This decision covers parsing and validation of the four existing duration environment variables in `internal/config/config.go`. It does not change their current defaults, introduce new timeout settings, define global duration bounds, alter HTTP server timeout semantics, or change security-worker scheduling behavior.

It does not address other configuration parsing behavior such as listen-address validation, log-level validation, authentication-token lifecycle, or secret management. Those concerns require separate code evidence and decisions.

## Revisit Conditions

Revisit this decision if the service establishes documented environment-specific timeout profiles, workload measurements justify explicit duration bounds, or configuration moves to a typed external configuration source. Any replacement must preserve the distinction between omitted values and malformed explicit values, report actionable errors without leaking raw configuration contents, and fail before the service accepts traffic.
