package integrationtest

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

// Google sign-in against the stand-in (mockgoogle/): its authorize endpoint
// signs in whoever login_hint names ("<subject>|<email>"; "deny" cancels).
// These requests go out with net/http, not Do: the callback answers a
// redirect whose cookies must be kept, not followed.

const (
	googleStateCookie  = "artemis_google_state"
	googleResultCookie = "artemis_google_result"
)

// GoogleURL is the Google stand-in as the tests reach it.
func GoogleURL() string {
	if u := os.Getenv("ARTEMIS_GOOGLE_URL"); u != "" {
		return u
	}
	return "http://localhost:18099"
}

var noRedirect = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// rawRequest sends a request to the stack as a browser: token is a session
// handle (see SessionOf) or "", extra are more cookies (the Google ones).
// Redirects are not followed.
func rawRequest(t *testing.T, method, path, token string, extra []*http.Cookie, body any) *Response {
	t.Helper()
	var data []byte
	headers := map[string]string{}
	if body != nil {
		var err error
		if data, err = json.Marshal(body); err != nil {
			t.Fatal(err)
		}
		headers["Content-Type"] = "application/json"
	}
	sessionHeaders(headers, path, token)
	req, err := http.NewRequest(method, BaseURL()+path, bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	for _, c := range extra {
		if c != nil {
			req.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
		}
	}
	resp, err := noRedirect.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return &Response{Status: resp.StatusCode, Header: resp.Header, Body: b}
}

// googleCallback runs a Google sign-in up to the callback: start at
// startPath (as token), the stand-in signs in hint, then the callback.
func googleCallback(t *testing.T, startPath, token, hint string) *Response {
	t.Helper()
	r := rawRequest(t, http.MethodPost, startPath, token, nil, nil)
	Expect(t, r, http.StatusOK, "")
	var start struct {
		URL string `json:"url"`
	}
	r.JSON(t, &start)
	state := r.Cookie(googleStateCookie)
	if state == nil || !state.HttpOnly || state.SameSite != http.SameSiteLaxMode || state.Path != "/api/auth/google" {
		t.Fatalf("state cookie: %+v", state)
	}

	// the backend reaches the stand-in at http://google:9000, the tests at
	// GoogleURL()
	authURL, err := url.Parse(start.URL)
	if err != nil || authURL.Host != "google:9000" {
		t.Fatalf("auth URL %q", start.URL)
	}
	base, _ := url.Parse(GoogleURL())
	authURL.Scheme, authURL.Host = base.Scheme, base.Host
	q := authURL.Query()
	q.Set("login_hint", hint)
	authURL.RawQuery = q.Encode()
	resp, err := noRedirect.Get(authURL.String())
	if err != nil {
		t.Fatalf("Google stand-in: %v", err)
	}
	_ = resp.Body.Close()
	back, err := url.Parse(resp.Header.Get("Location"))
	if err != nil || back.Path != "/api/auth/google/callback" {
		t.Fatalf("Google sent the browser to %q (%d)", resp.Header.Get("Location"), resp.StatusCode)
	}
	return rawRequest(t, http.MethodGet, back.RequestURI(), "", []*http.Cookie{state}, nil)
}

// expectFinishPage checks the callback sent the browser to /auth/google,
// with ?error=code when code is not "".
func expectFinishPage(t *testing.T, r *Response, code string) {
	t.Helper()
	want := "/auth/google"
	if code != "" {
		want += "?error=" + code
	}
	if r.Status != http.StatusFound || r.Header.Get("Location") != want {
		t.Fatalf("callback: %d to %q, want %q", r.Status, r.Header.Get("Location"), want)
	}
}

type googleCompletion struct {
	Result string `json:"result"`
	Email  string `json:"email"`
	User   *User  `json:"user"`
}

// googleComplete runs a whole Google sign-in and POST complete; it returns
// the answer and the result cookie.
func googleComplete(t *testing.T, startPath, token, hint string) (*Response, *http.Cookie) {
	t.Helper()
	r := googleCallback(t, startPath, token, hint)
	expectFinishPage(t, r, "")
	result := r.Cookie(googleResultCookie)
	if result == nil || !result.HttpOnly || result.SameSite != http.SameSiteLaxMode {
		t.Fatalf("result cookie: %+v", result)
	}
	return rawRequest(t, http.MethodPost, "/api/auth/google/complete", token, []*http.Cookie{result}, nil), result
}

func decodeCompletion(t *testing.T, r *Response) googleCompletion {
	t.Helper()
	Expect(t, r, http.StatusOK, "")
	var c googleCompletion
	r.JSON(t, &c)
	return c
}

type signInMethods struct {
	HasPassword bool `json:"hasPassword"`
	Google      *struct {
		Email string `json:"email"`
	} `json:"google"`
}

func getSignInMethods(t *testing.T, token string) signInMethods {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/me/sign-in-methods", token, nil)
	Expect(t, r, http.StatusOK, "")
	var m signInMethods
	r.JSON(t, &m)
	return m
}

// googleSignup signs up a new Google account (subject) as username.
func googleSignup(t *testing.T, subject, username string) AuthResponse {
	t.Helper()
	r, result := googleComplete(t, "/api/auth/google/start", "", subject+"|"+subject+"@example.com")
	if c := decodeCompletion(t, r); c.Result != "signup" {
		t.Fatalf("complete: %+v", c)
	}
	r = rawRequest(t, http.MethodPost, "/api/auth/google/signup", "", []*http.Cookie{result}, map[string]string{"username": username})
	Expect(t, r, http.StatusCreated, "")
	return r.Auth(t)
}

func TestGoogleProviders(t *testing.T) {
	r := Do(t, http.MethodGet, "/api/auth/providers", "", nil)
	Expect(t, r, http.StatusOK, "")
	if strings.TrimSpace(string(r.Body)) != `{"google":true}` {
		t.Fatalf("providers: %s", r.Body)
	}
}

func TestGoogleSignupAsksFirst(t *testing.T) {
	sub := UniqueName("g")
	taken := UniqueName("taken")
	Register(t, taken, "password1")

	r, result := googleComplete(t, "/api/auth/google/start", "", sub+"|"+sub+"@example.com")
	c := decodeCompletion(t, r)
	if c.Result != "signup" || c.Email != sub+"@example.com" || c.User != nil || r.Cookie(SessionCookie) != nil {
		t.Fatalf("a new Google account must be offered, not created: %+v", c)
	}
	cookies := []*http.Cookie{result}
	Expect(t, rawRequest(t, http.MethodPost, "/api/auth/google/signup", "", cookies, map[string]string{"username": strings.ToUpper(taken)}), http.StatusConflict, "USERNAME_TAKEN")
	Expect(t, rawRequest(t, http.MethodPost, "/api/auth/google/signup", "", cookies, map[string]string{"username": ""}), http.StatusBadRequest, "INVALID_REQUEST")

	username := UniqueName("gina")
	r = rawRequest(t, http.MethodPost, "/api/auth/google/signup", "", cookies, map[string]string{"username": username, "displayName": "Gina"})
	Expect(t, r, http.StatusCreated, "")
	gina := r.Auth(t)
	if gina.User.Username != username || gina.User.DisplayName != "Gina" {
		t.Fatalf("signed up: %+v", gina.User)
	}
	if m := getSignInMethods(t, gina.Token); m.HasPassword || m.Google == nil || m.Google.Email != sub+"@example.com" {
		t.Fatalf("methods: %+v", m)
	}
	// the same Google account can't make a second account
	Expect(t, rawRequest(t, http.MethodPost, "/api/auth/google/signup", "", cookies, map[string]string{"username": UniqueName("again")}), http.StatusConflict, "GOOGLE_LINKED_ELSEWHERE")

	// next time Google signs straight in
	r, _ = googleComplete(t, "/api/auth/google/start", "", sub)
	if c := decodeCompletion(t, r); c.Result != "signedIn" || c.User == nil || c.User.ID != gina.User.ID {
		t.Fatalf("sign in: %+v", c)
	}
	Expect(t, Do(t, http.MethodGet, "/api/me", SessionOf(t, r), nil), http.StatusOK, "")

	// no password until the member sets one
	Expect(t, Do(t, http.MethodPost, "/api/login", "", map[string]string{"username": username, "password": "anything1"}), http.StatusUnauthorized, "INVALID_CREDENTIALS")
	Expect(t, Do(t, http.MethodPut, "/api/me/password", gina.Token, map[string]string{"newPassword": "new-password1"}), http.StatusOK, "")
	Login(t, username, "new-password1")
}

func TestGoogleSignupCancel(t *testing.T) {
	r, result := googleComplete(t, "/api/auth/google/start", "", UniqueName("g"))
	decodeCompletion(t, r)
	r = rawRequest(t, http.MethodDelete, "/api/auth/google/signup", "", []*http.Cookie{result}, nil)
	Expect(t, r, http.StatusNoContent, "")
	if c := r.Cookie(googleResultCookie); c == nil || c.MaxAge >= 0 {
		t.Fatalf("cancel kept the result cookie: %+v", c)
	}
	Expect(t, Do(t, http.MethodPost, "/api/auth/google/complete", "", nil), http.StatusNotFound, "GOOGLE_SIGN_IN_EXPIRED")
	Expect(t, Do(t, http.MethodPost, "/api/auth/google/signup", "", map[string]string{"username": "x"}), http.StatusNotFound, "GOOGLE_SIGN_IN_EXPIRED")
}

func TestGoogleLinkExistingAccount(t *testing.T) {
	ann := Register(t, UniqueName("ann"), "password1")
	ben := Register(t, UniqueName("ben"), "password1")
	annGoogle := UniqueName("g-ann")

	Expect(t, Do(t, http.MethodPost, "/api/me/sign-in-methods/google", "", nil), http.StatusUnauthorized, "")
	r, _ := googleComplete(t, "/api/me/sign-in-methods/google", ann.Token, annGoogle+"|ann@example.com")
	if c := decodeCompletion(t, r); c.Result != "linked" {
		t.Fatalf("link: %+v", c)
	}
	if m := getSignInMethods(t, ann.Token); !m.HasPassword || m.Google == nil || m.Google.Email != "ann@example.com" {
		t.Fatalf("methods: %+v", m)
	}
	// Google now signs in to the existing account
	r, _ = googleComplete(t, "/api/auth/google/start", "", annGoogle)
	if c := decodeCompletion(t, r); c.Result != "signedIn" || c.User.ID != ann.User.ID {
		t.Fatalf("sign in: %+v", c)
	}

	r, _ = googleComplete(t, "/api/me/sign-in-methods/google", ann.Token, UniqueName("g-other"))
	Expect(t, r, http.StatusConflict, "GOOGLE_ALREADY_LINKED")
	r, _ = googleComplete(t, "/api/me/sign-in-methods/google", ben.Token, annGoogle)
	Expect(t, r, http.StatusConflict, "GOOGLE_LINKED_ELSEWHERE")

	// a link ann started can't be finished in ben's session
	r = googleCallback(t, "/api/me/sign-in-methods/google", ann.Token, UniqueName("g-x"))
	expectFinishPage(t, r, "")
	Expect(t, rawRequest(t, http.MethodPost, "/api/auth/google/complete", ben.Token, []*http.Cookie{r.Cookie(googleResultCookie)}, nil), http.StatusNotFound, "GOOGLE_SIGN_IN_EXPIRED")

	// unlink
	Expect(t, Do(t, http.MethodDelete, "/api/me/sign-in-methods/google", ann.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodDelete, "/api/me/sign-in-methods/google", ann.Token, nil), http.StatusNotFound, "GOOGLE_NOT_LINKED")
	r, _ = googleComplete(t, "/api/auth/google/start", "", annGoogle)
	if c := decodeCompletion(t, r); c.Result != "signup" {
		t.Fatalf("after unlinking: %+v", c)
	}
}

func TestGoogleUnlinkLastSignInMethod(t *testing.T) {
	gina := googleSignup(t, UniqueName("g"), UniqueName("gina"))
	Expect(t, Do(t, http.MethodDelete, "/api/me/sign-in-methods/google", gina.Token, nil), http.StatusConflict, "LAST_SIGN_IN_METHOD")
	if m := getSignInMethods(t, gina.Token); m.Google == nil {
		t.Fatal("the only sign-in method was removed")
	}
}

func TestGoogleCallbackErrors(t *testing.T) {
	expectFinishPage(t, rawRequest(t, http.MethodGet, "/api/auth/google/callback?code=x&state=y", "", nil, nil), "GOOGLE_SIGN_IN_EXPIRED")
	r := rawRequest(t, http.MethodPost, "/api/auth/google/start", "", nil, nil)
	state := r.Cookie(googleStateCookie)
	expectFinishPage(t, rawRequest(t, http.MethodGet, "/api/auth/google/callback?code=x&state=wrong", "", []*http.Cookie{state}, nil), "GOOGLE_SIGN_IN_EXPIRED")
	expectFinishPage(t, googleCallback(t, "/api/auth/google/start", "", "deny"), "GOOGLE_SIGN_IN_CANCELLED")
	expectFinishPage(t, googleCallback(t, "/api/auth/google/start", "", UniqueName("g")+"|a@b.c|badnonce"), "GOOGLE_SIGN_IN_FAILED")
	// the start needs the CSRF header
	req, _ := http.NewRequest(http.MethodPost, BaseURL()+"/api/auth/google/start", nil)
	resp, err := noRedirect.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("start without the CSRF header: %d", resp.StatusCode)
	}
}

func TestGoogleDisabledAccount(t *testing.T) {
	sub := UniqueName("g")
	gina := googleSignup(t, sub, UniqueName("gina"))
	Expect(t, SetDisabled(t, AdminToken(t), gina.User.ID, true), http.StatusOK, "")
	r, _ := googleComplete(t, "/api/auth/google/start", "", sub)
	Expect(t, r, http.StatusForbidden, "ACCOUNT_DISABLED")
	if r.Cookie(SessionCookie) != nil {
		t.Fatal("a disabled account got a session")
	}
}
