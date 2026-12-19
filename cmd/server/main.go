package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gautamN06/consentd/internal/api"
	"github.com/gautamN06/consentd/internal/engine"
	"github.com/gautamN06/consentd/internal/ratelimit"
	"github.com/gautamN06/consentd/internal/store"
)

func seedRules() []engine.Rule {
	return []engine.Rule{
		{ID: "analytics-ok", Region: "*", DataCategory: "*", Purpose: "analytics", Effect: engine.EffectAllow, Priority: 1},
		{ID: "support-email-ok", Region: "*", DataCategory: "email", Purpose: "customer_support", Effect: engine.EffectAllow, Priority: 1},
		{ID: "eu-ads-need-consent", Region: "EU", DataCategory: "*", Purpose: "advertising", Effect: engine.EffectRequireConsent, Priority: 10},
		{ID: "ca-sale-needs-consent", Region: "CA", DataCategory: "*", Purpose: "data_sale", Effect: engine.EffectRequireConsent, Priority: 10},
		{ID: "no-health-ads", Region: "*", DataCategory: "health", Purpose: "advertising", Effect: engine.EffectDeny, Priority: 100},
		{ID: "no-location-ads", Region: "*", DataCategory: "location", Purpose: "advertising", Effect: engine.EffectDeny, Priority: 100},
	}
}

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	var st store.Store
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		pg, err := store.NewPostgres(context.Background(), dsn)
		if err != nil {
			log.Fatalf("postgres: %v", err)
		}
		defer pg.Close()
		st = pg
		log.Printf("using Postgres store (%d policies loaded)", len(pg.Rules()))
	} else {
		st = store.NewMemory(seedRules())
		log.Printf("DATABASE_URL not set: using in-memory store (data is lost on restart)")
	}
	h := &api.Handler{Store: st}

	var handler http.Handler = h.Routes()
	if s := os.Getenv("RATE_LIMIT_PER_MINUTE"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			log.Fatalf("RATE_LIMIT_PER_MINUTE must be a positive number, got %q", s)
		}
		limiter, err := ratelimit.New(n, time.Minute)
		if err != nil {
			log.Fatal(err)
		}
		handler = api.RateLimit(limiter, handler)
		log.Printf("rate limiting on: %d requests per minute per client", n)
	}

	origin := os.Getenv("CORS_ORIGIN")
	if origin == "" {
		origin = "http://localhost:5173"
	}
	handler = api.CORS(origin, handler) 

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("consentd listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
