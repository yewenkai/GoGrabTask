package httpapi

import (
	"io/fs"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/gograbtask/gograbtask/internal/auth"
	"github.com/gograbtask/gograbtask/internal/config"
	"github.com/gograbtask/gograbtask/internal/realtime"
	"github.com/gograbtask/gograbtask/internal/service"
	"github.com/gograbtask/gograbtask/internal/store"
)

const sessionCookie = "gograbtask_session"

type API struct {
	service  *service.Service
	store    *store.Store
	sessions *auth.Manager
	broker   *realtime.Broker
	config   config.Config
	logger   *slog.Logger
	upgrader websocket.Upgrader
}

func NewRouter(
	appService *service.Service,
	data *store.Store,
	sessions *auth.Manager,
	broker *realtime.Broker,
	cfg config.Config,
	logger *slog.Logger,
	assets fs.FS,
) *gin.Engine {
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	api := &API{
		service: appService, store: data, sessions: sessions, broker: broker,
		config: cfg, logger: logger,
	}
	api.upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" {
				return true
			}
			for _, allowed := range cfg.AllowedOrigins {
				if origin == allowed {
					return true
				}
			}
			return false
		},
	}

	router := gin.New()
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		logger.Error("trusted proxy configuration rejected", "error", err)
		_ = router.SetTrustedProxies(nil)
	}
	router.Use(
		gin.Recovery(),
		requestMiddleware(logger, cfg.Environment == "production", cfg.AllowedOrigins),
		corsMiddleware(cfg.AllowedOrigins),
		csrfMiddleware(cfg.AllowedOrigins),
	)
	router.GET("/healthz", api.health)
	router.GET("/readyz", api.ready)

	v1 := router.Group("/api/v1")
	v1.GET("/meta", api.meta)
	v1.POST("/auth/login", api.login)
	v1.GET("/public/settings", api.getPublicSettings)
	v1.GET("/public/tasks", api.listPublicTasks)

	protected := v1.Group("")
	protected.Use(authMiddleware(sessions, data))
	protected.GET("/auth/me", api.me)
	protected.POST("/auth/logout", api.logout)
	protected.POST("/auth/change-password", api.changePassword)

	workspace := protected.Group("")
	workspace.Use(requirePasswordChanged())
	workspace.GET("/ws", api.websocket)
	workspace.GET("/dashboard/stats", api.dashboardStats)
	workspace.GET("/weeks", api.listWeeks)
	workspace.GET("/tasks", api.listTasks)
	workspace.POST("/tasks", api.createTask)
	workspace.GET("/tasks/export", api.exportTasks)
	workspace.GET("/tasks/:id", api.getTask)
	workspace.PATCH("/tasks/:id", api.updateTask)
	workspace.DELETE("/tasks/:id", api.deleteTask)
	workspace.GET("/tasks/:id/events", api.taskEvents)
	workspace.POST("/tasks/:id/review", api.reviewTask)
	workspace.POST("/tasks/:id/window", api.setTaskWindow)
	workspace.POST("/tasks/:id/claim", api.claimTask)
	workspace.POST("/tasks/:id/return", api.returnTask)
	workspace.POST("/tasks/:id/transfer", api.transferTask)
	workspace.POST("/tasks/:id/submission", api.submitTask)
	workspace.POST("/tasks/:id/submission-review", api.reviewSubmission)
	workspace.GET("/tasks/:id/material", api.downloadMaterial)
	workspace.POST("/task-windows/batch", api.batchTaskWindow)

	workspace.GET("/users", api.listUsers)
	workspace.POST("/users", api.createUser)
	workspace.PATCH("/users/:id", api.updateUser)
	workspace.POST("/users/:id/reset-password", api.resetPassword)

	workspace.GET("/preferences", api.listPreferences)
	workspace.PUT("/preferences/me", api.setMyPreferences)
	workspace.POST("/preferences/assign", api.assignPreferences)
	workspace.PUT("/settings/public", api.updatePublicSettings)

	fileServer := http.FileServer(http.FS(assets))
	router.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "not_found", "message": "API route not found."}})
			return
		}
		requestPath := strings.TrimPrefix(c.Request.URL.Path, "/")
		if requestPath == "" {
			requestPath = "index.html"
		}
		if _, err := fs.Stat(assets, requestPath); err != nil {
			c.Request.URL.Path = "/"
			c.Header("Cache-Control", "no-cache")
		} else if strings.HasPrefix(requestPath, "assets/") {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			c.Header("Cache-Control", "no-cache")
		}
		fileServer.ServeHTTP(c.Writer, c.Request)
	})
	return router
}
