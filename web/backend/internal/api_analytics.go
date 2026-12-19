package internal

import (
	"backend/internal/processor"
	"backend/model"
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// POST /api/analytics/beacon, for any signed-in member (authGroup)
func (b *backend) getAnalyticsRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "RecordAnalyticsBeacon",
			Method:      http.MethodPost,
			Pattern:     "/analytics/beacon",
			HandlerFunc: withLogging("RecordAnalyticsBeacon", b.AnlLog, b.handleAnalyticsBeacon),
		},
	}
}

// routes under /api/admin/analytics, for managers only
func (b *backend) getAnalyticsAdminRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetPlatformAnalytics",
			Method:      http.MethodGet,
			Pattern:     "",
			HandlerFunc: withLogging("GetPlatformAnalytics", b.AnlLog, b.handleGetPlatformAnalytics),
		},
		{
			Name:        "GetAnalyticsLive",
			Method:      http.MethodGet,
			Pattern:     "/live",
			HandlerFunc: withLogging("GetAnalyticsLive", b.AnlLog, b.handleGetAnalyticsLive),
		},
	}
}

func (b *backend) handleAnalyticsBeacon(c *gin.Context) {
	var req model.AnalyticsBeacon
	if err := c.ShouldBindJSON(&req); err != nil {
		abortWithError(c, errBadRequest("Invalid request body: kind and page are required"))
		return
	}
	if errDetail := b.Processor.RecordAnalyticsBeacon(currentUser(c), &req, c.Request.UserAgent()); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}

func (b *backend) handleGetPlatformAnalytics(c *gin.Context) {
	days, ok := queryInt(c, "days")
	if !ok {
		return
	}
	days, errDetail := processor.NormalizeAnalyticsDays(days)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	report, errDetail := b.Processor.GetPlatformAnalytics(days)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, report)
}

func (b *backend) handleGetAnalyticsLive(c *gin.Context) {
	live, errDetail := b.Processor.GetAnalyticsLive()
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, live)
}
