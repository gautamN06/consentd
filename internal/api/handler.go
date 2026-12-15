// Package api exposes the engine over HTTP.
package api

import (
	"encoding/json"
	"net/http"

	"github.com/gautamN06/consentd/internal/engine"
	"github.com/gautamN06/consentd/internal/store"
)

type Handler struct {
	Store store.Store
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/decide", h.decide)
	mux.HandleFunc("PUT /v1/consent", h.putConsent)
	return mux
}

func (h *Handler) decide(w http.ResponseWriter, r *http.Request) {
	var req engine.Request
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, engine.Decide(h.Store.Rules(), h.Store, req))
}

type consentBody struct {
	UserID  string `json:"user_id"`
	Purpose string `json:"purpose"`
	Granted bool   `json:"granted"`
}

func (h *Handler) putConsent(w http.ResponseWriter, r *http.Request) {
	var b consentBody
	if !decodeJSON(w, r, &b) {
		return
	}
	if b.UserID == "" || b.Purpose == "" {
		writeError(w, http.StatusBadRequest, "user_id and purpose are required")
		return
	}
	h.Store.SetConsent(b.UserID, b.Purpose, b.Granted)
	writeJSON(w, http.StatusOK, b)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
