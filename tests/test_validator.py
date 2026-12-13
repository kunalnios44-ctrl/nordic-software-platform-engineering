import unittest

from nordic_policy_validator import PolicyValidationError, validate_policy_bundle


class ValidatePolicyBundleTests(unittest.TestCase):
    def test_accepts_valid_allow_and_deny_rules(self):
        validate_policy_bundle(
            {
                "rules": [
                    {
                        "id": "allow-report-read",
                        "subject": "report-reader",
                        "action": "read",
                        "resource": "reports",
                        "effect": "allow",
                    },
                    {
                        "id": "deny-secret-write",
                        "action": "write",
                        "resource": "secrets",
                        "effect": "deny",
                    },
                ]
            }
        )

    def test_rejects_non_object_bundle(self):
        with self.assertRaisesRegex(PolicyValidationError, "JSON object"):
            validate_policy_bundle([])

    def test_rejects_missing_rules_array(self):
        with self.assertRaisesRegex(PolicyValidationError, "must be an array"):
            validate_policy_bundle({})

    def test_rejects_missing_required_field(self):
        with self.assertRaisesRegex(PolicyValidationError, r"rules\[0\]\.action"):
            validate_policy_bundle(
                {"rules": [{"id": "r1", "resource": "reports", "effect": "allow"}]}
            )

    def test_rejects_invalid_effect(self):
        with self.assertRaisesRegex(PolicyValidationError, "allow, deny"):
            validate_policy_bundle(
                {
                    "rules": [
                        {
                            "id": "r1",
                            "action": "read",
                            "resource": "reports",
                            "effect": "permit",
                        }
                    ]
                }
            )

    def test_rejects_duplicate_rule_ids(self):
        rule = {
            "id": "same-id",
            "action": "read",
            "resource": "reports",
            "effect": "allow",
        }
        with self.assertRaisesRegex(PolicyValidationError, "duplicates"):
            validate_policy_bundle({"rules": [rule, rule]})

    def test_rejects_unknown_fields(self):
        with self.assertRaisesRegex(PolicyValidationError, "unknown field"):
            validate_policy_bundle(
                {
                    "rules": [
                        {
                            "id": "r1",
                            "action": "read",
                            "resource": "reports",
                            "effect": "allow",
                            "admin": True,
                        }
                    ]
                }
            )


if __name__ == "__main__":
    unittest.main()
