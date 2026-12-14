package security.container

import rego.v1

# Compliant only when every required hardening control is present.
default compliant := false

compliant if {
    input.security_context.run_as_non_root == true
    input.security_context.privileged == false
    input.security_context.allow_privilege_escalation == false
    input.security_context.read_only_root_filesystem == true
    "ALL" in input.security_context.capabilities_drop
}

deny contains "container must run as non-root" if {
    input.security_context.run_as_non_root != true
}

deny contains "privileged containers are not permitted" if {
    input.security_context.privileged != false
}

deny contains "privilege escalation must be disabled" if {
    input.security_context.allow_privilege_escalation != false
}

deny contains "root filesystem must be read-only" if {
    input.security_context.read_only_root_filesystem != true
}

deny contains "all Linux capabilities must be dropped" if {
    not "ALL" in input.security_context.capabilities_drop
}
