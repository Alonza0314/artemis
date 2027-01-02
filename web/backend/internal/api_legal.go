package internal

import (
	"backend/model"
	"net/http"
	"time"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// public legal routes (apiGroup): the legal pages are open to visitors
func (b *backend) getLegalRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetLegalInfo",
			Method:      http.MethodGet,
			Pattern:     "/legal",
			HandlerFunc: withLogging("GetLegalInfo", b.AccLog, b.handleGetLegalInfo),
		},
	}
}

// signed-in legal routes (authGroup)
func (b *backend) getTermsRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "AcceptTerms",
			Method:      http.MethodPost,
			Pattern:     "/me/terms",
			HandlerFunc: withLogging("AcceptTerms", b.AccLog, b.handleAcceptTerms),
		},
	}
}

func (b *backend) handleGetLegalInfo(c *gin.Context) {
	c.JSON(http.StatusOK, b.Processor.LegalInfo())
}

func (b *backend) handleAcceptTerms(c *gin.Context) {
	var req model.RequestAcceptTerms
	if err := c.ShouldBindJSON(&req); err != nil {
		abortWithError(c, errBadRequest("Invalid request"))
		return
	}

	user, errDetail := b.Processor.AcceptTerms(currentUser(c).ID, &req, time.Now())
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}

	c.JSON(http.StatusOK, user)
}
