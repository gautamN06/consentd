package store

import (
	"github.com/gautamN06/consentd/internal/engine"
	"time"
)

// what was asked, what was answered, and why
type DecisionRecord struct {
	ID        int64              `json:"id"`
	UserID    string             `json:"user_id"`
	Request   engine.Request     `json:"request"`
	Allowed   bool               `json:"allowed"`
	Reason    string             `json:"reason"`
	Trace     []engine.TraceStep `json:"trace"`
	DecidedAt time.Time          `json:"decided_at"`
}

// A store that can remember decisions implements it
// the in-memory store does not.
type DecisionLog interface {
	LogDecision(req engine.Request, d engine.Decision)
	RecentDecisions(userID string, limit int) ([]DecisionRecord, error)
}
