package integrationtest

// Authentication hardening: password rules, rate limits (429 +
// Retry-After), token revocation (change password, sign out of every
// device, disabling) and the security headers. Each rate-limit test uses its
// own usernames: the per-IP limits are set high in
// integration-test/config.yaml because every suite shares the runner's IP.

import (
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/free-ran-ue/util"
)

// the per-username / per-user limits of integration-test/config.yaml
const (
	loginFailuresPerUsername = 5
	loginFailureWindowSecs   = 15 * 60
	passwordFailuresPerUser  = 5
)

// jwtSecret is the secret the stack signs with: ARTEMIS_JWT_SECRET, else the
// default of integration-test/docker-compose.yaml.
func jwtSecret() string {
	if s := os.Getenv("ARTEMIS_JWT_SECRET"); s != "" {
		return s
	}
	return "integration-test-only-7yQm2Lx9Vb4Nc6Rz8Tw1Kp3Hs5Df0Gj"
}

func loginStatus(t *testing.T, username, password string) *Response {
	t.Helper()
	return Do(t, http.MethodPost, "/api/login", "", map[string]string{"username": username, "password": password})
}

// expectTooManyRequests checks a 429 TOO_MANY_REQUESTS with a Retry-After
// of 1..maxSecs seconds.
func expectTooManyRequests(t *testing.T, r *Response, maxSecs int) {
	t.Helper()
	Expect(t, r, http.StatusTooManyRequests, "TOO_MANY_REQUESTS")
	secs, err := strconv.Atoi(r.Header.Get("Retry-After"))
	if err != nil || secs < 1 || secs > maxSecs {
		t.Fatalf("Retry-After %q, want 1..%d", r.Header.Get("Retry-After"), maxSecs)
	}
}

func changePassword(t *testing.T, token, current, next string) *Response {
	t.Helper()
	return Do(t, http.MethodPut, "/api/me/password", token, map[string]string{"currentPassword": current, "newPassword": next})
}

// ---- password rules ----

func TestAuthPasswordRules(t *testing.T) {
	register := func(password string) *Response {
		return Do(t, http.MethodPost, "/api/register", "", map[string]any{"username": UniqueName("rules"), "password": password, "acceptTerms": true})
	}
	for _, weak := range []string{"", "1234567", "        ", "月光月光月光月"} {
		r := register(weak)
		Expect(t, r, http.StatusBadRequest, "WEAK_PASSWORD")
		var e struct {
			Field string `json:"field"`
		}
		r.JSON(t, &e)
		if e.Field != "password" {
			t.Fatalf("field %q, want password", e.Field)
		}
	}
	Expect(t, register(strings.Repeat("a", 73)), http.StatusBadRequest, "PASSWORD_TOO_LONG")
	Expect(t, register(strings.Repeat("月", 25)), http.StatusBadRequest, "PASSWORD_TOO_LONG") // 75 bytes
	// 8 characters is enough, Chinese ones too; 72 bytes is the most
	Expect(t, register("12345678"), http.StatusCreated, "")
	Expect(t, register("月光月光月光月光"), http.StatusCreated, "")
	Expect(t, register(strings.Repeat("a", 72)), http.StatusCreated, "")

	// changing the password follows the same rule (field newPassword)
	auth := Register(t, UniqueName("rules"), "password")
	r := changePassword(t, auth.Token, "password", "short")
	Expect(t, r, http.StatusBadRequest, "WEAK_PASSWORD")
	if !strings.Contains(string(r.Body), `"field":"newPassword"`) {
		t.Fatalf("body %s, want field newPassword", r.Body)
	}
	Expect(t, changePassword(t, auth.Token, "password", strings.Repeat("b", 73)), http.StatusBadRequest, "PASSWORD_TOO_LONG")

	// the seeded manager's short config password still signs in: the rule
	// only applies when a password is set
	AdminToken(t)
}

// ---- rate limits ----

func TestAuthLoginRateLimitPerUsername(t *testing.T) {
	name := UniqueName("bruteforced")
	Register(t, name, "right-password")

	for i := range loginFailuresPerUsername {
		Expect(t, loginStatus(t, name, "wrong-"+strconv.Itoa(i)), http.StatusUnauthorized, "INVALID_CREDENTIALS")
	}
	// locked: even the right password, in any case, gets 429
	expectTooManyRequests(t, loginStatus(t, name, "right-password"), loginFailureWindowSecs)
	expectTooManyRequests(t, loginStatus(t, strings.ToUpper(name), "right-password"), loginFailureWindowSecs)

	// other accounts are not affected
	AdminToken(t)

	// unknown usernames are limited the same way, so 429 says nothing about
	// whether an account exists
	ghost := UniqueName("ghost")
	for range loginFailuresPerUsername {
		Expect(t, loginStatus(t, ghost, "wrong"), http.StatusUnauthorized, "INVALID_CREDENTIALS")
	}
	expectTooManyRequests(t, loginStatus(t, ghost, "wrong"), loginFailureWindowSecs)
}

