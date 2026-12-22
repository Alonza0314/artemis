package internal

import (
	"backend/config"
	"backend/model"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

const (
	testGoogleClient = "artemis-test-client"
	testGoogleSecret = "artemis-test-client-secret"
)

func newGoogleBackend(t *testing.T) (*backend, *mockGoogle) {
	t.Helper()
	m := newMockGoogle(t, testGoogleClient, testGoogleSecret)
	b := newTestBackendWith(t, func(cfg *config.Config) {
		cfg.Backend.Google = config.GoogleIE{
			ClientID:     testGoogleClient,
			ClientSecret: testGoogleSecret,
			RedirectURL:  "http://localhost:8888" + config.GoogleCallbackPath,
			Issuer:       m.issuer(),
		}
	})
	return b, m
}

// googleRequest is doRequest with extra cookies (the Google ones).
func googleRequest(t *testing.T, b *backend, method, target, session string, cookies []*http.Cookie, body any) *httptest.ResponseRecorder {
	t.Helper()
	var data []byte
	if body != nil {
		var err error
		if data, err = json.Marshal(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, target, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	setAuth(req, session)
	for _, c := range cookies {
		if c != nil {
			req.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
		}
	}
	w := httptest.NewRecorder()
	b.router.ServeHTTP(w, req)
	return w
}

// googleCallback runs a Google sign-in up to the callback: start (startPath,
// as session), Google signing in hint, the callback. It returns the
// callback's answer.
func googleCallback(t *testing.T, b *backend, startPath, session, hint string) *httptest.ResponseRecorder {
	t.Helper()
	w := googleRequest(t, b, http.MethodPost, startPath, session, nil, nil)
	expectStatus(t, w, http.StatusOK, "")
	var start model.AuthRedirect
	if err := json.Unmarshal(w.Body.Bytes(), &start); err != nil {
		t.Fatal(err)
	}
	state := cookieOf(w, googleStateCookie)
	if state == nil || !state.HttpOnly || state.SameSite != http.SameSiteLaxMode || state.Path != googleCookiePath {
		t.Fatalf("state cookie: %+v", state)
	}

	authURL, err := url.Parse(start.URL)
	if err != nil {
		t.Fatal(err)
	}
	q := authURL.Query()
	if q.Get("prompt") != "select_account" || q.Get("scope") != "openid email" || q.Get("redirect_uri") != "http://localhost:8888"+config.GoogleCallbackPath {
		t.Fatalf("auth URL: %s", start.URL)
	}
	q.Set("login_hint", hint)
	authURL.RawQuery = q.Encode()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(authURL.String())
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	back, err := url.Parse(resp.Header.Get("Location"))
	if err != nil || back.Path != config.GoogleCallbackPath {
		t.Fatalf("Google sent the browser to %q", resp.Header.Get("Location"))
	}
	return googleRequest(t, b, http.MethodGet, back.RequestURI(), "", []*http.Cookie{state}, nil)
}

// expectGoogleRedirect checks the callback sent the browser to the finishing
// page, with errCode ("" for none).
func expectGoogleRedirect(t *testing.T, w *httptest.ResponseRecorder, errCode model.ErrorCode) {
	t.Helper()
	want := googlePage
	if errCode != "" {
		want += "?error=" + string(errCode)
	}
	if w.Code != http.StatusFound || w.Header().Get("Location") != want {
		t.Fatalf("callback: %d to %q, want %q", w.Code, w.Header().Get("Location"), want)
	}
}

// googleComplete runs a whole Google sign-in and POST complete.
func googleComplete(t *testing.T, b *backend, startPath, session, hint string) (*httptest.ResponseRecorder, *http.Cookie) {
	t.Helper()
	w := googleCallback(t, b, startPath, session, hint)
	expectGoogleRedirect(t, w, "")
	result := cookieOf(w, googleResultCookie)
	if result == nil || !result.HttpOnly || result.SameSite != http.SameSiteLaxMode || result.Path != googleCookiePath {
		t.Fatalf("result cookie: %+v", result)
	}
	return googleRequest(t, b, http.MethodPost, "/api/auth/google/complete", session, []*http.Cookie{result}, nil), result
}

func completion(t *testing.T, w *httptest.ResponseRecorder) googleCompletion {
	t.Helper()
	expectStatus(t, w, http.StatusOK, "")
	var c googleCompletion
	if err := json.Unmarshal(w.Body.Bytes(), &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func signInMethods(t *testing.T, b *backend, session string) model.SignInMethods {
	t.Helper()
	w := doRequest(t, b, http.MethodGet, "/api/me/sign-in-methods", session, nil)
	expectStatus(t, w, http.StatusOK, "")
	var m model.SignInMethods
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestGoogleDisabled(t *testing.T) {
	b := newTestBackend(t)
	w := doRequest(t, b, http.MethodGet, "/api/auth/providers", "", nil)
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != `{"google":false}` {
		t.Fatalf("providers: %s", w.Body.String())
	}
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/auth/google/start", "", nil), http.StatusNotFound, model.ErrCodeGoogleDisabled)
	reader := register(t, b, "reader", "password")
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/me/sign-in-methods/google", reader.Token, nil), http.StatusNotFound, model.ErrCodeGoogleDisabled)
	w = doRequest(t, b, http.MethodGet, "/api/auth/google/callback?code=x&state=y", "", nil)
	expectGoogleRedirect(t, w, model.ErrCodeGoogleDisabled)
}

func TestGoogleSignupAndSignIn(t *testing.T) {
	b, _ := newGoogleBackend(t)
	w := doRequest(t, b, http.MethodGet, "/api/auth/providers", "", nil)
	if strings.TrimSpace(w.Body.String()) != `{"google":true}` {
		t.Fatalf("providers: %s", w.Body.String())
	}
	register(t, b, "taken", "password")

	// a new Google account: nothing is created until the member confirms
	w, result := googleComplete(t, b, "/api/auth/google/start", "", "g-1|gina@example.com")
	if c := completion(t, w); c.Result != "signup" || c.Email != "gina@example.com" || c.User != nil {
		t.Fatalf("complete: %+v", c)
	}
	if cookieValue(w, sessionCookie) != "" {
		t.Fatal("a session before the account exists")
	}
	cookies := []*http.Cookie{result}
	expectStatus(t, googleRequest(t, b, http.MethodPost, "/api/auth/google/signup", "", cookies, model.RequestGoogleSignup{Username: " "}), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, googleRequest(t, b, http.MethodPost, "/api/auth/google/signup", "", cookies, model.RequestGoogleSignup{Username: "Taken"}), http.StatusConflict, model.ErrCodeUsernameTaken)
	w = googleRequest(t, b, http.MethodPost, "/api/auth/google/signup", "", cookies, model.RequestGoogleSignup{Username: "gina", DisplayName: "Gina W"})
	expectStatus(t, w, http.StatusCreated, "")
	gina := authResponse(t, w)
	if gina.User.Username != "gina" || gina.User.DisplayName != "Gina W" || gina.User.HasPassword {
		t.Fatalf("signed up: %+v", gina.User)
	}
	if c := cookieOf(w, googleResultCookie); c == nil || c.MaxAge >= 0 {
		t.Fatal("sign-up did not use up the result cookie")
	}
	// the used result cannot make a second account (the browser dropped the
	// cookie; a copy of it finds the Google account linked now)
	expectStatus(t, googleRequest(t, b, http.MethodPost, "/api/auth/google/signup", "", cookies, model.RequestGoogleSignup{Username: "gina2"}), http.StatusConflict, model.ErrCodeGoogleLinkedElsewhere)

	if m := signInMethods(t, b, gina.Token); m.HasPassword || m.Google == nil || m.Google.Email != "gina@example.com" {
		t.Fatalf("methods: %+v", m)
	}

	// the next Google sign-in signs straight in
	w, _ = googleComplete(t, b, "/api/auth/google/start", "", "g-1|gina@example.com")
	if c := completion(t, w); c.Result != "signedIn" || c.User == nil || c.User.ID != gina.User.ID {
		t.Fatalf("sign in: %+v", c)
	}
	session := sessionOf(t, w)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", session, nil), http.StatusOK, "")

	// no password: password sign-in fails, then the member sets one (no
	// current password needed) and both work
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/login", "", model.RequestLogin{Username: "gina", Password: "anything"}), http.StatusUnauthorized, model.ErrCodeInvalidCredentials)
	w = doRequest(t, b, http.MethodPut, "/api/me/password", session, model.RequestChangePassword{NewPassword: "new-password"})
	expectStatus(t, w, http.StatusOK, "")
	login(t, b, "gina", "new-password")
	w, _ = googleComplete(t, b, "/api/auth/google/start", "", "g-1|gina@example.com")
	if c := completion(t, w); c.Result != "signedIn" {
		t.Fatalf("Google after setting a password: %+v", c)
	}
	// with a password, the current one is required again
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/me/password", authResponse(t, w).Token, model.RequestChangePassword{NewPassword: "another-one"}), http.StatusBadRequest, model.ErrCodeWrongPassword)
}

func TestGoogleSignupCancel(t *testing.T) {
	b, _ := newGoogleBackend(t)
	w, result := googleComplete(t, b, "/api/auth/google/start", "", "g-1")
	if c := completion(t, w); c.Result != "signup" {
		t.Fatalf("complete: %+v", c)
	}
	w = googleRequest(t, b, http.MethodDelete, "/api/auth/google/signup", "", []*http.Cookie{result}, nil)
	expectStatus(t, w, http.StatusNoContent, "")
	if c := cookieOf(w, googleResultCookie); c == nil || c.MaxAge >= 0 {
		t.Fatal("cancel kept the result cookie")
	}
	// no cookie: expired
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/auth/google/signup", "", model.RequestGoogleSignup{Username: "x"}), http.StatusNotFound, model.ErrCodeGoogleExpired)
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/auth/google/complete", "", nil), http.StatusNotFound, model.ErrCodeGoogleExpired)
}

func TestGoogleLinkAndUnlink(t *testing.T) {
	b, _ := newGoogleBackend(t)
	ann := register(t, b, "ann", "password")
	ben := register(t, b, "ben", "password")

	// linking needs a session
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/me/sign-in-methods/google", "", nil), http.StatusUnauthorized, "")

	w, _ := googleComplete(t, b, "/api/me/sign-in-methods/google", ann.Token, "g-ann|ann@example.com")
	if c := completion(t, w); c.Result != "linked" {
		t.Fatalf("link: %+v", c)
	}
	if m := signInMethods(t, b, ann.Token); !m.HasPassword || m.Google == nil || m.Google.Email != "ann@example.com" {
		t.Fatalf("methods: %+v", m)
	}
	// linking the same Google account again is fine
	w, _ = googleComplete(t, b, "/api/me/sign-in-methods/google", ann.Token, "g-ann|ann@example.com")
	if c := completion(t, w); c.Result != "linked" {
		t.Fatalf("relink: %+v", c)
	}
	// Google signs in to ann now
	w, _ = googleComplete(t, b, "/api/auth/google/start", "", "g-ann")
	if c := completion(t, w); c.Result != "signedIn" || c.User.ID != ann.User.ID {
		t.Fatalf("sign in: %+v", c)
	}

	// another Google account for ann: refused
	w, _ = googleComplete(t, b, "/api/me/sign-in-methods/google", ann.Token, "g-other")
	expectStatus(t, w, http.StatusConflict, model.ErrCodeGoogleAlreadyLinked)
	// ann's Google account for ben: refused
	w, _ = googleComplete(t, b, "/api/me/sign-in-methods/google", ben.Token, "g-ann")
	expectStatus(t, w, http.StatusConflict, model.ErrCodeGoogleLinkedElsewhere)

	// a link started by ann cannot be finished by ben
	w = googleCallback(t, b, "/api/me/sign-in-methods/google", ann.Token, "g-x")
	expectGoogleRedirect(t, w, "")
	w = googleRequest(t, b, http.MethodPost, "/api/auth/google/complete", ben.Token, []*http.Cookie{cookieOf(w, googleResultCookie)}, nil)
	expectStatus(t, w, http.StatusNotFound, model.ErrCodeGoogleExpired)
	if m := signInMethods(t, b, ben.Token); m.Google != nil {
		t.Fatalf("ben got linked: %+v", m)
	}

	// unlink
	expectStatus(t, doRequest(t, b, http.MethodDelete, "/api/me/sign-in-methods/google", ann.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodDelete, "/api/me/sign-in-methods/google", ann.Token, nil), http.StatusNotFound, model.ErrCodeGoogleNotLinked)
	w, _ = googleComplete(t, b, "/api/auth/google/start", "", "g-ann")
	if c := completion(t, w); c.Result != "signup" {
		t.Fatalf("after unlinking: %+v", c)
	}
}

func TestGoogleUnlinkLastSignInMethod(t *testing.T) {
	b, _ := newGoogleBackend(t)
	w, result := googleComplete(t, b, "/api/auth/google/start", "", "g-1")
	completion(t, w)
	w = googleRequest(t, b, http.MethodPost, "/api/auth/google/signup", "", []*http.Cookie{result}, model.RequestGoogleSignup{Username: "gina"})
	expectStatus(t, w, http.StatusCreated, "")
	gina := authResponse(t, w)
	expectStatus(t, doRequest(t, b, http.MethodDelete, "/api/me/sign-in-methods/google", gina.Token, nil), http.StatusConflict, model.ErrCodeLastSignInMethod)
	if m := signInMethods(t, b, gina.Token); m.Google == nil {
		t.Fatal("the only sign-in method was removed")
	}
}

func TestGoogleCallbackErrors(t *testing.T) {
	b, _ := newGoogleBackend(t)

	// no state cookie, or a state that doesn't match
	expectGoogleRedirect(t, doRequest(t, b, http.MethodGet, "/api/auth/google/callback?code=x&state=y", "", nil), model.ErrCodeGoogleExpired)
	w := googleRequest(t, b, http.MethodPost, "/api/auth/google/start", "", nil, nil)
	state := cookieOf(w, googleStateCookie)
	expectGoogleRedirect(t, googleRequest(t, b, http.MethodGet, "/api/auth/google/callback?code=x&state=wrong", "", []*http.Cookie{state}, nil), model.ErrCodeGoogleExpired)
	// a forged state cookie
	forged := &http.Cookie{Name: googleStateCookie, Value: state.Value + "x"}
	expectGoogleRedirect(t, googleRequest(t, b, http.MethodGet, "/api/auth/google/callback?code=x&state=y", "", []*http.Cookie{forged}, nil), model.ErrCodeGoogleExpired)

	// the member cancels at Google
	expectGoogleRedirect(t, googleCallback(t, b, "/api/auth/google/start", "", "deny"), model.ErrCodeGoogleCancelled)
	// an ID token with another nonce
	expectGoogleRedirect(t, googleCallback(t, b, "/api/auth/google/start", "", "g-1|a@b.c|badnonce"), model.ErrCodeGoogleFailed)

	// a tampered result cookie
	w, result := googleComplete(t, b, "/api/auth/google/start", "", "g-1")
	completion(t, w)
	tampered := &http.Cookie{Name: googleResultCookie, Value: strings.Replace(result.Value, ".", "x.", 1)}
	expectStatus(t, googleRequest(t, b, http.MethodPost, "/api/auth/google/complete", "", []*http.Cookie{tampered}, nil), http.StatusNotFound, model.ErrCodeGoogleExpired)
	// a state cookie is not a result cookie (each is sealed for its purpose)
	asResult := &http.Cookie{Name: googleResultCookie, Value: state.Value}
	expectStatus(t, googleRequest(t, b, http.MethodPost, "/api/auth/google/complete", "", []*http.Cookie{asResult}, nil), http.StatusNotFound, model.ErrCodeGoogleExpired)
}

func TestGoogleUnreachable(t *testing.T) {
	b, m := newGoogleBackend(t)
	m.srv.Close()
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/auth/google/start", "", nil), http.StatusBadGateway, model.ErrCodeGoogleFailed)
}

func TestGoogleSignInDisabledAccount(t *testing.T) {
	b, _ := newGoogleBackend(t)
	w, result := googleComplete(t, b, "/api/auth/google/start", "", "g-1")
	completion(t, w)
	w = googleRequest(t, b, http.MethodPost, "/api/auth/google/signup", "", []*http.Cookie{result}, model.RequestGoogleSignup{Username: "gina"})
	gina := authResponse(t, w)
	admin := login(t, b, "admin", "0000")
	if _, errDetail := b.Processor.AdminSetUserStatus(admin.User.ID, gina.User.ID, true); errDetail != nil {
		t.Fatal(errDetail.Detail)
	}
	w, _ = googleComplete(t, b, "/api/auth/google/start", "", "g-1")
	expectStatus(t, w, http.StatusForbidden, model.ErrCodeAccountDisabled)
	if cookieValue(w, sessionCookie) != "" {
		t.Fatal("a disabled account got a session")
	}
}

func TestGoogleDuringMaintenance(t *testing.T) {
	b, _ := newGoogleBackend(t)
	ann := register(t, b, "ann", "password")
	w, result := googleComplete(t, b, "/api/auth/google/start", "", "g-1")
	completion(t, w)
	// a link started before the lock
	w = googleCallback(t, b, "/api/me/sign-in-methods/google", ann.Token, "g-ann")
	expectGoogleRedirect(t, w, "")
	linkResult := cookieOf(w, googleResultCookie)
	admin := login(t, b, "admin", "0000")
	if _, errDetail := b.Processor.LockMaintenanceNow(&admin.User, nil); errDetail != nil {
		t.Fatal(errDetail.Detail)
	}

	// signing up writes: locked
	expectStatus(t, googleRequest(t, b, http.MethodPost, "/api/auth/google/signup", "", []*http.Cookie{result}, model.RequestGoogleSignup{Username: "gina"}), http.StatusServiceUnavailable, model.ErrCodeMaintenance)
	// linking too: it can't start, and one started before can't finish
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/me/sign-in-methods/google", ann.Token, nil), http.StatusServiceUnavailable, model.ErrCodeMaintenance)
	w = googleRequest(t, b, http.MethodPost, "/api/auth/google/complete", ann.Token, []*http.Cookie{linkResult}, nil)
	expectStatus(t, w, http.StatusServiceUnavailable, model.ErrCodeMaintenance)
	if m, _ := b.Processor.SignInMethods(ann.User.ID); m == nil || m.Google != nil {
		t.Fatalf("linked while locked: %+v", m)
	}
}

func TestGoogleSignInDuringMaintenance(t *testing.T) {
	b, _ := newGoogleBackend(t)
	ann := register(t, b, "ann", "password")
	w, _ := googleComplete(t, b, "/api/me/sign-in-methods/google", ann.Token, "g-ann")
	completion(t, w)
	admin := login(t, b, "admin", "0000")
	if _, errDetail := b.Processor.LockMaintenanceNow(&admin.User, nil); errDetail != nil {
		t.Fatal(errDetail.Detail)
	}
	// like a password sign-in, Google sign-in works while locked
	w, _ = googleComplete(t, b, "/api/auth/google/start", "", "g-ann")
	if c := completion(t, w); c.Result != "signedIn" {
		t.Fatalf("sign in while locked: %+v", c)
	}
}

func TestGoogleSealedCookieExpires(t *testing.T) {
	b, _ := newGoogleBackend(t)
	v, err := b.seal(googleResultCookie, -time.Second, googleResult{Subject: "g"})
	if err != nil {
		t.Fatal(err)
	}
	var r googleResult
	if b.unseal(googleResultCookie, v, &r) {
		t.Fatal("an expired value unsealed")
	}
	v, _ = b.seal(googleResultCookie, time.Minute, googleResult{Subject: "g"})
	if !b.unseal(googleResultCookie, v, &r) || r.Subject != "g" || b.unseal(googleStateCookie, v, &r) {
		t.Fatal("seal round trip / purpose check")
	}
}
