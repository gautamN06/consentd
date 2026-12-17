package store

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/gautamN06/consentd/internal/engine"
)

// These tests need a real database. Set TEST_DATABASE_URL to run them, e.g.
// postgres://postgres:devpass@localhost:5433/consentd?sslmode=disable
func newTestStore(t *testing.T) *Postgres {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping Postgres tests")
	}
	p, err := NewPostgres(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.Close() })
	return p
}

func TestPostgresConsentRoundTrip(t *testing.T) {
	p := newTestStore(t)
	user := fmt.Sprintf("test-user-%d", time.Now().UnixNano())
	t.Cleanup(func() { p.db.Exec(`DELETE FROM consents WHERE user_id = $1`, user) })

	if _, found := p.Consent(user, "advertising"); found {
		t.Fatal("new user should have no consent on record")
	}

	p.SetConsent(user, "advertising", true)
	if granted, found := p.Consent(user, "advertising"); !found || !granted {
		t.Fatalf("got granted=%v found=%v, want true,true", granted, found)
	}

	// Saving again must update the existing row, not fail or duplicate it.
	p.SetConsent(user, "advertising", false)
	if granted, found := p.Consent(user, "advertising"); !found || granted {
		t.Fatalf("after withdrawal got granted=%v found=%v, want false,true", granted, found)
	}
}

func TestPostgresLoadsRules(t *testing.T) {
	p := newTestStore(t)
	if len(p.Rules()) == 0 {
		t.Fatal("no policies loaded; did you run db/seed.sql?")
	}
}

func TestPostgresDecisionLog(t *testing.T) {
	p := newTestStore(t)
	user := fmt.Sprintf("test-user-%d", time.Now().UnixNano())
	t.Cleanup(func() { p.db.Exec(`DELETE FROM decisions WHERE user_id = $1`, user) })

	req := engine.Request{UserID: user, Region: "EU", DataCategory: "email", Purpose: "advertising"}
	d := engine.Decide(p.Rules(), p, req)
	p.LogDecision(req, d)

	got, err := p.RecentDecisions(user, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d records, want 1", len(got))
	}
	if got[0].Allowed != d.Allowed || got[0].Reason != d.Reason || len(got[0].Trace) != len(d.Trace) {
		t.Fatalf("saved record does not match the decision: %+v", got[0])
	}
	if got[0].Request != req {
		t.Fatalf("saved request = %+v, want %+v", got[0].Request, req)
	}
}