func TestAuthLoginSuccessResetsFailures(t *testing.T) {
	name := UniqueName("forgetful")
	Register(t, name, "right-password")

	for range loginFailuresPerUsername - 1 {
		Expect(t, loginStatus(t, name, "wrong"), http.StatusUnauthorized, "INVALID_CREDENTIALS")
	}
	Login(t, name, "right-password")
	// the count starts over: a full set of failures again before the lock
	for range loginFailuresPerUsername {
		Expect(t, loginStatus(t, name, "wrong"), http.StatusUnauthorized, "INVALID_CREDENTIALS")
	}
	expectTooManyRequests(t, loginStatus(t, name, "wrong"), loginFailureWindowSecs)
}

func TestAuthChangePasswordRateLimit(t *testing.T) {
	auth := Register(t, UniqueName("guesser"), "password")

	for range passwordFailuresPerUser {
		Expect(t, changePassword(t, auth.Token, "wrong", "new-password"), http.StatusBadRequest, "WRONG_PASSWORD")
	}
	expectTooManyRequests(t, changePassword(t, auth.Token, "password", "new-password"), loginFailureWindowSecs)
	// 429 never signs anyone out
	Expect(t, Do(t, http.MethodGet, "/api/me", auth.Token, nil), http.StatusOK, "")
}

// ---- token revocation ----

func TestAuthChangePasswordRevokesOtherSessions(t *testing.T) {
	name := UniqueName("mover")
	Register(t, name, "old-password")
	laptop := Login(t, name, "old-password").Token
	phone := Login(t, name, "old-password").Token

	r := changePassword(t, laptop, "old-password", "new-password")
	Expect(t, r, http.StatusOK, "")
	fresh := r.Auth(t)
	if fresh.Token == "" || fresh.User.Username != name {
		t.Fatalf("response %s", r.Body)
	}

	// the returned token keeps this device signed in; every older one is out
	Expect(t, Do(t, http.MethodGet, "/api/me", fresh.Token, nil), http.StatusOK, "")
	Expect(t, Do(t, http.MethodGet, "/api/me", laptop, nil), http.StatusUnauthorized, "UNAUTHORIZED")
	Expect(t, Do(t, http.MethodGet, "/api/me", phone, nil), http.StatusUnauthorized, "UNAUTHORIZED")
	// signing in again works, with the new password
	Expect(t, Do(t, http.MethodGet, "/api/me", Login(t, name, "new-password").Token, nil), http.StatusOK, "")
}

func TestAuthLogoutAll(t *testing.T) {
	name := UniqueName("traveller")
	Register(t, name, "password")
	here := Login(t, name, "password").Token
	elsewhere := Login(t, name, "password").Token

	r := Do(t, http.MethodPost, "/api/me/logout-all", here, nil)
	Expect(t, r, http.StatusOK, "")
	fresh := r.Auth(t)
	if fresh.Token == "" || fresh.User.Username != name {
		t.Fatalf("response %s", r.Body)
	}
	Expect(t, Do(t, http.MethodGet, "/api/me", fresh.Token, nil), http.StatusOK, "")
	Expect(t, Do(t, http.MethodGet, "/api/me", here, nil), http.StatusUnauthorized, "UNAUTHORIZED")
	Expect(t, Do(t, http.MethodGet, "/api/me", elsewhere, nil), http.StatusUnauthorized, "UNAUTHORIZED")

	// needs a valid token
	Expect(t, Do(t, http.MethodPost, "/api/me/logout-all", "", nil), http.StatusUnauthorized, "UNAUTHORIZED")
	Expect(t, Do(t, http.MethodPost, "/api/me/logout-all", here, nil), http.StatusUnauthorized, "UNAUTHORIZED")
}

