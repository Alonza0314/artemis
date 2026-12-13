package internal

import (
	"backend/model"
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes under /api/me/author/profile, for authors only (requireAuthor)
func (b *backend) getAuthorProfileRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetMyAuthorProfile",
			Method:      http.MethodGet,
			Pattern:     "",
			HandlerFunc: withLogging("GetMyAuthorProfile", b.AutLog, b.handleGetMyAuthorProfile),
		},
		{
			Name:        "UpdateMyAuthorProfile",
			Method:      http.MethodPut,
			Pattern:     "",
			HandlerFunc: withLogging("UpdateMyAuthorProfile", b.AutLog, b.handleUpdateMyAuthorProfile),
		},
	}
}

// public author routes for any signed-in user (authGroup)
func (b *backend) getAuthorRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetAuthor",
			Method:      http.MethodGet,
			Pattern:     "/authors/:userId",
			HandlerFunc: withLogging("GetAuthor", b.AutLog, b.handleGetAuthor),
		},
	}
}

func (b *backend) handleGetMyAuthorProfile(c *gin.Context) {
	profile, errDetail := b.Processor.GetMyAuthorProfile(currentUser(c).ID)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}

	c.JSON(http.StatusOK, profile)
}

func (b *backend) handleUpdateMyAuthorProfile(c *gin.Context) {
	var req model.RequestAuthorProfile
	if err := c.ShouldBindJSON(&req); err != nil {
		b.AutLog.Warnf("Invalid author profile request from %s: %v", c.ClientIP(), err)
		abortWithError(c, errBadRequest("Invalid request"))
		return
	}

	user := currentUser(c)
	profile, errDetail := b.Processor.SaveMyAuthorProfile(user.ID, &req)
	if errDetail != nil {
		b.AutLog.Warnf("Saving the author profile of %s failed: %s", user.Username, errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}

	c.JSON(http.StatusOK, profile)
}

func (b *backend) handleGetAuthor(c *gin.Context) {
	profile, errDetail := b.Processor.GetPublicAuthorProfile(c.Param("userId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}

	c.JSON(http.StatusOK, profile)
}
