package policy

import (
	"strings"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/audit"
)

type Request struct {
	Actor     string
	Action    string
	Resource  string
	RequestID string
}

type Decision struct {
	Allowed   bool
	MatchedID string
	Reason    string
}

type Evaluator struct {
	rules []Rule
	audit *audit.Logger
}

func NewEvaluator(rules []Rule, auditLog *audit.Logger) *Evaluator {
	copied := make([]Rule, len(rules))
	copy(copied, rules)
	return &Evaluator{
		rules: copied,
		audit: auditLog,
	}
}

func (e *Evaluator) Evaluate(req Request) Decision {
	for _, r := range e.rules {
		if matchesField(r.Subject, req.Actor) &&
			matchesField(r.Action, req.Action) &&
			matchesField(r.Resource, req.Resource) {
			allowed := r.Effect == EffectAllow
			decision := Decision{
				Allowed:   allowed,
				MatchedID: r.ID,
				Reason:    "matched rule " + r.ID,
			}
			e.recordAudit(req, decision)
			return decision
		}
	}

	decision := Decision{
		Allowed:   false,
		MatchedID: "",
		Reason:    "default deny: no matching rule",
	}
	e.recordAudit(req, decision)
	return decision
}

func (e *Evaluator) recordAudit(req Request, d Decision) {
	if e.audit == nil {
		return
	}
	outcome := "deny"
	if d.Allowed {
		outcome = "allow"
	}
	e.audit.Record(audit.Event{
		Actor:     req.Actor,
		Action:    req.Action,
		Resource:  req.Resource,
		Outcome:   outcome,
		RequestID: req.RequestID,
		Detail:    d.Reason,
	})
}

func matchesField(pattern, actual string) bool {
	p := strings.TrimSpace(pattern)
	a := strings.TrimSpace(actual)
	if p == "" || a == "" {
		return false
	}
	return p == "*" || strings.EqualFold(p, a)
}
