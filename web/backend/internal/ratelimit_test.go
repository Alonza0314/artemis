package internal

import (
	"backend/config"
	"backend/model"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"
)

// fakeClock lets limiter tests move time by hand.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func newFakeLimiter(limit int, window time.Duration) (*limiter, *fakeClock) {
	clock := &fakeClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	l := newLimiter(limit, window)
	l.now = clock.Now
	return l, clock
}

func TestLimiterWindow(t *testing.T) {
	l, clock := newFakeLimiter(3, time.Minute)

	for i := range 3 {
		if ok, _ := l.allow("a"); !ok {
			t.Fatalf("attempt %d refused", i+1)
		}
	}
	ok, wait := l.allow("a")
	if ok || wait != time.Minute {
		t.Fatalf("4th attempt: ok %v wait %v", ok, wait)
	}
	// other keys are independent
	if ok, _ := l.allow("b"); !ok {
		t.Fatal("another key was limited")
	}

	clock.Advance(40 * time.Second)
	if blocked, wait := l.blocked("a"); !blocked || wait != 20*time.Second {
		t.Fatalf("after 40s: blocked %v wait %v", blocked, wait)
	}
	clock.Advance(20 * time.Second)
	if blocked, _ := l.blocked("a"); blocked {
		t.Fatal("still blocked after the window")
	}
	if ok, _ := l.allow("a"); !ok {
		t.Fatal("new window refused")
	}
}

func TestLimiterResetUndoAndSweep(t *testing.T) {
	l, clock := newFakeLimiter(2, time.Minute)
	l.hit("u")
	l.hit("u")
	if blocked, _ := l.blocked("u"); !blocked {
		t.Fatal("expected blocked")
	}
	l.undo("u")
	if blocked, _ := l.blocked("u"); blocked {
		t.Fatal("undo did not take an attempt back")
	}
	l.hit("u")
	l.reset("u")
	if blocked, _ := l.blocked("u"); blocked {
		t.Fatal("reset did not clear the key")
	}
	l.undo("never-seen") // no-op

	for i := range 100 {
		l.hit(fmt.Sprintf("k%d", i))
	}
	if l.size() != 100 {
		t.Fatalf("size %d, want 100", l.size())
	}
	// expired keys are swept lazily on the next call after a window
	clock.Advance(time.Minute)
	l.hit("fresh")
	if l.size() != 1 {
		t.Fatalf("size after sweep %d, want 1", l.size())
	}
}

