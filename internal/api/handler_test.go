package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gautamN06/consentd/internal/engine"
	"github.com/gautamN06/consentd/internal/store"
)

func newServer() http.Handler {
	rules := []engine.Rule{
		{ID: "eu-ads-need-consent", Region: "EU", DataCategory: "*", Purpose: "advertising", Effect: engine.EffectRequireConsent, Priority: 10},
	}
	return (&Handler{Store: store.NewMemory(rules)}).Routes()
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestDecideFlowWithConsent(t *testing.T) {
	h := newServer()
	const q = `{"user_id":"u1","region":"EU","data_category":"email","purpose":"advertising"}`

	var d engine.Decision
	rec := do(t, h, "POST", "/v1/decide", q)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &d)
	if d.Allowed {
		t.Fatal("should be denied before consent is recorded")
	}

	rec = do(t, h, "PUT", "/v1/consent", `{"user_id":"u1","purpose":"advertising","granted":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("consent status = %d", rec.Code)
	}

	rec = do(t, h, "POST", "/v1/decide", q)
	_ = json.Unmarshal(rec.Body.Bytes(), &d)
	if !d.Allowed {
		t.Fatalf("should be allowed after consent, got %+v", d)
	}
}

func TestBadRequests(t *testing.T) {
	h := newServer()
	tests := []struct {
		name, method, path, body string
	}{
		{"malformed json", "POST", "/v1/decide", `{`},
		{"unknown field", "POST", "/v1/decide", `{"user_id":"u","region":"EU","data_category":"x","purpose":"y","extra":1}`},
		{"missing field", "POST", "/v1/decide", `{"user_id":"u"}`},
		{"consent missing purpose", "PUT", "/v1/consent", `{"user_id":"u","granted":true}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if rec := do(t, h, tc.method, tc.path, tc.body); rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
		})
	}
}

func TestHealth(t *testing.T) {
	if rec := do(t, newServer(), "GET", "/healthz", ""); rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}
