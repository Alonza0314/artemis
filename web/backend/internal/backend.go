package internal

import (
	"backend/config"
	"backend/constant"
	sysctx "backend/internal/context"
	"backend/internal/mcp"
	"backend/internal/processor"
	"backend/logger"
	"backend/model"
	"backend/version"
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	loggergo "github.com/Alonza0314/logger-go/v2"
	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

type jwt struct {
	secret    string
	expiresIn time.Duration
}

type backend struct {
	router *gin.Engine
	server *http.Server

	username string
	password string

	port int

	jwt

	frontendFilePath string

	// reverse proxies whose X-Forwarded-* headers are believed
	proxies trustedProxies
	// in-memory rate limits of login, register, change password and /mcp
	limits *rateLimits

	// largest accepted restore upload (backend.backup.maxUploadSize)
	backupMaxUpload int64

	// Google sign-in; nil when it is not configured
	google *googleClient

	processor.Processor

	*logger.BackendLogger
}

func NewBackend(config *config.Config, logger *logger.BackendLogger) *backend {
	proxies, err := parseTrustedProxies(config.Backend.TrustedProxies)
	if err != nil {
		logger.CfgLog.Errorf("backend.trustedProxies: %v", err)
		return nil
	}

	backupCfg := config.Backend.Backup.WithDefaults()

	if err := config.Backend.Google.Validate(); err != nil {
		logger.CfgLog.Errorf("Google sign-in: %v", err)
		return nil
	}

	sysCtx := sysctx.NewSystemContext(&sysctx.SystemContextIE{
		DbType: config.Backend.Db.Type,
		DbPath: config.Backend.Db.Path,

		BackendLogger: logger,
	})
	if sysCtx == nil {
		logger.BckLog.Errorln("Failed to create SystemContext")
		return nil
	}

	b := &backend{
		router: nil,
		server: nil,

		username: config.Backend.Username,
		password: config.Backend.Password,

		port: config.Backend.Port,

		jwt: jwt{
			secret:    config.Backend.JWT.Secret,
			expiresIn: config.Backend.JWT.ExpiresIn,
		},

		frontendFilePath: config.Backend.FrontendFilePath,

		proxies: proxies,
		limits:  newRateLimits(config.Backend.RateLimit),

		backupMaxUpload: int64(backupCfg.MaxUploadSize),

		google: newGoogleClient(config.Backend.Google),

		Processor: *processor.NewProcessor(&processor.ProcessorIE{
			Username: config.Backend.Username,
			Password: config.Backend.Password,

			JwtSecret:           config.Backend.JWT.Secret,
			JwtExpiresIn:        config.Backend.JWT.ExpiresIn,
			JwtRefreshExpiresIn: config.Backend.JWT.RefreshExpiry(),

			BackupMaxUncompressed: int64(backupCfg.MaxUncompressedSize),

			SystemContext: sysCtx,

			BackendLogger: logger,
		}),

		BackendLogger: logger,
	}

	if err := b.EnsureBootstrapManager(); err != nil {
		logger.BckLog.Errorf("Failed to seed the bootstrap manager: %v", err)
		b.Processor.Release()
		return nil
	}
	b.WarnDefaultManagerPassword()

	// the maintenance lock outlives a restart (a new image): load it before
	// the first request
	if err := b.LoadMaintenance(); err != nil {
		logger.BckLog.Errorf("Failed to load the maintenance lock: %v", err)
		b.Processor.Release()
		return nil
	}
	if status := b.MaintenanceStatus(nil); status.State != model.MaintenanceNone {
		logger.MntLog.Warnf("The maintenance lock is set (state %s, starts at %s): unlock it on the version update page when the new version is up",
			status.State, status.StartsAt.Format(time.RFC3339))
	}
	logger.BckLog.Infof("Artemis version %s (commit %s, built %s)", version.Version, version.Commit, version.BuildTime)

	// writing done before daily activity was recorded, from the history
	if n, err := b.BackfillWritingActivity(); err != nil {
		logger.BckLog.Warnf("Failed to backfill writing activity: %v", err)
	} else if n > 0 {
		logger.BckLog.Infof("Backfilled words written on %d days from the chapter history", n)
	}

	// level credits from the existing data; idempotent (credits keep their
	// maximum), so it runs on every start
	if n, err := b.BackfillLevels(); err != nil {
		logger.BckLog.Warnf("Failed to backfill level credits: %v", err)
	} else {
		logger.BckLog.Infof("Backfilled %d level credits", n)
	}

	// the platform analytics are written to the DB once a minute
	b.StartAnalytics()

	gin.DefaultWriter, gin.DefaultErrorWriter = loggergo.NewGinWriter(logger.GinLog), loggergo.NewGinWriter(logger.GinLog)

	b.router = newRouter()
	// gin trusts every proxy by default, which would let any client pick its
	// own IP (X-Forwarded-For) and dodge the rate limits: trust only the
	// configured ones (none by default)
	if err := b.router.SetTrustedProxies(proxies.strings()); err != nil {
		logger.CfgLog.Errorf("backend.trustedProxies: %v", err)
		b.Processor.Release()
		return nil
	}
	if len(proxies) > 0 {
		logger.CfgLog.Infof("Trusting X-Forwarded-For / X-Forwarded-Proto from %v", proxies.strings())
	}

	b.router.UseRawPath = true
	// multipart uploads (covers, backups) beyond this go to temporary files
	// instead of memory; a cover is at most 2 MiB
	b.router.MaxMultipartMemory = multipartMemoryBytes
	b.router.NoRoute(b.returnPages())

	addServices(b.router, b)

	return b
}

func (b *backend) returnPages() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		if method == http.MethodGet {

			destPath := filepath.Join(b.frontendFilePath, c.Request.URL.Path)
			if stat, err := os.Stat(destPath); err == nil && !stat.IsDir() {
				c.File(filepath.Clean(destPath))
				return
			}

			c.File(filepath.Clean(filepath.Join(b.frontendFilePath, "index.html")))
		} else {
			c.Next()
		}
	}
}