func TestLimiterConcurrentAllow(t *testing.T) {
	l := newLimiter(10, time.Minute)
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	for range 100 {
		wg.Go(func() {
			if ok, _ := l.allow("k"); ok {
				mu.Lock()
				allowed++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	if allowed != 10 {
		t.Fatalf("%d attempts allowed, want exactly 10", allowed)
	}
}

func TestRateLimitDefaults(t *testing.T) {
	got := config.RateLimitIE{LoginPerIP: 7, RegisterWindow: -time.Second}.WithDefaults()
	want := config.DefaultRateLimit
	want.LoginPerIP = 7
	if got != want {
		t.Fatalf("WithDefaults = %+v, want %+v", got, want)
	}
}

func expectTooMany(t *testing.T, status int, retryAfter, body string) int {
	t.Helper()
	if status != http.StatusTooManyRequests {
		t.Fatalf("status %d, want 429: %s", status, body)
	}
	secs, err := strconv.Atoi(retryAfter)
	if err != nil || secs < 1 {
		t.Fatalf("Retry-After %q", retryAfter)
	}
	return secs
}

func TestLoginRateLimitPerUsername(t *testing.T) {
	b := newTestBackendWith(t, func(cfg *config.Config) {
		cfg.Backend.RateLimit = config.RateLimitIE{LoginFailuresPerUsername: 3, LoginFailureWindow: 15 * time.Minute, LoginPerIP: 1000}
	})
	register(t, b, "Victim", "right-password")
	loginAs := func(username, password, ip string) (int, string, string) {
		w := sendRaw(t, b, http.MethodPost, "/api/login", ip, nil, model.RequestLogin{Username: username, Password: password})
		return w.Code, w.Header().Get("Retry-After"), w.Body.String()
	}

	// two failures, then a success resets the count
	for range 2 {
		if code, _, body := loginAs("victim", "wrong", "198.51.100.1:1"); code != http.StatusUnauthorized {
			t.Fatalf("status %d: %s", code, body)
		}
	}
	if code, _, body := loginAs("victim", "right-password", "198.51.100.1:1"); code != http.StatusOK {
		t.Fatalf("status %d: %s", code, body)
	}

	// three failures from three IPs, any case: the username is locked
	for i, name := range []string{"victim", "VICTIM", " Victim "} {
		if code, _, body := loginAs(name, "wrong", fmt.Sprintf("198.51.100.%d:1", 10+i)); code != http.StatusUnauthorized {
			t.Fatalf("failure %d: status %d: %s", i, code, body)
		}
	}
	// even the right password from a fresh IP is refused now
	code, retry, body := loginAs("victim", "right-password", "203.0.113.99:1")
	if secs := expectTooMany(t, code, retry, body); secs > 15*60 {
		t.Fatalf("Retry-After %d > window", secs)
	}
	expectStatus(t, sendRaw(t, b, http.MethodPost, "/api/login", "203.0.113.99:1", nil, model.RequestLogin{Username: "victim", Password: "x"}), http.StatusTooManyRequests, model.ErrCodeTooManyRequests)
	// other usernames are unaffected
	if code, _, body := loginAs("admin", "0000", "203.0.113.99:1"); code != http.StatusOK {
		t.Fatalf("admin: %d %s", code, body)
	}

	// unknown usernames are limited the same way (no account enumeration)
	for range 3 {
		loginAs("ghost", "x", "198.51.100.1:1")
	}
	code, retry, body = loginAs("ghost", "x", "198.51.100.1:1")
	expectTooMany(t, code, retry, body)

	// an invalid request (no password) is not counted against the username
	for range 5 {
		expectStatus(t, sendRaw(t, b, http.MethodPost, "/api/login", "198.51.100.1:1", nil, map[string]string{"username": "admin"}), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	}
	login(t, b, "admin", "0000")
}

func TestLoginRateLimitPerIP(t *testing.T) {
	b := newTestBackendWith(t, func(cfg *config.Config) {
		cfg.Backend.RateLimit = config.RateLimitIE{LoginPerIP: 3, LoginIPWindow: time.Minute}
	})
	for i := range 3 {
		// successes count too: this limits the attempt rate of an IP
		w := sendRaw(t, b, http.MethodPost, "/api/login", "198.51.100.1:1", nil, model.RequestLogin{Username: fmt.Sprintf("user%d", i), Password: "x"})
		expectStatus(t, w, http.StatusUnauthorized, model.ErrCodeInvalidCredentials)
	}
	w := sendRaw(t, b, http.MethodPost, "/api/login", "198.51.100.1:2", nil, model.RequestLogin{Username: "admin", Password: "0000"})
	expectTooMany(t, w.Code, w.Header().Get("Retry-After"), w.Body.String())
	expectStatus(t, w, http.StatusTooManyRequests, model.ErrCodeTooManyRequests)

	// X-Forwarded-For is not trusted by default: it cannot dodge the limit
	w = sendRaw(t, b, http.MethodPost, "/api/login", "198.51.100.1:3", map[string]string{"X-Forwarded-For": "203.0.113.50"}, model.RequestLogin{Username: "admin", Password: "0000"})
	expectStatus(t, w, http.StatusTooManyRequests, model.ErrCodeTooManyRequests)
	// another IP is fine
	w = sendRaw(t, b, http.MethodPost, "/api/login", "198.51.100.2:1", nil, model.RequestLogin{Username: "admin", Password: "0000"})
	expectStatus(t, w, http.StatusOK, "")
}

func TestLoginRateLimitBehindTrustedProxy(t *testing.T) {
	b := newTestBackendWith(t, func(cfg *config.Config) {
		cfg.Backend.TrustedProxies = []string{"10.0.0.1"}
		cfg.Backend.RateLimit = config.RateLimitIE{LoginPerIP: 2, LoginIPWindow: time.Minute}
	})
	viaProxy := func(client string) int {
		return sendRaw(t, b, http.MethodPost, "/api/login", "10.0.0.1:5555", map[string]string{"X-Forwarded-For": client}, model.RequestLogin{Username: "admin", Password: "0000"}).Code
	}
	// the proxy's clients are counted apart, by X-Forwarded-For
	for range 2 {
		if code := viaProxy("203.0.113.1"); code != http.StatusOK {
			t.Fatalf("status %d", code)
		}
	}
	if code := viaProxy("203.0.113.1"); code != http.StatusTooManyRequests {
		t.Fatalf("status %d, want 429", code)
	}
	if code := viaProxy("203.0.113.2"); code != http.StatusOK {
		t.Fatalf("other client behind the proxy: %d", code)
	}
}

func TestRegisterRateLimit(t *testing.T) {
	b := newTestBackendWith(t, func(cfg *config.Config) {
		cfg.Backend.RateLimit = config.RateLimitIE{RegisterPerIP: 2, RegisterWindow: time.Hour}
	})
	reg := func(name, ip string) int {
		return sendRaw(t, b, http.MethodPost, "/api/register", ip, nil, model.RequestRegister{Username: name, Password: "password", AcceptTerms: true}).Code
	}
	if reg("one", "198.51.100.1:1") != http.StatusCreated || reg("two", "198.51.100.1:2") != http.StatusCreated {
		t.Fatal("first registrations refused")
	}
	w := sendRaw(t, b, http.MethodPost, "/api/register", "198.51.100.1:3", nil, model.RequestRegister{Username: "three", Password: "password", AcceptTerms: true})
	if secs := expectTooMany(t, w.Code, w.Header().Get("Retry-After"), w.Body.String()); secs > 3600 || secs < 3500 {
		t.Fatalf("Retry-After %d, want about an hour", secs)
	}
	expectStatus(t, w, http.StatusTooManyRequests, model.ErrCodeTooManyRequests)
	if reg("three", "198.51.100.9:1") != http.StatusCreated {
		t.Fatal("another IP was limited")
	}
}

func TestChangePasswordRateLimit(t *testing.T) {
	b := newTestBackendWith(t, func(cfg *config.Config) {
		cfg.Backend.RateLimit = config.RateLimitIE{PasswordFailuresPerUser: 2, PasswordFailureWindow: 15 * time.Minute}
	})
	reader := register(t, b, "reader", "password")
	change := func(current, next string) int {
		return doRequest(t, b, http.MethodPut, "/api/me/password", reader.Token, model.RequestChangePassword{CurrentPassword: current, NewPassword: next}).Code
	}

	// weak new passwords never reach the current-password check: not counted
	for range 4 {
		if code := change("password", "short"); code != http.StatusBadRequest {
			t.Fatalf("weak: %d", code)
		}
	}
	for range 2 {
		if code := change("wrong", "new-password"); code != http.StatusBadRequest {
			t.Fatalf("wrong: %d", code)
		}
	}
	w := doRequest(t, b, http.MethodPut, "/api/me/password", reader.Token, model.RequestChangePassword{CurrentPassword: "password", NewPassword: "new-password"})
	expectTooMany(t, w.Code, w.Header().Get("Retry-After"), w.Body.String())
	expectStatus(t, w, http.StatusTooManyRequests, model.ErrCodeTooManyRequests)
	// 429, never 401: the session is still there
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", reader.Token, nil), http.StatusOK, "")
}

func TestMcpRateLimitOnFailures(t *testing.T) {
	b := newTestBackendWith(t, func(cfg *config.Config) {
		cfg.Backend.RateLimit = config.RateLimitIE{McpFailuresPerIP: 3, McpFailureWindow: 15 * time.Minute}
	})
	ping := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}
	for range 3 {
		w := sendRaw(t, b, http.MethodPost, "/mcp", "198.51.100.1:1", map[string]string{"Authorization": "Bearer artm_wrong"}, ping)
		expectStatus(t, w, http.StatusUnauthorized, model.ErrCodeUnauthorized)
	}
	w := sendRaw(t, b, http.MethodPost, "/mcp", "198.51.100.1:1", map[string]string{"Authorization": "Bearer artm_wrong"}, ping)
	expectTooMany(t, w.Code, w.Header().Get("Retry-After"), w.Body.String())
	expectStatus(t, w, http.StatusTooManyRequests, model.ErrCodeTooManyRequests)
	w = sendRaw(t, b, http.MethodPost, "/mcp", "198.51.100.2:1", map[string]string{"Authorization": "Bearer artm_wrong"}, ping)
	expectStatus(t, w, http.StatusUnauthorized, model.ErrCodeUnauthorized)
}

// USERNAME_TAKEN tells whether an account exists: an IP only gets a few,
// then every register attempt from it waits (a free name too, or 429 vs
// 201 would tell again).
func TestRegisterTakenRateLimit(t *testing.T) {
	b := newTestBackendWith(t, func(cfg *config.Config) {
		cfg.Backend.RateLimit = config.RateLimitIE{RegisterTakenPerIP: 2, RegisterTakenWindow: 24 * time.Hour}
	})
	register(t, b, "alice", "password")
	reg := func(name, ip string) *httptest.ResponseRecorder {
		return sendRaw(t, b, http.MethodPost, "/api/register", ip, nil, model.RequestRegister{Username: name, Password: "password", AcceptTerms: true})
	}
	const probe = "198.51.100.1:1"

	// other outcomes are not counted: new accounts, weak passwords
	for _, name := range []string{"bob", "carol", "dave"} {
		expectStatus(t, reg(name, probe), http.StatusCreated, "")
	}
	w := sendRaw(t, b, http.MethodPost, "/api/register", probe, nil, model.RequestRegister{Username: "erin", Password: "short", AcceptTerms: true})
	expectStatus(t, w, http.StatusBadRequest, model.ErrCodeWeakPassword)

	expectStatus(t, reg("alice", probe), http.StatusConflict, model.ErrCodeUsernameTaken)
	expectStatus(t, reg("ALICE", probe), http.StatusConflict, model.ErrCodeUsernameTaken)
	// used up: taken or free, the answer is the same 429
	for _, name := range []string{"alice", "frank"} {
		w := reg(name, probe)
		if secs := expectTooMany(t, w.Code, w.Header().Get("Retry-After"), w.Body.String()); secs < 23*3600 {
			t.Fatalf("Retry-After %d, want about a day", secs)
		}
	}
	// another IP is not affected
	expectStatus(t, reg("alice", "198.51.100.2:1"), http.StatusConflict, model.ErrCodeUsernameTaken)
	expectStatus(t, reg("frank", "198.51.100.2:1"), http.StatusCreated, "")
}
