package internal

import (
	"backend/internal/processor"
	"backend/model"
	"net/http"
	"net/url"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// public Google sign-in routes (apiGroup); see google.go for the flow
func (b *backend) getGoogleRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetAuthProviders",
			Method:      http.MethodGet,
			Pattern:     "/auth/providers",
			HandlerFunc: withLogging("GetAuthProviders", b.AccLog, b.handleGetAuthProviders),
		},
		{
			Name:        "StartGoogleSignIn",
			Method:      http.MethodPost,
			Pattern:     "/auth/google/start",
			HandlerFunc: withLogging("StartGoogleSignIn", b.AccLog, b.handleStartGoogleSignIn),
		},
		{
			Name:        "GoogleCallback",
			Method:      http.MethodGet,
			Pattern:     "/auth/google/callback",
			HandlerFunc: withLogging("GoogleCallback", b.AccLog, b.handleGoogleCallback),
		},
		{
			Name:        "CompleteGoogleSignIn",
			Method:      http.MethodPost,
			Pattern:     "/auth/google/complete",
			HandlerFunc: withLogging("CompleteGoogleSignIn", b.AccLog, b.handleCompleteGoogleSignIn),
		},
		{
			Name:        "GoogleSignup",
			Method:      http.MethodPost,
			Pattern:     "/auth/google/signup",
			HandlerFunc: withLogging("GoogleSignup", b.AccLog, b.handleGoogleSignup),
		},
		{
			Name:        "CancelGoogleSignup",
			Method:      http.MethodDelete,
			Pattern:     "/auth/google/signup",
			HandlerFunc: withLogging("CancelGoogleSignup", b.AccLog, b.handleCancelGoogleSignup),
		},
	}
}

// signed-in routes (authGroup): the account's sign-in methods
func (b *backend) getSignInMethodRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetSignInMethods",
			Method:      http.MethodGet,
			Pattern:     "/me/sign-in-methods",
			HandlerFunc: withLogging("GetSignInMethods", b.AccLog, b.handleGetSignInMethods),
		},
		{
			Name:        "StartGoogleLink",
			Method:      http.MethodPost,
			Pattern:     "/me/sign-in-methods/google",
			HandlerFunc: withLogging("StartGoogleLink", b.AccLog, b.handleStartGoogleLink),
		},
		{
			Name:        "UnlinkGoogle",
			Method:      http.MethodDelete,
			Pattern:     "/me/sign-in-methods/google",
			HandlerFunc: withLogging("UnlinkGoogle", b.AccLog, b.handleUnlinkGoogle),
		},
	}
}

func (b *backend) handleGetAuthProviders(c *gin.Context) {
	c.JSON(http.StatusOK, model.AuthProviders{Google: b.google != nil})
}

// startGoogle sets the state cookie for s and answers Google's sign-in URL.
func (b *backend) startGoogle(c *gin.Context, s *googleState) {
	if b.google == nil {
		abortWithError(c, errGoogleDisabled())
		return
	}
	s.State, s.Nonce, s.Verifier = randomToken(24), randomToken(24), randomToken(48)
	authURL, err := b.google.authURL(c.Request.Context(), s)
	if err != nil {
		b.AccLog.Errorf("Google sign-in: %v", err)
		abortWithError(c, errGoogleFailed())
		return
	}
	value, err := b.seal(googleStateCookie, googleStateTTL, s)
	if err != nil {
		b.AccLog.Errorf("Google sign-in: seal the state: %v", err)
		abortWithError(c, errGoogleFailed())
		return
	}
	b.setGoogleCookie(c, googleStateCookie, value, googleStateTTL)
	c.JSON(http.StatusOK, model.AuthRedirect{URL: authURL})
}

