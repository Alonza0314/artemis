package internal

import (
	"backend/model"
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// public account routes (apiGroup)
func (b *backend) getAccountRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "Register",
			Method:      http.MethodPost,
			Pattern:     "/register",
			HandlerFunc: withLogging("Register", b.AccLog, b.handleRegister),
		},
		{
			Name:        "Login",
			Method:      http.MethodPost,
			Pattern:     "/login",
			HandlerFunc: withLogging("Login", b.AccLog, b.handleLogin),
		},
		{
			Name:        "RefreshSession",
			Method:      http.MethodPost,
			Pattern:     "/auth/refresh",
			HandlerFunc: withLogging("RefreshSession", b.AccLog, b.handleRefresh),
		},
		{
			Name:        "Logout",
			Method:      http.MethodPost,
			Pattern:     "/logout",
			HandlerFunc: withLogging("Logout", b.AccLog, b.handleLogout),
		},
	}
}

// signed-in account routes (authGroup)
func (b *backend) getMeRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetMe",
			Method:      http.MethodGet,
			Pattern:     "/me",
			HandlerFunc: withLogging("GetMe", b.AccLog, b.handleGetMe),
		},
		{
			Name:        "UpdateMe",
			Method:      http.MethodPatch,
			Pattern:     "/me",
			HandlerFunc: withLogging("UpdateMe", b.AccLog, b.handleUpdateMe),
		},
		{
			Name:        "ChangePassword",
			Method:      http.MethodPut,
			Pattern:     "/me/password",
			HandlerFunc: withLogging("ChangePassword", b.AccLog, b.handleChangePassword),
		},
		{
			Name:        "LogoutAll",
			Method:      http.MethodPost,
			Pattern:     "/me/logout-all",
			HandlerFunc: withLogging("LogoutAll", b.AccLog, b.handleLogoutAll),
		},
		{
			Name:        "EnableAuthor",
			Method:      http.MethodPost,
			Pattern:     "/me/author",
			HandlerFunc: withLogging("EnableAuthor", b.AccLog, b.handleEnableAuthor),
		},
		{
			Name:        "DisableAuthor",
			Method:      http.MethodDelete,
			Pattern:     "/me/author",
			HandlerFunc: withLogging("DisableAuthor", b.AccLog, b.handleDisableAuthor),
		},
	}
}

func (b *backend) handleRegister(c *gin.Context) {
	var req model.RequestRegister
	if err := c.ShouldBindJSON(&req); err != nil {
		b.AccLog.Warnf("Invalid register request from %s: %v", c.ClientIP(), err)
		abortWithError(c, errBadRequest("Invalid request"))
		return
	}

	ip := c.ClientIP()
	if ok, wait := b.limits.registerIP.allow(ip); !ok {
		b.AccLog.Warnf("Register from %s refused: too many attempts", ip)
		abortTooManyRequests(c, wait)
		return
	}
	// USERNAME_TAKEN tells whether an account exists, so an IP only gets a
	// few of them: counted up front (parallel probes can't slip past),
	// taken back unless the name was taken
	if ok, wait := b.limits.registerTaken.allow(ip); !ok {
		b.AccLog.Warnf("Register from %s refused: too many taken usernames", ip)
		abortTooManyRequests(c, wait)
		return
	}

	response, errDetail := b.Processor.Register(&req)
	if errDetail == nil || errDetail.Code != model.ErrCodeUsernameTaken {
		b.limits.registerTaken.undo(ip)
	}
	if errDetail != nil {
		b.AccLog.Warnf("Register failed for %s: %s", ip, errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}

	b.startSession(c, response)
	c.JSON(http.StatusCreated, response)
}

func (b *backend) handleLogin(c *gin.Context) {
	var req model.RequestLogin
	if err := c.ShouldBindJSON(&req); err != nil {
		b.AccLog.Warnf("Invalid login request from %s: %v", c.ClientIP(), err)
		abortWithError(c, errBadRequest("Invalid request"))
		return
	}

	ip := c.ClientIP()
	if ok, wait := b.limits.loginIP.allow(ip); !ok {
		b.AccLog.Warnf("Login from %s refused: too many attempts from this IP", ip)
		abortTooManyRequests(c, wait)
		return
	}
	// counted before the password is checked, so parallel guesses cannot
	// slip past the limit; taken back below unless the password was wrong
	userKey := usernameKey(req.Username)
	if ok, wait := b.limits.loginUser.allow(userKey); !ok {
		b.AccLog.Warnf("Login for %q from %s refused: too many failed attempts for this username", userKey, ip)
		abortTooManyRequests(c, wait)
		return
	}

	response, errDetail := b.Processor.Login(&req)
	if errDetail != nil {
		if errDetail.Code != model.ErrCodeInvalidCredentials {
			b.limits.loginUser.undo(userKey)
		}
		b.AccLog.Warnf("Login failed for %s: %s", ip, errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	b.limits.loginUser.reset(userKey)

	b.startSession(c, response)
	c.JSON(http.StatusOK, response)
}

// handleLogout ends this browser's session (deletes its cookies); it needs
// no valid session, so it always answers 204.
func (b *backend) handleLogout(c *gin.Context) {
	b.endSession(c)
	c.Status(http.StatusNoContent)
}

func (b *backend) handleGetMe(c *gin.Context) {
	c.JSON(http.StatusOK, currentUser(c))
}

func (b *backend) handleUpdateMe(c *gin.Context) {
	var req model.RequestUpdateProfile
	if err := c.ShouldBindJSON(&req); err != nil {
		abortWithError(c, errBadRequest("Invalid request"))
		return
	}

	user, errDetail := b.Processor.UpdateProfile(currentUser(c).ID, &req)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}

	c.JSON(http.StatusOK, user)
}

func (b *backend) handleChangePassword(c *gin.Context) {
	var req model.RequestChangePassword
	if err := c.ShouldBindJSON(&req); err != nil {
		abortWithError(c, errBadRequest("Invalid request"))
		return
	}

	userID := currentUser(c).ID
	if ok, wait := b.limits.passwordUser.allow(userID); !ok {
		b.AccLog.Warnf("Change password for user %s refused: too many wrong current passwords", userID)
		abortTooManyRequests(c, wait)
		return
	}

	response, errDetail := b.Processor.ChangePassword(userID, &req)
	if errDetail != nil {
		if errDetail.Code != model.ErrCodeWrongPassword {
			b.limits.passwordUser.undo(userID)
		}
		abortWithError(c, errDetail)
		return
	}
	b.limits.passwordUser.reset(userID)

	b.startSession(c, response)
	c.JSON(http.StatusOK, response)
}

func (b *backend) handleLogoutAll(c *gin.Context) {
	response, errDetail := b.Processor.LogoutAll(currentUser(c).ID)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}

	b.startSession(c, response)
	c.JSON(http.StatusOK, response)
}

func (b *backend) handleEnableAuthor(c *gin.Context) {
	b.setAuthor(c, true)
}

func (b *backend) handleDisableAuthor(c *gin.Context) {
	b.setAuthor(c, false)
}

func (b *backend) setAuthor(c *gin.Context, isAuthor bool) {
	user, errDetail := b.Processor.SetAuthor(currentUser(c).ID, isAuthor)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}

	c.JSON(http.StatusOK, user)
}
