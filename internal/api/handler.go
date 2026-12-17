// Package api exposes the engine over HTTP.
package api

import (
	"encoding/json"
	"net/http"
	"strconv"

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
	mux.HandleFunc("GET /v1/decisions", h.listDecisions)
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
	d := engine.Decide(h.Store.Rules(), h.Store, req)

	//if store remembers decisions, save for audit trial
	if log, ok := h.Store.(store.DecisionLog); ok {
		log.LogDecision(req, d)
	}
	writeJSON(w, http.StatusOK, d)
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

// answers what did we decide for this user, and why?
func (h *Handler) listDecisions(w http.ResponseWriter, r *http.Request) {
	log, ok := h.Store.(store.DecisionLog)
	if !ok {
		writeError(w, http.StatusNotImplemented, "this store does not keep a decision log")
		return
	}
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id query parameter is required")
		return
	}
	limit := 20
	if s := r.URL.Query().Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 100 {
			writeError(w, http.StatusBadRequest, "limit must be a number from 1 to 100")
			return
		}
		limit = n
	}
	records, err := log.RecentDecisions(userID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not read decisions")
		return
	}
	writeJSON(w, http.StatusOK, records)
}
