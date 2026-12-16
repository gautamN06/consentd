package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq" // registers the "postgres" driver with database/sql

	"github.com/gautamN06/consentd/internal/engine"
)

type Postgres struct {
	db    *sql.DB
	rules []engine.Rule
}

func NewPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("reach database: %w", err)
	}
	p := &Postgres{db: db}
	if p.rules, err = p.loadRules(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("load policies: %w", err)
	}
	return p, nil
}

func (p *Postgres) Close() error { return p.db.Close() }

func (p *Postgres) loadRules(ctx context.Context) ([]engine.Rule, error) {
	rows, err := p.db.QueryContext(ctx,
		`SELECT id, region, data_category, purpose, effect, priority
		   FROM policies
		  ORDER BY priority DESC, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []engine.Rule
	for rows.Next() {
		var r engine.Rule
		if err := rows.Scan(&r.ID, &r.Region, &r.DataCategory, &r.Purpose, &r.Effect, &r.Priority); err != nil {
			return nil, err
		}
		rules = append(rules, r)
	}
	return rules, rows.Err()
}

func (p *Postgres) Rules() []engine.Rule { return p.rules }

func (p *Postgres) Consent(userID, purpose string) (granted, found bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := p.db.QueryRowContext(ctx,
		`SELECT granted FROM consents WHERE user_id = $1 AND purpose = $2`,
		userID, purpose).Scan(&granted)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return false, false
	case err != nil:
		log.Printf("consent lookup failed (denying): %v", err)
		return false, false
	}
	return granted, true
}

func (p *Postgres) SetConsent(userID, purpose string, granted bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := p.db.ExecContext(ctx,
		`INSERT INTO consents (user_id, purpose, granted)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (user_id, purpose)
		 DO UPDATE SET granted = EXCLUDED.granted, updated_at = now()`,
		userID, purpose, granted)
	if err != nil {
		log.Printf("saving consent failed: %v", err)
	}
}
