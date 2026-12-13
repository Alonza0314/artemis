package internal

import (
	"backend/model"
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes under /api/admin/review, for reviewers and managers
func (b *backend) getReviewRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetReviewQueue",
			Method:      http.MethodGet,
			Pattern:     "/queue",
			HandlerFunc: withLogging("GetReviewQueue", b.AdmLog, b.handleGetReviewQueue),
		},
		{
			Name:        "GetReviewSubmission",
			Method:      http.MethodGet,
			Pattern:     "/submissions/:submissionId",
			HandlerFunc: withLogging("GetReviewSubmission", b.AdmLog, b.handleGetReviewSubmission),
		},
		{
			Name:        "GetReviewCover",
			Method:      http.MethodGet,
			Pattern:     "/submissions/:submissionId/cover",
			HandlerFunc: withLogging("GetReviewCover", b.AdmLog, b.handleGetReviewCover),
		},
		{
			Name:        "DecideReviewSubmission",
			Method:      http.MethodPost,
			Pattern:     "/submissions/:submissionId/decisions",
			HandlerFunc: withLogging("DecideReviewSubmission", b.AdmLog, b.handleDecideReviewSubmission),
		},
	}
}

// routes under /api/admin/users, for managers only
func (b *backend) getUserAdminRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "ListUsers",
			Method:      http.MethodGet,
			Pattern:     "",
			HandlerFunc: withLogging("ListUsers", b.AdmLog, b.handleListUsers),
		},
		{
			Name:        "SetUserRole",
			Method:      http.MethodPut,
			Pattern:     "/:userId/role",
			HandlerFunc: withLogging("SetUserRole", b.AdmLog, b.handleSetUserRole),
		},
		{
			Name:        "SetUserStatus",
			Method:      http.MethodPut,
			Pattern:     "/:userId/status",
			HandlerFunc: withLogging("SetUserStatus", b.AdmLog, b.handleSetUserStatus),
		},
	}
}

func (b *backend) handleGetReviewQueue(c *gin.Context) {
	q, errDetail := b.Processor.GetReviewQueue(currentUser(c).ID)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, q)
}

func (b *backend) handleGetReviewSubmission(c *gin.Context) {
	s, errDetail := b.Processor.GetReviewSubmission(currentUser(c).ID, c.Param("submissionId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, s)
}

func (b *backend) handleGetReviewCover(c *gin.Context) {
	cover, errDetail := b.Processor.GetReviewCover(c.Param("submissionId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	serveCover(c, cover)
}

func (b *backend) handleDecideReviewSubmission(c *gin.Context) {
	var req model.RequestReviewDecisions
	if !b.bindJSON(c, &req) {
		return
	}
	reviewer := currentUser(c)
	s, errDetail := b.Processor.DecideReviewSubmission(reviewer.ID, c.Param("submissionId"), &req)
	if errDetail != nil {
		b.AdmLog.Warnf("Review of submission %s by %s failed: %s", c.Param("submissionId"), reviewer.Username, errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	b.AdmLog.Infof("Reviewer %s decided %d chapters of submission %s", reviewer.Username, len(req.Decisions), s.ID)
	c.JSON(http.StatusOK, s)
}

func (b *backend) handleListUsers(c *gin.Context) {
	users, errDetail := b.Processor.AdminListUsers()
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}

	c.JSON(http.StatusOK, users)
}

func (b *backend) handleSetUserRole(c *gin.Context) {
	var req model.RequestSetRole
	if err := c.ShouldBindJSON(&req); err != nil {
		abortWithError(c, errBadRequest("Invalid request"))
		return
	}

	actor := currentUser(c)
	user, errDetail := b.Processor.AdminSetUserRole(actor.ID, c.Param("userId"), req.AdminRole)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}

	b.AdmLog.Infof("Manager %s set the role of user %s to %s", actor.Username, user.Username, user.AdminRole)
	c.JSON(http.StatusOK, user)
}

func (b *backend) handleSetUserStatus(c *gin.Context) {
	var req model.RequestSetStatus
	if err := c.ShouldBindJSON(&req); err != nil {
		abortWithError(c, errBadRequest("Invalid request"))
		return
	}

	actor := currentUser(c)
	user, errDetail := b.Processor.AdminSetUserStatus(actor.ID, c.Param("userId"), *req.Disabled)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}

	b.AdmLog.Infof("Manager %s set user %s disabled=%t", actor.Username, user.Username, user.Disabled)
	c.JSON(http.StatusOK, user)
}
