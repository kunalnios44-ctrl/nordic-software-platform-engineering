"""Command-line interface for validating policy bundle JSON files."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

from .validator import PolicyValidationError, validate_policy_bundle


def main() -> int:
    parser = argparse.ArgumentParser(description="Validate a Nordic platform policy bundle.")
    parser.add_argument("file", type=Path, help="Path to a JSON policy bundle")
    args = parser.parse_args()

    try:
        with args.file.open(encoding="utf-8") as policy_file:
            document = json.load(policy_file)
        validate_policy_bundle(document)
    except (OSError, json.JSONDecodeError, PolicyValidationError) as exc:
        print(f"Policy validation failed: {exc}", file=sys.stderr)
        return 1

    print(f"Policy bundle is valid: {args.file}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
