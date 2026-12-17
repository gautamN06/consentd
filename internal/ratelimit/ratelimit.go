package ratelimit

import (
	"errors"
	"math"
	"sync"
	"time"
)

// epsilon keeps floating point rounding from deciding a close call.
const epsilon = 1e-9

type SlidingWindow struct {
	limit  int
	window time.Duration
	now    func() time.Time // replaced in tests

	mu        sync.Mutex
	clients   map[string]*counts
	lastSweep time.Time
}

type counts struct {
	start time.Time // start of the current fixed window
	cur   int       // requests allowed in the current window
	prev  int       // requests allowed in the window before it
}

func New(limit int, window time.Duration) (*SlidingWindow, error) {
	if limit < 1 {
		return nil, errors.New("limit must be at least 1")
	}
	if window <= 0 {
		return nil, errors.New("window must be positive")
	}
	return &SlidingWindow{
		limit:   limit,
		window:  window,
		now:     time.Now,
		clients: make(map[string]*counts),
	}, nil
}

// Allow reports whether the client may make a request right now. If not, it
// also returns how long to wait before trying again. requests that are denied are not counted.
func (l *SlidingWindow) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(now)

	c := l.clients[key]
	if c == nil {
		c = &counts{start: now.Truncate(l.window)}
		l.clients[key] = c
	}
	l.roll(c, now)

	frac := float64(now.Sub(c.start)) / float64(l.window)
	if estimate(c, frac)+1 > float64(l.limit)+epsilon {
		return false, l.retryAfter(c, frac)
	}
	c.cur++
	return true, 0
}

func estimate(c *counts, frac float64) float64 {
	return float64(c.prev)*(1-frac) + float64(c.cur)
}

// roll moves a client's counters forward if its a new window.
func (l *SlidingWindow) roll(c *counts, now time.Time) {
	start := now.Truncate(l.window)
	if start.Equal(c.start) {
		return
	}
	if start.Sub(c.start) == l.window {
		c.prev = c.cur // moved exactly one window ahead
	} else {
		c.prev = 0 // skipped at least one whole window, so the old count is irrelevant
	}
	c.cur = 0
	c.start = start
}

// retryAfter works out how long until a request would be allowed, assuming
// the client sends nothing else in the meantime.
func (l *SlidingWindow) retryAfter(c *counts, frac float64) time.Duration {
	limit, cur, prev, win := float64(l.limit), float64(c.cur), float64(c.prev), float64(l.window)

	// Room is left in the current window, so we only wait for the previous
	// window's weight to shrink enough.
	if cur+1 <= limit && prev > 0 {
		need := 1 - (limit-cur-1)/prev // point in the window where estimate+1 equals the limit
		return time.Duration(math.Max(need-frac, 0) * win)
	}

	// The current window is full. Wait for the next window to start, then for
	// this window's count (which becomes "previous") to shrink enough.
	need := math.Max(1-(limit-1)/cur, 0)
	return time.Duration((1 - frac + need) * win)
}

// sweep forgets clients that have been idle for two windows, so the map does
// not grow forever.
func (l *SlidingWindow) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < 2*l.window {
		return
	}
	l.lastSweep = now
	for key, c := range l.clients {
		if now.Sub(c.start) >= 2*l.window {
			delete(l.clients, key)
		}
	}
}
