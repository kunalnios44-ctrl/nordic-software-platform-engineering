package security.iam

import rego.v1

# Default deny: only explicit rules grant access.
default allow := false

# Platform administrators may evaluate platform policies.
allow if {
    input.actor.id != ""
    "platform-admin" in input.actor.roles
    input.action == "policy:evaluate"
    input.resource == "platform:policies"
}

# Read-only operators may inspect platform status.
allow if {
    input.actor.id != ""
    "platform-operator" in input.actor.roles
    input.action == "platform:read"
    input.resource == "platform:status"
}
