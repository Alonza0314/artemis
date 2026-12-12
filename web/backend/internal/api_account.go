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

	response, errDetail := b.Processor.Register(&req)
	if errDetail != nil {
		b.AccLog.Warnf("Register failed for %s: %s", c.ClientIP(), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}

	c.JSON(http.StatusCreated, response)
}

func (b *backend) handleLogin(c *gin.Context) {
	var req model.RequestLogin
	if err := c.ShouldBindJSON(&req); err != nil {
		b.AccLog.Warnf("Invalid login request from %s: %v", c.ClientIP(), err)
		abortWithError(c, errBadRequest("Invalid request"))
		return
	}

	response, errDetail := b.Processor.Login(&req)
	if errDetail != nil {
		b.AccLog.Warnf("Login failed for %s: %s", c.ClientIP(), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (b *backend) handleLogout(c *gin.Context) {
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

	if errDetail := b.Processor.ChangePassword(currentUser(c).ID, &req); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}

	c.Status(http.StatusNoContent)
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
