package internal

import (
	"backend/model"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// The browser session lives in cookies, never in JavaScript:
//   - sessionCookie: the sign-in JWT, HttpOnly, so a script (an XSS) can't
//     read it.
//   - csrfCookie: the CSRF token, readable by the page. Every POST / PUT /
//     PATCH / DELETE under /api sends it back in the csrfHeader; another
//     site can neither read the cookie nor set the header.
//
// Both are SameSite=Strict, Path=/, and Secure when the client came over
// HTTPS (TLS here or X-Forwarded-Proto from a trusted proxy), so a plain
// http local run still works.
const (
	sessionCookie = "artemis_session"
	csrfCookie    = "artemis_csrf"
	csrfHeader    = "X-CSRF-Token"
)

func errCsrf() *model.ErrorDetail {
	return &model.ErrorDetail{
		HttpStatus: http.StatusForbidden,
		Code:       model.ErrCodeCsrfFailed,
		Detail:     "Missing or invalid CSRF token (send the " + csrfCookie + " cookie's value in the " + csrfHeader + " header)",
	}
}

// unsafeMethod reports whether method changes state, so it needs the CSRF
// header.
func unsafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	return true
}

// csrfToken is a random nonce plus an HMAC of it bound to the user, so a
// token minted for one account (e.g. an attacker's own) never passes for
// another.
func (b *backend) csrfToken(userID string) string {
	nonce := make([]byte, 18)
	if _, err := rand.Read(nonce); err != nil {
		panic(err) // crypto/rand never fails on supported platforms
	}
	n := base64.RawURLEncoding.EncodeToString(nonce)
	return n + "." + b.csrfMac(userID, n)
}

func (b *backend) csrfMac(userID, nonce string) string {
	mac := hmac.New(sha256.New, []byte(b.jwt.secret))
	mac.Write([]byte("csrf\x00" + userID + "\x00" + nonce))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// validCsrf reports whether token was minted by csrfToken for userID.
func (b *backend) validCsrf(userID, token string) bool {
	nonce, sum, ok := strings.Cut(token, ".")
	if !ok || nonce == "" || sum == "" {
		return false
	}
	return hmac.Equal([]byte(sum), []byte(b.csrfMac(userID, nonce)))
}

// csrfMatches reports whether the request sends its CSRF cookie back in the
// header (double submit), returning the token.
func csrfMatches(c *gin.Context) (string, bool) {
	header := c.GetHeader(csrfHeader)
	cookie, err := c.Cookie(csrfCookie)
	if header == "" || err != nil || cookie == "" {
		return "", false
	}
	return cookie, subtle.ConstantTimeCompare([]byte(header), []byte(cookie)) == 1
}

// csrfHeaderMiddleware runs on every /api route: a state-changing request
// must carry the CSRF header (any value before sign-in). An HTML form on
// another site can't set a header, and a script on another site would need
// a CORS preflight this server never grants. Signed-in requests are checked
// further, against the cookie and the user, in the auth middleware.
func csrfHeaderMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if unsafeMethod(c.Request.Method) && strings.TrimSpace(c.GetHeader(csrfHeader)) == "" {
			abortWithError(c, errCsrf())
			return
		}
		c.Next()
	}
}

// checkCsrf is the signed-in check: header and cookie match and the token
// belongs to userID.
func (b *backend) checkCsrf(c *gin.Context, userID string) *model.ErrorDetail {
	if !unsafeMethod(c.Request.Method) {
		return nil
	}
	token, ok := csrfMatches(c)
	if !ok || !b.validCsrf(userID, token) {
		return errCsrf()
	}
	return nil
}

// setCookie writes one session cookie; maxAge < 0 deletes it.
func (b *backend) setCookie(c *gin.Context, name, value, path string, maxAge time.Duration, httpOnly bool) {
	cookie := &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		HttpOnly: httpOnly,
		Secure:   b.proxies.isHTTPS(c),
		SameSite: http.SameSiteStrictMode,
	}
	if maxAge < 0 {
		cookie.MaxAge = -1
		cookie.Expires = time.Unix(0, 0)
	} else {
		cookie.MaxAge = int(maxAge / time.Second)
		cookie.Expires = time.Now().Add(maxAge)
	}
	http.SetCookie(c.Writer, cookie)
}

// startSession puts a freshly issued session in the cookies: the JWT and a
// new CSRF token for its user.
func (b *backend) startSession(c *gin.Context, response *model.AuthResponse) {
	b.setCookie(c, sessionCookie, response.Token, "/", b.jwt.expiresIn, true)
	b.setCookie(c, csrfCookie, b.csrfToken(response.User.ID), "/", b.jwt.expiresIn, false)
}

// endSession deletes the session cookies.
func (b *backend) endSession(c *gin.Context) {
	b.setCookie(c, sessionCookie, "", "/", -1, true)
	b.setCookie(c, csrfCookie, "", "/", -1, false)
}
