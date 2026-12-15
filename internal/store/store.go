// Package store holds policies and consent records.
//
// Memory is a working in-memory implementation. YOUR JOB: write a Postgres
// implementation of the same Store interface (see db/schema.sql).
package store

import (
	"sync"

	"github.com/gautamN06/consentd/internal/engine"
)

type Store interface {
	engine.ConsentLookup
	Rules() []engine.Rule
	SetConsent(userID, purpose string, granted bool)
}

type Memory struct {
	rules   []engine.Rule // never modified after construction, so safe to share
	mu      sync.RWMutex
	consent map[[2]string]bool
}

func NewMemory(rules []engine.Rule) *Memory {
	return &Memory{rules: rules, consent: make(map[[2]string]bool)}
}

func (m *Memory) Rules() []engine.Rule { return m.rules }

func (m *Memory) Consent(userID, purpose string) (granted, found bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	granted, found = m.consent[[2]string{userID, purpose}]
	return granted, found
}

func (m *Memory) SetConsent(userID, purpose string, granted bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.consent[[2]string{userID, purpose}] = granted
}