// handleStartGoogleSignIn starts signing in (or signing up) with Google.
// Counted like a password sign-in attempt (per client IP).
func (b *backend) handleStartGoogleSignIn(c *gin.Context) {
	if ok, wait := b.limits.loginIP.allow(c.ClientIP()); !ok {
		abortTooManyRequests(c, wait)
		return
	}
	b.startGoogle(c, &googleState{Mode: googleModeSignIn})
}

// handleStartGoogleLink starts linking a Google account to the signed-in
// account.
func (b *backend) handleStartGoogleLink(c *gin.Context) {
	user := currentUser(c)
	tokenVersion, errDetail := b.Processor.GoogleLinkVersion(user.ID)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	b.startGoogle(c, &googleState{Mode: googleModeLink, UserID: user.ID, TokenVersion: tokenVersion})
}

// redirectGoogle sends the browser to the page that finishes the sign-in,
// with an error code when it failed already.
func (b *backend) redirectGoogle(c *gin.Context, code model.ErrorCode) {
	target := googlePage
	if code != "" {
		target += "?error=" + url.QueryEscape(string(code))
	}
	c.Redirect(http.StatusFound, target)
}

// handleGoogleCallback is where Google sends the browser back: it checks
// the answer against the state cookie, verifies the Google account and
// keeps it in the result cookie for the finishing page. It never answers
// JSON: the browser is navigating, so errors go to the page as ?error=.
func (b *backend) handleGoogleCallback(c *gin.Context) {
	if b.google == nil {
		b.redirectGoogle(c, model.ErrCodeGoogleDisabled)
		return
	}
	var s googleState
	ok := b.readGoogleCookie(c, googleStateCookie, &s)
	// one use only
	b.setGoogleCookie(c, googleStateCookie, "", -1)
	if !ok || !constantTimeEqual(c.Query("state"), s.State) {
		b.AccLog.Warnf("Google callback from %s refused: missing, expired or mismatched state", c.ClientIP())
		b.redirectGoogle(c, model.ErrCodeGoogleExpired)
		return
	}
	if errParam := c.Query("error"); errParam != "" {
		if errParam == "access_denied" {
			b.redirectGoogle(c, model.ErrCodeGoogleCancelled)
			return
		}
		b.AccLog.Warnf("Google answered error %q", errParam)
		b.redirectGoogle(c, model.ErrCodeGoogleFailed)
		return
	}
	code := c.Query("code")
	if code == "" {
		b.redirectGoogle(c, model.ErrCodeGoogleFailed)
		return
	}
	subject, email, err := b.google.exchange(c.Request.Context(), &s, code)
	if err != nil {
		b.AccLog.Warnf("Google sign-in from %s failed: %v", c.ClientIP(), err)
		b.redirectGoogle(c, model.ErrCodeGoogleFailed)
		return
	}
	value, err := b.seal(googleResultCookie, googleResultTTL, googleResult{
		Subject: subject, Email: email, Mode: s.Mode, UserID: s.UserID, TokenVersion: s.TokenVersion,
	})
	if err != nil {
		b.AccLog.Errorf("Google sign-in: seal the result: %v", err)
		b.redirectGoogle(c, model.ErrCodeGoogleFailed)
		return
	}
	b.setGoogleCookie(c, googleResultCookie, value, googleResultTTL)
	b.redirectGoogle(c, "")
}

// googleCompletion is the answer of POST /api/auth/google/complete.
type googleCompletion struct {
	// signedIn (user is set), signup (email is set: the page asks before
	// creating an account) or linked
	Result string      `json:"result"`
	User   *model.User `json:"user,omitempty"`
	Email  string      `json:"email,omitempty"`
}