func TestAuthDisablingRevokesTokens(t *testing.T) {
	admin := AdminToken(t)
	name := UniqueName("suspended")
	user := Register(t, name, "password")

	Expect(t, SetDisabled(t, admin, user.User.ID, true), http.StatusOK, "")
	Expect(t, SetDisabled(t, admin, user.User.ID, false), http.StatusOK, "")
	// re-enabling does not bring the old session back
	Expect(t, Do(t, http.MethodGet, "/api/me", user.Token, nil), http.StatusUnauthorized, "UNAUTHORIZED")
	Expect(t, Do(t, http.MethodGet, "/api/me", Login(t, name, "password").Token, nil), http.StatusOK, "")
}

// Tokens issued before the token version claim existed (only sub, iat,
// exp) count as version 0, so sessions survive the upgrade.
func TestAuthTokenWithoutVersionClaim(t *testing.T) {
	user := Register(t, UniqueName("veteran"), "password")
	legacy, err := util.CreateJWT(jwtSecret(), user.User.ID, time.Hour, nil)
	if err != nil {
		t.Fatal(err)
	}
	Expect(t, Do(t, http.MethodGet, "/api/me", legacy, nil), http.StatusOK, "")

	// once the version moves on, it is revoked like any other token
	Expect(t, Do(t, http.MethodPost, "/api/me/logout-all", user.Token, nil), http.StatusOK, "")
	Expect(t, Do(t, http.MethodGet, "/api/me", legacy, nil), http.StatusUnauthorized, "UNAUTHORIZED")

	// a token signed with another secret is refused
	forged, _ := util.CreateJWT("another-secret-that-is-long-enough-1234", user.User.ID, time.Hour, nil)
	Expect(t, Do(t, http.MethodGet, "/api/me", forged, nil), http.StatusUnauthorized, "UNAUTHORIZED")
}

// ---- security headers ----

func TestAuthSecurityHeaders(t *testing.T) {
	auth := Register(t, UniqueName("headers"), "password")
	for _, tc := range []struct {
		name, path, token string
		status            int
	}{
		{"api", "/api/me", auth.Token, http.StatusOK},
		{"api error", "/api/me", "", http.StatusUnauthorized},
		{"index.html", "/", "", http.StatusOK},
		{"spa route", "/settings", "", http.StatusOK},
		{"static file", "/favicon-32.png", "", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// X-Forwarded-Proto from an untrusted peer must not turn HSTS on
			r := send(t, http.MethodGet, tc.path, tc.token, map[string]string{"X-Forwarded-Proto": "https"}, nil)
			if r.Status != tc.status {
				t.Fatalf("status %d, want %d", r.Status, tc.status)
			}
			for header, want := range map[string]string{
				"X-Content-Type-Options":     "nosniff",
				"X-Frame-Options":            "DENY",
				"Referrer-Policy":            "strict-origin-when-cross-origin",
				"Permissions-Policy":         "camera=(), microphone=(), geolocation=()",
				"Cross-Origin-Opener-Policy": "same-origin",
			} {
				if got := r.Header.Get(header); got != want {
					t.Errorf("%s = %q, want %q", header, got, want)
				}
			}
			csp := r.Header.Get("Content-Security-Policy")
			for _, d := range []string{"default-src 'self'", "script-src 'self'", "frame-ancestors 'none'", "object-src 'none'", "font-src 'self' data:;", "style-src 'self' 'unsafe-inline';"} {
				if !strings.Contains(csp, d) {
					t.Errorf("CSP %q lacks %q", csp, d)
				}
			}
			// fonts are self-hosted: no third-party host anywhere
			if strings.Contains(csp, "http") {
				t.Errorf("CSP %q names a third-party host", csp)
			}
			// plain http: never HSTS
			if hsts := r.Header.Get("Strict-Transport-Security"); hsts != "" {
				t.Errorf("HSTS over plain http: %q", hsts)
			}
		})
	}
}

// ---- session cookies and CSRF ----

