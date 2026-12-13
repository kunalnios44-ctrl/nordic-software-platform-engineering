package policy

import (
	"fmt"
	"strings"
)

type Effect string

const (
	EffectAllow Effect = "allow"
	EffectDeny  Effect = "deny"
)

type Rule struct {
	ID       string
	Subject  string
	Action   string
	Resource string
	Effect   Effect
}

func (r Rule) Validate() error {
	if strings.TrimSpace(r.ID) == "" {
		return fmt.Errorf("policy rule ID must not be empty")
	}
	if strings.TrimSpace(r.Action) == "" {
		return fmt.Errorf("policy rule %s action must not be empty", r.ID)
	}
	if strings.TrimSpace(r.Resource) == "" {
		return fmt.Errorf("policy rule %s resource must not be empty", r.ID)
	}
	if r.Effect != EffectAllow && r.Effect != EffectDeny {
		return fmt.Errorf("policy rule %s has invalid effect %q", r.ID, r.Effect)
	}
	return nil
}
