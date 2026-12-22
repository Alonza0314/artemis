package internal

import (
	"backend/constant"
	"backend/internal/mcp"
	"backend/model"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// maintenanceRetryAfter is the Retry-After (seconds) of a 503 MAINTENANCE
const maintenanceRetryAfter = 60

const maintenanceAdminPath = constant.API_PREFIX + "/admin/maintenance"

// maintenanceExempt reports whether a request still works while the
// platform is locked. The manager-only ones are gated by their own role
// middleware as always, so for anyone else they answer 401 / 403, never
// more than when the platform is unlocked.
func maintenanceExempt(method, path string) bool {
	switch {
	// public status, sign-in, renewing the session, sign-out and who is
	// signed in
	case method == http.MethodGet && path == constant.API_PREFIX+"/maintenance",
		method == http.MethodPost && path == constant.API_PREFIX+"/login",
		method == http.MethodPost && path == constant.API_PREFIX+"/logout",
		method == http.MethodPost && path == constant.API_PREFIX+"/auth/refresh",
		method == http.MethodGet && path == constant.API_PREFIX+"/me",
		// Google sign-in (complete refuses to link while locked; sign-up
		// is not exempt)
		method == http.MethodGet && path == constant.API_PREFIX+"/auth/providers",
		method == http.MethodPost && path == constant.API_PREFIX+"/auth/google/start",
		method == http.MethodGet && path == constant.API_PREFIX+"/auth/google/callback",
		method == http.MethodPost && path == constant.API_PREFIX+"/auth/google/complete":
		return true
	// managers: the lock itself, a last backup before deploying, the version
	case path == maintenanceAdminPath || strings.HasPrefix(path, maintenanceAdminPath+"/"),
		method == http.MethodGet && path == constant.API_PREFIX+"/admin/backup",
		method == http.MethodGet && path == constant.API_PREFIX+"/version":
		return true
	}
	return false
}

// lockedPath reports whether the lock applies to path at all: every /api
// route and the MCP endpoint. Static frontend files are always served.
func lockedPath(path string) bool {
	return path == constant.API_PREFIX || strings.HasPrefix(path, constant.API_PREFIX+"/") ||
		path == mcp.Path || strings.HasPrefix(path, mcp.Path+"/")
}

func errMaintenance() *model.ErrorDetail {
	return &model.ErrorDetail{
		HttpStatus: http.StatusServiceUnavailable,
		Code:       model.ErrCodeMaintenance,
		Detail:     "The platform is under maintenance for a version update; try again later",
	}
}

// maintenanceMiddleware runs before every route (and before the MCP
// endpoint's token check). While the lock is active it answers 503
// MAINTENANCE to everything but the exempt routes; otherwise it counts the
// request in and out, so the lock only reports "locked" once the requests
// that started before it are done.
func maintenanceMiddleware(b *backend) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if !lockedPath(path) || maintenanceExempt(c.Request.Method, path) {
			c.Next()
			return
		}
		done, ok := b.Processor.EnterRequest()
		if !ok {
			c.Header("Retry-After", strconv.Itoa(maintenanceRetryAfter))
			abortWithError(c, errMaintenance())
			return
		}
		defer done()
		c.Next()
	}
}
