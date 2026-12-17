package store

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/gautamN06/consentd/internal/engine"
)

// saves a decision. It is best effort: if saving fails we log the
// problem but never block or change the answer we already gave.
func (p *Postgres) LogDecision(req engine.Request, d engine.Decision) {
	reqJSON, err := json.Marshal(req)
	if err != nil {
		log.Printf("log decision: encode request: %v", err)
		return
	}
	traceJSON, err := json.Marshal(d.Trace)
	if err != nil {
		log.Printf("log decision: encode trace: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err = p.db.ExecContext(ctx,
		`INSERT INTO decisions (user_id, request, allowed, reason, trace)
		 VALUES ($1, $2, $3, $4, $5)`,
		req.UserID, reqJSON, d.Allowed, d.Reason, traceJSON)
	if err != nil {
		log.Printf("log decision: save failed: %v", err)
	}
}

// returns a user's most recent decisions, the newest ones are first.
func (p *Postgres) RecentDecisions(userID string, limit int) ([]DecisionRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := p.db.QueryContext(ctx,
		`SELECT id, user_id, request, allowed, reason, trace, decided_at
		   FROM decisions
		  WHERE user_id = $1
		  ORDER BY decided_at DESC, id DESC
		  LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := []DecisionRecord{}
	for rows.Next() {
		var rec DecisionRecord
		var reqJSON, traceJSON []byte
		if err := rows.Scan(&rec.ID, &rec.UserID, &reqJSON, &rec.Allowed, &rec.Reason, &traceJSON, &rec.DecidedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(reqJSON, &rec.Request); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(traceJSON, &rec.Trace); err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	return records, rows.Err()
}