// handleCompleteGoogleSignIn finishes what the callback verified: signs in
// the linked account, links it (the signed-in account must be the one that
// started), or answers "signup" for a Google account linked to none. The
// result cookie is used up, except for "signup", which still needs it.
func (b *backend) handleCompleteGoogleSignIn(c *gin.Context) {
	var r googleResult
	if !b.readGoogleCookie(c, googleResultCookie, &r) {
		abortWithError(c, errGoogleExpired())
		return
	}
	g := processor.GoogleIdentity{Subject: r.Subject, Email: r.Email}

	if r.Mode == googleModeLink {
		// linking writes: not while the platform is locked
		done, ok := b.Processor.EnterRequest()
		if !ok {
			abortWithError(c, errMaintenance())
			return
		}
		defer done()
		user, errDetail := b.userFromRequest(c)
		if errDetail == nil && user.ID != r.UserID {
			errDetail = errGoogleExpired()
		}
		if errDetail == nil {
			errDetail = b.checkCsrf(c, user.ID)
		}
		if errDetail == nil {
			errDetail = b.Processor.LinkGoogle(r.UserID, r.TokenVersion, g)
		}
		b.setGoogleCookie(c, googleResultCookie, "", -1)
		if errDetail != nil {
			abortWithError(c, errDetail)
			return
		}
		c.JSON(http.StatusOK, googleCompletion{Result: "linked"})
		return
	}

	response, found, errDetail := b.Processor.GoogleSignIn(g)
	if errDetail != nil {
		b.setGoogleCookie(c, googleResultCookie, "", -1)
		abortWithError(c, errDetail)
		return
	}
	if !found {
		c.JSON(http.StatusOK, googleCompletion{Result: "signup", Email: r.Email})
		return
	}
	b.setGoogleCookie(c, googleResultCookie, "", -1)
	b.startSession(c, response)
	c.JSON(http.StatusOK, googleCompletion{Result: "signedIn", User: &response.User})
}

// handleGoogleSignup creates the account of a Google sign-in that
// completed as "signup", with the username the member picked. Rate limited
// like POST /api/register.
func (b *backend) handleGoogleSignup(c *gin.Context) {
	var req model.RequestGoogleSignup
	if err := c.ShouldBindJSON(&req); err != nil {
		abortWithError(c, errBadRequest("Invalid request"))
		return
	}
	var r googleResult
	if !b.readGoogleCookie(c, googleResultCookie, &r) || r.Mode != googleModeSignIn {
		abortWithError(c, errGoogleExpired())
		return
	}

	ip := c.ClientIP()
	if ok, wait := b.limits.registerIP.allow(ip); !ok {
		b.AccLog.Warnf("Google sign-up from %s refused: too many attempts", ip)
		abortTooManyRequests(c, wait)
		return
	}
	if ok, wait := b.limits.registerTaken.allow(ip); !ok {
		b.AccLog.Warnf("Google sign-up from %s refused: too many taken usernames", ip)
		abortTooManyRequests(c, wait)
		return
	}

	response, errDetail := b.Processor.GoogleSignup(processor.GoogleIdentity{Subject: r.Subject, Email: r.Email}, &req)
	if errDetail == nil || errDetail.Code != model.ErrCodeUsernameTaken {
		b.limits.registerTaken.undo(ip)
	}
	if errDetail != nil {
		if errDetail.Code == model.ErrCodeGoogleLinkedElsewhere {
			b.setGoogleCookie(c, googleResultCookie, "", -1)
		}
		abortWithError(c, errDetail)
		return
	}
	b.setGoogleCookie(c, googleResultCookie, "", -1)
	b.startSession(c, response)
	c.JSON(http.StatusCreated, response)
}

// handleCancelGoogleSignup drops a waiting Google sign-up.
func (b *backend) handleCancelGoogleSignup(c *gin.Context) {
	b.setGoogleCookie(c, googleResultCookie, "", -1)
	c.Status(http.StatusNoContent)
}

func (b *backend) handleGetSignInMethods(c *gin.Context) {
	methods, errDetail := b.Processor.SignInMethods(currentUser(c).ID)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, methods)
}

func (b *backend) handleUnlinkGoogle(c *gin.Context) {
	if errDetail := b.Processor.UnlinkGoogle(currentUser(c).ID); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}
