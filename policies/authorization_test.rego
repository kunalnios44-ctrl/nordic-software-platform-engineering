package platform.authorization

test_platform_admin_can_evaluate_policies if {
	allow with input as {
		"actor": {
			"id": "service-account-platform-admin",
			"roles": ["platform-admin"],
		},
		"action": "policy:evaluate",
		"resource": "platform:policies",
	}
}

test_regular_user_cannot_evaluate_policies if {
	not allow with input as {
		"actor": {
			"id": "user-123",
			"roles": ["platform-viewer"],
		},
		"action": "policy:evaluate",
		"resource": "platform:policies",
	}
}

test_wrong_action_is_denied if {
	not allow with input as {
		"actor": {
			"id": "service-account-platform-admin",
			"roles": ["platform-admin"],
		},
		"action": "policy:delete",
		"resource": "platform:policies",
	}
}
