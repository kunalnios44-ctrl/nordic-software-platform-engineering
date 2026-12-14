-- 0001: Initial persistence schema for policy rules and audit events.
-- This migration is not wired into application startup.

BEGIN;

CREATE TABLE IF NOT EXISTS policy_rules (
    id          text PRIMARY KEY,
    subject     text NOT NULL,
    action      text NOT NULL,
    resource    text NOT NULL,
    effect      text NOT NULL CHECK (effect IN ('allow', 'deny')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS audit_events (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    occurred_at timestamptz NOT NULL,
    actor       text NOT NULL,
    action      text NOT NULL,
    resource    text NOT NULL,
    outcome     text NOT NULL CHECK (outcome IN ('allow', 'deny')),
    request_id  text NOT NULL DEFAULT '',
    detail      text NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS audit_events_occurred_at_idx
    ON audit_events (occurred_at DESC);

CREATE INDEX IF NOT EXISTS audit_events_request_id_idx
    ON audit_events (request_id)
    WHERE request_id <> '';

COMMIT;
