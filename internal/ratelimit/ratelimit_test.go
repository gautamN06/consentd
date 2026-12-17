package ratelimit

import (
	"sync"
	"testing"
	"time"
)

// A fake clock lets tests control time exactly.
type fakeClock struct{ t time.Time }

func (f *fakeClock) now() time.Time          { return f.t }
func (f *fakeClock) advance(d time.Duration) { f.t = f.t.Add(d) }

// base is aligned to a 5 second boundary, so windows start where we expect.
var base = time.Unix(1000, 0)

func newTestLimiter(t *testing.T, limit int, window time.Duration) (*SlidingWindow, *fakeClock) {
	t.Helper()
	l, err := New(limit, window)
	if err != nil {
		t.Fatal(err)
	}
	clock := &fakeClock{t: base}
	l.now = clock.now
	return l, clock
}

func TestNewValidates(t *testing.T) {
	if _, err := New(0, time.Second); err == nil {
		t.Fatal("limit 0 should be rejected")
	}
	if _, err := New(5, 0); err == nil {
		t.Fatal("window 0 should be rejected")
	}
}

func TestAllowsUpToLimitThenDenies(t *testing.T) {
	l, _ := newTestLimiter(t, 3, 5*time.Second)
	for i := 0; i < 3; i++ {
		if ok, _ := l.Allow("a"); !ok {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("4th request in the same window should be denied")
	}
}

func TestBoundaryBurstIsBlocked(t *testing.T) {
	// The example from the explanation: 5 per 5 seconds. A fixed window would
	// allow 5 at 4.9s and another 5 at 5.1s.
	l, clock := newTestLimiter(t, 5, 5*time.Second)

	clock.advance(4900 * time.Millisecond)
	for i := 0; i < 5; i++ {
		if ok, _ := l.Allow("a"); !ok {
			t.Fatalf("request %d at 4.9s should be allowed", i+1)
		}
	}

	clock.advance(200 * time.Millisecond) // now 5.1s
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("request at 5.1s should be denied: 5 requests happened 0.2s ago")
	}

	clock.advance(1000 * time.Millisecond) // now 6.1s
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("one request should be allowed again by 6.1s")
	}
}

func TestRetryAfterIsAccurate(t *testing.T) {
	// If we wait exactly as long as the limiter says, the next request works;
	// if we wait a little less, it is still denied.
	for _, burst := range []int{3, 5} {
		// setup builds the same situation each time: a burst late in one window,
		// then lots of attempts early in the next, until we get denied.
		setup := func() (*SlidingWindow, *fakeClock, time.Duration) {
			l, clock := newTestLimiter(t, 5, 5*time.Second)
			clock.advance(4500 * time.Millisecond)
			for i := 0; i < burst; i++ {
				l.Allow("a")
			}
			clock.advance(700 * time.Millisecond) // now in the next window
			for i := 0; i < 10; i++ {
				l.Allow("a")
			}
			ok, wait := l.Allow("a")
			if ok || wait <= 0 {
				t.Fatalf("burst %d: expected a denial with a wait, got ok=%v wait=%v", burst, ok, wait)
			}
			return l, clock, wait
		}

		l, clock, wait := setup()
		clock.advance(wait + time.Millisecond)
		if ok, _ := l.Allow("a"); !ok {
			t.Fatalf("burst %d: still denied after waiting retryAfter=%v", burst, wait)
		}

		l, clock, wait = setup()
		clock.advance(wait - 20*time.Millisecond)
		if ok, _ := l.Allow("a"); ok {
			t.Fatalf("burst %d: allowed 20ms before retryAfter=%v", burst, wait)
		}
	}
}

func TestFullWindowRetryAfterIsAccurate(t *testing.T) {
	l, clock := newTestLimiter(t, 4, 10*time.Second)
	for i := 0; i < 4; i++ {
		l.Allow("a")
	}
	ok, wait := l.Allow("a")
	if ok || wait <= 0 {
		t.Fatalf("expected denial with a wait, got ok=%v wait=%v", ok, wait)
	}
	clock.advance(wait + time.Millisecond)
	if ok, _ := l.Allow("a"); !ok {
		t.Fatalf("still denied after waiting %v", wait)
	}
}

func TestClientsAreIndependent(t *testing.T) {
	l, _ := newTestLimiter(t, 1, time.Minute)
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("a should be allowed")
	}
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("a should now be limited")
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("b should not be affected by a")
	}
}

func TestIdleClientsAreForgotten(t *testing.T) {
	l, clock := newTestLimiter(t, 5, 5*time.Second)
	l.Allow("old")
	clock.advance(30 * time.Second)
	l.Allow("new") // triggers a sweep
	if _, exists := l.clients["old"]; exists {
		t.Fatal("idle client should have been swept")
	}
}

func TestConcurrentUseRespectsLimit(t *testing.T) {
	l, _ := newTestLimiter(t, 10, time.Minute)
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, _ := l.Allow("a"); ok {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if allowed != 10 {
		t.Fatalf("allowed %d requests, want exactly 10", allowed)
	}
}
