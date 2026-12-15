// Package engine decides whether a piece of data may be used for a purpose.
//
// It is deliberately pure: no HTTP, no database. Everything it needs comes in
// as arguments, which makes it easy to test and to benchmark.
package engine

import (
	"errors"
	"fmt"
)

type Effect string

const (
	EffectAllow          Effect = "allow"
	EffectDeny           Effect = "deny"
	EffectRequireConsent Effect = "require_consent"
)

// Wildcard in a rule field matches any request value.
const Wildcard = "*"

// Rule is one policy statement, e.g. "in the EU, advertising requires consent".
type Rule struct {
	ID           string `json:"id"`
	Region       string `json:"region"`
	DataCategory string `json:"data_category"`
	Purpose      string `json:"purpose"`
	Effect       Effect `json:"effect"`
	Priority     int    `json:"priority"`
}

// Request asks: may we use this user's data of this category for this purpose?
type Request struct {
	UserID       string `json:"user_id"`
	Region       string `json:"region"`
	DataCategory string `json:"data_category"`
	Purpose      string `json:"purpose"`
}

func (r Request) Validate() error {
	switch {
	case r.UserID == "":
		return errors.New("user_id is required")
	case r.Region == "":
		return errors.New("region is required")
	case r.DataCategory == "":
		return errors.New("data_category is required")
	case r.Purpose == "":
		return errors.New("purpose is required")
	}
	return nil
}

// TraceStep records what happened to one rule. The trace is what makes a
// decision explainable, so keep it honest.
type TraceStep struct {
	RuleID  string `json:"rule_id,omitempty"`
	Matched bool   `json:"matched"`
	Note    string `json:"note"`
}

type Decision struct {
	Allowed bool        `json:"allowed"`
	Reason  string      `json:"reason"`
	Trace   []TraceStep `json:"trace"`
}

// ConsentLookup reports a user's recorded consent for a purpose.
// found=false means the user was never asked (or nothing is on record).
type ConsentLookup interface {
	Consent(userID, purpose string) (granted, found bool)
}

func field(ruleVal, reqVal string) bool {
	return ruleVal == Wildcard || ruleVal == reqVal
}

func (r *Rule) matches(req Request) bool {
	return field(r.Region, req.Region) &&
		field(r.DataCategory, req.DataCategory) &&
		field(r.Purpose, req.Purpose)
}

// beats reports whether candidate should replace the current winner:
// higher priority wins; on a tie, deny wins (the safe choice).
func beats(candidate, winner *Rule) bool {
	if candidate.Priority != winner.Priority {
		return candidate.Priority > winner.Priority
	}
	return candidate.Effect == EffectDeny && winner.Effect != EffectDeny
}

// Decide evaluates req against rules. With no matching rule the answer is
// deny (default-deny).
func Decide(rules []Rule, consents ConsentLookup, req Request) Decision {
	trace := make([]TraceStep, 0, len(rules)+1)
	var winner *Rule

	for i := range rules {
		r := &rules[i]
		if !r.matches(req) {
			trace = append(trace, TraceStep{RuleID: r.ID, Matched: false, Note: "does not apply to this request"})
			continue
		}
		trace = append(trace, TraceStep{
			RuleID:  r.ID,
			Matched: true,
			Note:    fmt.Sprintf("applies (effect=%s, priority=%d)", r.Effect, r.Priority),
		})
		if winner == nil || beats(r, winner) {
			winner = r
		}
	}

	if winner == nil {
		trace = append(trace, TraceStep{Note: "no rule matched, so the default is deny"})
		return Decision{Allowed: false, Reason: "no matching rule (default deny)", Trace: trace}
	}

	trace = append(trace, TraceStep{RuleID: winner.ID, Matched: true, Note: "highest-priority matching rule; its effect decides"})

	switch winner.Effect {
	case EffectAllow:
		return Decision{Allowed: true, Reason: "allowed by rule " + winner.ID, Trace: trace}
	case EffectDeny:
		return Decision{Allowed: false, Reason: "denied by rule " + winner.ID, Trace: trace}
	case EffectRequireConsent:
		granted, found := consents.Consent(req.UserID, req.Purpose)
		switch {
		case !found:
			trace = append(trace, TraceStep{Note: "no consent on record for this user and purpose"})
			return Decision{Allowed: false, Reason: "rule " + winner.ID + " requires consent and none is on record", Trace: trace}
		case !granted:
			trace = append(trace, TraceStep{Note: "user has declined or withdrawn consent"})
			return Decision{Allowed: false, Reason: "rule " + winner.ID + " requires consent and it was withdrawn", Trace: trace}
		default:
			trace = append(trace, TraceStep{Note: "user has granted consent"})
			return Decision{Allowed: true, Reason: "allowed: rule " + winner.ID + " requires consent and it was granted", Trace: trace}
		}
	default:
		return Decision{Allowed: false, Reason: "rule " + winner.ID + " has an unknown effect, so deny", Trace: trace}
	}
}