func TestAuthSessionCookies(t *testing.T) {
	name := UniqueName("cookie")
	r := Do(t, http.MethodPost, "/api/register", "", map[string]any{"username": name, "password": "password", "acceptTerms": true})
	Expect(t, r, http.StatusCreated, "")
	if strings.Contains(string(r.Body), "token") {
		t.Fatalf("the JWT must not be in the body: %s", r.Body)
	}
	session, csrf := r.Cookie(SessionCookie), r.Cookie(CsrfCookie)
	if session == nil || !session.HttpOnly || session.SameSite != http.SameSiteStrictMode || session.Path != "/" || session.Secure {
		t.Fatalf("session cookie over plain http: %+v", session)
	}
	if csrf == nil || csrf.HttpOnly || csrf.SameSite != http.SameSiteStrictMode {
		t.Fatalf("csrf cookie: %+v", csrf)
	}
	refresh := r.Cookie(RefreshCookie)
	if refresh == nil || !refresh.HttpOnly || refresh.SameSite != http.SameSiteStrictMode || refresh.Path != "/api/auth" || refresh.MaxAge <= session.MaxAge {
		t.Fatalf("refresh cookie: %+v", refresh)
	}
	// the access token is short-lived (15m in integration-test/config.yaml)
	if session.MaxAge > 15*60 {
		t.Fatalf("access cookie lives %ds, want at most 15 minutes", session.MaxAge)
	}
	auth := r.Auth(t)

	// a bearer header is not a session
	r = send(t, http.MethodGet, "/api/me", "", map[string]string{"Authorization": "Bearer " + session.Value}, nil)
	Expect(t, r, http.StatusUnauthorized, "UNAUTHORIZED")

	// sign out deletes both cookies
	r = Do(t, http.MethodPost, "/api/logout", auth.Token, nil)
	Expect(t, r, http.StatusNoContent, "")
	for _, n := range []string{SessionCookie, CsrfCookie, RefreshCookie} {
		if c := r.Cookie(n); c == nil || c.MaxAge >= 0 {
			t.Fatalf("%s not deleted: %+v", n, c)
		}
	}
}

func TestAuthCsrf(t *testing.T) {
	alice := Register(t, UniqueName("alice"), "password")
	bob := Register(t, UniqueName("bob"), "password")
	parts := strings.Split(alice.Token, "|")
	jwt, csrf := parts[0], parts[1]
	bobCsrf := strings.Split(bob.Token, "|")[1]
	body, _ := json.Marshal(map[string]string{"displayName": "Alice"})

	patch := func(cookieCsrf, headerCsrf string) *Response {
		headers := map[string]string{"Content-Type": "application/json", "Cookie": SessionCookie + "=" + jwt}
		if cookieCsrf != "" {
			headers["Cookie"] += "; " + CsrfCookie + "=" + cookieCsrf
		}
		if headerCsrf != "" {
			headers[CsrfHeader] = headerCsrf
		}
		r, err := util.SendHttpRequest(BaseURL()+"/api/me", http.MethodPatch, headers, body)
		if err != nil {
			t.Fatal(err)
		}
		return &Response{Status: r.StatusCode, Header: r.Headers, Body: r.Body}
	}

	Expect(t, patch(csrf, csrf), http.StatusOK, "")
	for name, pair := range map[string][2]string{
		"no header":            {csrf, ""},
		"no cookie":            {"", csrf},
		"header differs":       {csrf, csrf + "x"},
		"another user's token": {bobCsrf, bobCsrf},
		"made up":              {"abc.def", "abc.def"},
	} {
		t.Run(name, func(t *testing.T) { Expect(t, patch(pair[0], pair[1]), http.StatusForbidden, "CSRF_FAILED") })
	}

	// reads need none; a sign-in needs a header, any value
	r, err := util.SendHttpRequest(BaseURL()+"/api/me", http.MethodGet, map[string]string{"Cookie": SessionCookie + "=" + jwt}, nil)
	if err != nil || r.StatusCode != http.StatusOK {
		t.Fatalf("GET without CSRF: %v %v", err, r)
	}
	login, _ := json.Marshal(map[string]string{"username": alice.User.Username, "password": "password"})
	r, err = util.SendHttpRequest(BaseURL()+"/api/login", http.MethodPost, map[string]string{"Content-Type": "application/json"}, login)
	if err != nil || r.StatusCode != http.StatusForbidden {
		t.Fatalf("login without CSRF header: %v %v", err, r)
	}
}

