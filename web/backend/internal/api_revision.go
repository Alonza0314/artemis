package internal

import (
	sysctx "backend/internal/context"
	"backend/model"
	"net/http"
	"strconv"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes under /api/me/novels/:novelId for the change history and the AI
// marks, for authors only (requireAuthor). A novel that is not the caller's
// answers 404 NOVEL_NOT_FOUND, like a missing one.
func (b *backend) getRevisionRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "ListRevisions",
			Method:      http.MethodGet,
			Pattern:     "/:novelId/revisions",
			HandlerFunc: withLogging("ListRevisions", b.NovLog, b.handleListRevisions),
		},
		{
			Name:        "UndoAiSession",
			Method:      http.MethodPost,
			Pattern:     "/:novelId/revisions/undo-session",
			HandlerFunc: withLogging("UndoAiSession", b.NovLog, b.handleUndoAiSession),
		},
		{
			Name:        "GetRevision",
			Method:      http.MethodGet,
			Pattern:     "/:novelId/revisions/:revisionId",
			HandlerFunc: withLogging("GetRevision", b.NovLog, b.handleGetRevision),
		},
		{
			Name:        "RestoreRevision",
			Method:      http.MethodPost,
			Pattern:     "/:novelId/revisions/:revisionId/restore",
			HandlerFunc: withLogging("RestoreRevision", b.NovLog, b.handleRestoreRevision),
		},
		{
			Name:        "ReviewAiChanges",
			Method:      http.MethodPost,
			Pattern:     "/:novelId/ai-review",
			HandlerFunc: withLogging("ReviewAiChanges", b.NovLog, b.handleReviewAiChanges),
		},
	}
}

// querySeq parses an optional non-negative seq query parameter.
func querySeq(c *gin.Context, name string) (int64, bool) {
	raw, ok := c.GetQuery(name)
	if !ok {
		return 0, true
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v < 0 {
		return 0, false
	}
	return v, true
}

func (b *backend) handleListRevisions(c *gin.Context) {
	q := sysctx.RevisionQuery{ActorKind: model.RevisionActorKind(c.Query("actor"))}
	var ok bool
	if q.AfterSeq, ok = querySeq(c, "after"); !ok {
		abortWithError(c, errBadRequest("after must be a non-negative integer"))
		return
	}
	if q.BeforeSeq, ok = querySeq(c, "before"); !ok {
		abortWithError(c, errBadRequest("before must be a non-negative integer"))
		return
	}
	if raw, present := c.GetQuery("limit"); present {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > 100 {
			abortWithError(c, errBadRequest("limit must be 1-100"))
			return
		}
		q.Limit = limit
	}
	if _, present := c.GetQuery("actor"); present && !q.ActorKind.Valid() {
		abortWithError(c, errBadRequest("actor must be author or ai"))
		return
	}
	page, errDetail := b.Processor.ListMyRevisions(currentUser(c).ID, c.Param("novelId"), q)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (b *backend) handleGetRevision(c *gin.Context) {
	rev, errDetail := b.Processor.GetMyRevision(currentUser(c).ID, c.Param("novelId"), c.Param("revisionId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, rev)
}

// handleRestoreRevision ignores the request body (any or none is fine).
func (b *backend) handleRestoreRevision(c *gin.Context) {
	rev, errDetail := b.Processor.RestoreMyRevision(currentUser(c).ID, c.Param("novelId"), c.Param("revisionId"))
	if errDetail != nil {
		b.NovLog.Warnf("Restoring revision %s failed: %s", c.Param("revisionId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, rev)
}

func (b *backend) handleUndoAiSession(c *gin.Context) {
	var req model.RequestUndoSession
	if !b.bindJSON(c, &req) {
		return
	}
	resp, errDetail := b.Processor.UndoMyAiSession(currentUser(c).ID, c.Param("novelId"), req.SessionID)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (b *backend) handleReviewAiChanges(c *gin.Context) {
	var req model.RequestAiReview
	if !b.bindJSON(c, &req) {
		return
	}
	if errDetail := b.Processor.ReviewMyAiChanges(currentUser(c).ID, c.Param("novelId"), &req); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}