func (b *backend) Start() {
	b.BckLog.Infoln("Starting backend server...")

	b.server = &http.Server{
		Addr:    ":" + strconv.Itoa(b.port),
		Handler: b.router,
	}

	go func() {
		if err := b.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			b.BckLog.Errorf("Failed to start server: %s\n", err)
		}
	}()
	time.Sleep(500 * time.Millisecond)

	b.BckLog.Infof("Backend server started on port: %d", b.port)
}

func (b *backend) Stop() {
	fmt.Println()
	b.BckLog.Infoln("Stopping backend server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	// Shutdown waits for in-flight requests and for connections a browser
	// opened but has not sent a request on yet (it only treats those as idle
	// after 5 seconds), so it can run out of time with nothing actually
	// stuck. Close whatever is left instead of leaving it to the process exit.
	if err := b.server.Shutdown(shutdownCtx); err != nil {
		b.BckLog.Warnf("Connections still open after 5s (%v), closing them", err)
		if err := b.server.Close(); err != nil {
			b.BckLog.Errorf("Failed to close backend server: %v", err)
		} else {
			b.BckLog.Infoln("Backend server stopped")
		}
	} else {
		b.BckLog.Infoln("Backend server stopped successfully")
	}

	b.Processor.Release()
}

func addServices(router *gin.Engine, b *backend) {
	router.RedirectTrailingSlash = false

	// security headers on every response, the static frontend included
	router.Use(securityHeaders(b.proxies))

	// the maintenance lock runs before every route, the MCP endpoint
	// included (before its token check)
	router.Use(maintenanceMiddleware(b))

	apiGroup := router.Group(constant.API_PREFIX)
	// a state-changing /api request must carry the CSRF header
	apiGroup.Use(csrfHeaderMiddleware())

	// routes that need a signed-in session (the session cookie) go here,
	// e.g. addRoutes(authGroup, b.getXxxRoutes())
	authGroup := apiGroup.Group("")
	authGroup.Use(addAuthMiddleware(b))

	// reviewers and managers
	reviewGroup := authGroup.Group("/admin/review")
	reviewGroup.Use(requireAdminRole(model.AdminRoleReviewer, model.AdminRoleManager))

	// managers only
	userAdminGroup := authGroup.Group("/admin/users")
	userAdminGroup.Use(requireAdminRole(model.AdminRoleManager))
	backupGroup := authGroup.Group("/admin/backup")
	backupGroup.Use(requireAdminRole(model.AdminRoleManager))
	maintenanceGroup := authGroup.Group("/admin/maintenance")
	maintenanceGroup.Use(requireAdminRole(model.AdminRoleManager))
	versionGroup := authGroup.Group("/version")
	versionGroup.Use(requireAdminRole(model.AdminRoleManager))
	analyticsGroup := authGroup.Group("/admin/analytics")
	analyticsGroup.Use(requireAdminRole(model.AdminRoleManager))

	// authors only (isAuthor); POST/DELETE /me/author stay on authGroup so a
	// non-author can turn the author area on
	authorProfileGroup := authGroup.Group("/me/author/profile")
	authorProfileGroup.Use(requireAuthor())
	novelGroup := authGroup.Group("/me/novels")
	novelGroup.Use(requireAuthor())
	aiTokenGroup := authGroup.Group("/me/ai-tokens")
	aiTokenGroup.Use(requireAuthor())

	addRoutes(apiGroup, b.getAccountRoutes())
	addRoutes(apiGroup, b.getGoogleRoutes())
	addRoutes(authGroup, b.getMeRoutes())
	addRoutes(authGroup, b.getSignInMethodRoutes())
	addRoutes(authorProfileGroup, b.getAuthorProfileRoutes())
	addRoutes(authGroup, b.getAuthorRoutes())
	addRoutes(authGroup, b.getExploreRoutes())
	addRoutes(authGroup, b.getStatsRoutes())
	addRoutes(authGroup, b.getShelfRoutes())
	addRoutes(authGroup, b.getRankingRoutes())
	addRoutes(novelGroup, b.getNovelRoutes())
	addRoutes(novelGroup, b.getNoteRoutes())
	addRoutes(novelGroup, b.getManuscriptRoutes())
	addRoutes(novelGroup, b.getPublishRoutes())
	addRoutes(novelGroup, b.getRevisionRoutes())
	addRoutes(aiTokenGroup, b.getAiTokenRoutes())
	addRoutes(reviewGroup, b.getReviewRoutes())
	addRoutes(userAdminGroup, b.getUserAdminRoutes())
	addRoutes(backupGroup, b.getBackupRoutes())
	addRoutes(apiGroup, b.getMaintenanceRoutes())
	addRoutes(maintenanceGroup, b.getMaintenanceAdminRoutes())
	addRoutes(versionGroup, b.getVersionRoutes())
	addRoutes(authGroup, b.getAnalyticsRoutes())
	addRoutes(analyticsGroup, b.getAnalyticsAdminRoutes())

	// the MCP endpoint (Streamable HTTP) for the authors' AI agents; it
	// authenticates with AI access tokens, not with the login JWT
	mcpHandler := gin.WrapH(mcp.NewServer(&b.Processor, b.McpLog).Handler())
	router.Any(mcp.Path, mcpRateLimit(b), mcpHandler)
}

func addRoutes(group *gin.RouterGroup, routes util.Routes) {
	for _, route := range routes {
		switch route.Method {
		case "GET":
			group.GET(route.Pattern, route.HandlerFunc)
		case "POST":
			group.POST(route.Pattern, route.HandlerFunc)
		case "PUT":
			group.PUT(route.Pattern, route.HandlerFunc)
		case "DELETE":
			group.DELETE(route.Pattern, route.HandlerFunc)
		case "PATCH":
			group.PATCH(route.Pattern, route.HandlerFunc)
		}
	}
}

// newRouter is gin with its logger and panic recovery, in release mode. It
// sends no CORS headers: the frontend is served from this origin, so the
// browser needs none, and a page on another site gets no permission to read
// the API (or to send its preflighted requests, such as anything with the
// CSRF header). OPTIONS requests are not answered specially (404).
func newRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	return router
}
