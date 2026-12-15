package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gautamN06/consentd/internal/api"
	"github.com/gautamN06/consentd/internal/engine"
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
	h := &api.Handler{Store: store.NewMemory(seedRules())}
	srv := &http.Server{
		Addr:              addr,
		Handler:           h.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("consentd listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
