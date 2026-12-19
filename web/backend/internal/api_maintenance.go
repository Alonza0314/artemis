package internal

import (
	"backend/model"
	"backend/version"
	"errors"
	"io"
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// GET /api/maintenance: public, on apiGroup
func (b *backend) getMaintenanceRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetMaintenance",
			Method:      http.MethodGet,
			Pattern:     "/maintenance",
			HandlerFunc: withLogging("GetMaintenance", b.MntLog, b.handleGetMaintenance),
		},
	}
}

// routes under /api/admin/maintenance, for managers only
func (b *backend) getMaintenanceAdminRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "ScheduleMaintenance",
			Method:      http.MethodPut,
			Pattern:     "",
			HandlerFunc: withLogging("ScheduleMaintenance", b.MntLog, b.handleScheduleMaintenance),
		},
		{
			Name:        "LockMaintenance",
			Method:      http.MethodPost,
			Pattern:     "/lock",
			HandlerFunc: withLogging("LockMaintenance", b.MntLog, b.handleLockMaintenance),
		},
		{
			Name:        "CancelMaintenance",
			Method:      http.MethodDelete,
			Pattern:     "",
			HandlerFunc: withLogging("CancelMaintenance", b.MntLog, b.handleCancelMaintenance),
		},
	}
}

// GET /api/version, for managers only
func (b *backend) getVersionRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetVersion",
			Method:      http.MethodGet,
			Pattern:     "",
			HandlerFunc: withLogging("GetVersion", b.MntLog, b.handleGetVersion),
		},
	}
}

func (b *backend) handleGetMaintenance(c *gin.Context) {
	// optional sign-in: a manager also sees the in-flight count and who set
	// the lock. A missing or invalid token is just a signed-out viewer here,
	// never a 401 (that would log the browser out).
	var viewer *model.User
	if _, err := c.Cookie(sessionCookie); err == nil {
		if user, errDetail := b.userFromRequest(c); errDetail == nil {
			viewer = user
		}
	}
	c.JSON(http.StatusOK, b.Processor.MaintenanceStatus(viewer))
}

func (b *backend) handleScheduleMaintenance(c *gin.Context) {
	var req model.ScheduleMaintenanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abortWithError(c, errBadRequest("Invalid request body: startsAt must be an RFC 3339 time"))
		return
	}
	status, errDetail := b.Processor.ScheduleMaintenance(currentUser(c), &req)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, status)
}

func (b *backend) handleLockMaintenance(c *gin.Context) {
	// the body is optional
	var req model.LockMaintenanceRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		abortWithError(c, errBadRequest("Invalid request body"))
		return
	}
	status, errDetail := b.Processor.LockMaintenanceNow(currentUser(c), req.Message)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, status)
}

func (b *backend) handleCancelMaintenance(c *gin.Context) {
	status, errDetail := b.Processor.CancelMaintenance(currentUser(c))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, status)
}

func (b *backend) handleGetVersion(c *gin.Context) {
	c.JSON(http.StatusOK, model.VersionInfo{
		Version:   version.Version,
		Commit:    version.Commit,
		BuildTime: version.BuildTime,
		StartedAt: version.StartedAt,
	})
}
