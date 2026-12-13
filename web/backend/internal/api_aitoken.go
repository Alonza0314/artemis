package internal

import (
	"backend/model"
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes under /api/me/ai-tokens, for authors only (requireAuthor): the AI
// access tokens of the MCP endpoint. Secrets are only returned on create.
func (b *backend) getAiTokenRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "ListAiTokens",
			Method:      http.MethodGet,
			Pattern:     "",
			HandlerFunc: withLogging("ListAiTokens", b.AutLog, b.handleListAiTokens),
		},
		{
			Name:        "CreateAiToken",
			Method:      http.MethodPost,
			Pattern:     "",
			HandlerFunc: withLogging("CreateAiToken", b.AutLog, b.handleCreateAiToken),
		},
		{
			Name:        "DeleteAiToken",
			Method:      http.MethodDelete,
			Pattern:     "/:tokenId",
			HandlerFunc: withLogging("DeleteAiToken", b.AutLog, b.handleDeleteAiToken),
		},
	}
}

func (b *backend) handleListAiTokens(c *gin.Context) {
	tokens, errDetail := b.Processor.ListMyAiTokens(currentUser(c).ID)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, tokens)
}

func (b *backend) handleCreateAiToken(c *gin.Context) {
	var req model.RequestCreateAiToken
	if err := c.ShouldBindJSON(&req); err != nil {
		b.AutLog.Warnf("Invalid request body from %s: %v", c.ClientIP(), err)
		abortWithError(c, errBadRequest("Invalid request"))
		return
	}
	created, errDetail := b.Processor.CreateMyAiToken(currentUser(c).ID, &req)
	if errDetail != nil {
		b.AutLog.Warnf("Creating an AI token failed: %s", errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	b.AutLog.Infof("User %s created AI token %s", currentUser(c).ID, created.Token.ID)
	c.JSON(http.StatusCreated, created)
}

func (b *backend) handleDeleteAiToken(c *gin.Context) {
	if errDetail := b.Processor.DeleteMyAiToken(currentUser(c).ID, c.Param("tokenId")); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	b.AutLog.Infof("User %s revoked AI token %s", currentUser(c).ID, c.Param("tokenId"))
	c.Status(http.StatusNoContent)
}
