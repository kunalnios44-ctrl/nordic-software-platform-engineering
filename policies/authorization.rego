package platform.authorization

# Authorization is deny-by-default. Only explicitly listed platform roles
# may evaluate platform policies through the protected API.
default allow := false

allow if {
	input.actor.id != ""
	input.actor.roles[_] == "platform-admin"
	input.action == "policy:evaluate"
	input.resource == "platform:policies"
}
