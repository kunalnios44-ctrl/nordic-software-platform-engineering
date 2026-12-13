"""Validate policy bundles against the Go policy engine's rule contract."""

from __future__ import annotations

from collections.abc import Mapping
from typing import Any


class PolicyValidationError(ValueError):
    """Raised when a policy bundle does not satisfy the policy contract."""


_REQUIRED_FIELDS = ("id", "action", "resource", "effect")
_ALLOWED_FIELDS = frozenset({"id", "subject", "action", "resource", "effect"})
_ALLOWED_EFFECTS = frozenset({"allow", "deny"})


def validate_policy_bundle(document: Any) -> None:
    """Validate a decoded JSON policy bundle; return None when valid.

    The accepted shape is {"rules": [{"id", "subject", "action",
    "resource", "effect"}]}. Subject is optional to match the Go Rule
    validator; empty subject values will not match a request at evaluation time.
    """
    if not isinstance(document, Mapping):
        raise PolicyValidationError("policy bundle must be a JSON object")

    rules = document.get("rules")
    if not isinstance(rules, list):
        raise PolicyValidationError("policy bundle field 'rules' must be an array")

    seen_ids: set[str] = set()
    for index, rule in enumerate(rules):
        prefix = f"rules[{index}]"
        if not isinstance(rule, Mapping):
            raise PolicyValidationError(f"{prefix} must be an object")

        unknown = set(rule) - _ALLOWED_FIELDS
        if unknown:
            names = ", ".join(sorted(str(name) for name in unknown))
            raise PolicyValidationError(f"{prefix} contains unknown field(s): {names}")

        for field in _REQUIRED_FIELDS:
            value = rule.get(field)
            if not isinstance(value, str) or not value.strip():
                raise PolicyValidationError(f"{prefix}.{field} must be a non-empty string")

        subject = rule.get("subject", "")
        if not isinstance(subject, str):
            raise PolicyValidationError(f"{prefix}.subject must be a string when provided")

        rule_id = rule["id"].strip()
        if rule_id in seen_ids:
            raise PolicyValidationError(f"{prefix}.id duplicates policy rule ID {rule_id!r}")
        seen_ids.add(rule_id)

        effect = rule["effect"].strip()
        if effect not in _ALLOWED_EFFECTS:
            raise PolicyValidationError(
                f"{prefix}.effect must be one of: allow, deny"
            )