func TestAuthRefresh(t *testing.T) {
	name := UniqueName("refresh")
	user := Register(t, name, "password")
	parts := strings.Split(user.Token, "|")
	access, csrf, refresh := parts[0], parts[1], parts[2]

	// a valid refresh token buys a new session
	r := Do(t, http.MethodPost, "/api/auth/refresh", user.Token, nil)
	Expect(t, r, http.StatusOK, "")
	renewed := r.Auth(t)
	if renewed.User.Username != name {
		t.Fatalf("refresh response %s", r.Body)
	}
	Expect(t, Do(t, http.MethodGet, "/api/me", renewed.Token, nil), http.StatusOK, "")

	// neither kind of token stands in for the other
	Expect(t, Do(t, http.MethodGet, "/api/me", refresh, nil), http.StatusUnauthorized, "UNAUTHORIZED")
	Expect(t, Do(t, http.MethodPost, "/api/auth/refresh", access+"|"+csrf+"|"+access, nil), http.StatusUnauthorized, "UNAUTHORIZED")
	// no refresh cookie; a CSRF token of another account
	Expect(t, Do(t, http.MethodPost, "/api/auth/refresh", access+"|"+csrf, nil), http.StatusUnauthorized, "UNAUTHORIZED")
	other := Register(t, UniqueName("other"), "password")
	Expect(t, Do(t, http.MethodPost, "/api/auth/refresh", access+"|"+strings.Split(other.Token, "|")[1]+"|"+refresh, nil), http.StatusForbidden, "CSRF_FAILED")

	// signing out of every device revokes the refresh tokens too
	r = Do(t, http.MethodPost, "/api/me/logout-all", renewed.Token, nil)
	Expect(t, r, http.StatusOK, "")
	fresh := r.Auth(t)
	r = Do(t, http.MethodPost, "/api/auth/refresh", user.Token, nil)
	Expect(t, r, http.StatusUnauthorized, "UNAUTHORIZED")
	if c := r.Cookie(RefreshCookie); c == nil || c.MaxAge >= 0 {
		t.Fatalf("a dead refresh token must be deleted: %+v", c)
	}
	Expect(t, Do(t, http.MethodPost, "/api/auth/refresh", fresh.Token, nil), http.StatusOK, "")

	// so does disabling the account
	admin := AdminToken(t)
	Expect(t, SetDisabled(t, admin, user.User.ID, true), http.StatusOK, "")
	Expect(t, Do(t, http.MethodPost, "/api/auth/refresh", fresh.Token, nil), http.StatusUnauthorized, "UNAUTHORIZED")
}

// ---- CORS ----

// The frontend is same-origin: the API sends no CORS header, so another
// site can't read its answers or get a preflight through.
func TestAuthNoCors(t *testing.T) {
	auth := Register(t, UniqueName("cors"), "password")
	origin := map[string]string{"Origin": "https://evil.example"}
	for _, r := range []*Response{
		send(t, http.MethodGet, "/api/maintenance", "", origin, nil),
		send(t, http.MethodGet, "/api/me", auth.Token, map[string]string{"Origin": "https://evil.example"}, nil),
		send(t, http.MethodOptions, "/api/me", "", map[string]string{
			"Origin":                         "https://evil.example",
			"Access-Control-Request-Method":  "PATCH",
			"Access-Control-Request-Headers": "x-csrf-token, content-type",
		}, nil),
	} {
		for _, h := range []string{"Access-Control-Allow-Origin", "Access-Control-Allow-Credentials", "Access-Control-Allow-Methods", "Access-Control-Allow-Headers"} {
			if got := r.Header.Get(h); got != "" {
				t.Fatalf("%s = %q, want none (status %d)", h, got, r.Status)
			}
		}
	}
}

// ---- self-hosted fonts ----

// The page loads its fonts from this site: no Google Fonts link in
// index.html, and the font files the stylesheet points to are served here
// as font/woff2.
func TestAuthSelfHostedFonts(t *testing.T) {
	page := Do(t, http.MethodGet, "/", "", nil)
	Expect(t, page, http.StatusOK, "")
	if strings.Contains(string(page.Body), "fonts.googleapis.com") || strings.Contains(string(page.Body), "fonts.gstatic.com") {
		t.Fatal("index.html still loads Google Fonts")
	}
	css := regexp.MustCompile(`/assets/[^"]+\.css`).Find(page.Body)
	if css == nil {
		t.Fatalf("no stylesheet in index.html: %s", page.Body)
	}
	style := Do(t, http.MethodGet, string(css), "", nil)
	Expect(t, style, http.StatusOK, "")
	fonts := regexp.MustCompile(`/assets/[^)"']+\.woff2`).FindAll(style.Body, -1)
	families := map[string]bool{}
	for _, f := range []string{"Inter Variable", "Noto Sans TC Variable", "Lato"} {
		families[f] = strings.Contains(string(style.Body), f)
	}
	if len(fonts) == 0 || !families["Inter Variable"] || !families["Noto Sans TC Variable"] || !families["Lato"] {
		t.Fatalf("stylesheet has %d font files, families %v", len(fonts), families)
	}
	font := Do(t, http.MethodGet, string(fonts[0]), "", nil)
	Expect(t, font, http.StatusOK, "")
	if ct := font.Header.Get("Content-Type"); ct != "font/woff2" {
		t.Fatalf("font Content-Type %q, want font/woff2", ct)
	}
}
