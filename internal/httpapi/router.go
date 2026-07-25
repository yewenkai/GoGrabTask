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
	router.Use(gin.Recovery(), requestMiddleware(logger), corsMiddleware(cfg.AllowedOrigins))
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
	protected.GET("/ws", api.websocket)

	protected.GET("/dashboard/stats", api.dashboardStats)
	protected.GET("/weeks", api.listWeeks)
	protected.GET("/tasks", api.listTasks)
	protected.POST("/tasks", api.createTask)
	protected.GET("/tasks/export", api.exportTasks)
	protected.GET("/tasks/:id", api.getTask)
	protected.PATCH("/tasks/:id", api.updateTask)
	protected.DELETE("/tasks/:id", api.deleteTask)
	protected.GET("/tasks/:id/events", api.taskEvents)
	protected.POST("/tasks/:id/review", api.reviewTask)
	protected.POST("/tasks/:id/window", api.setTaskWindow)
	protected.POST("/tasks/:id/claim", api.claimTask)
	protected.POST("/tasks/:id/return", api.returnTask)
	protected.POST("/tasks/:id/transfer", api.transferTask)
	protected.POST("/tasks/:id/submission", api.submitTask)
	protected.POST("/tasks/:id/submission-review", api.reviewSubmission)
	protected.GET("/tasks/:id/material", api.downloadMaterial)
	protected.POST("/task-windows/batch", api.batchTaskWindow)

	protected.GET("/users", api.listUsers)
	protected.POST("/users", api.createUser)
	protected.PATCH("/users/:id", api.updateUser)
	protected.POST("/users/:id/reset-password", api.resetPassword)

	protected.GET("/preferences", api.listPreferences)
	protected.PUT("/preferences/me", api.setMyPreferences)
	protected.POST("/preferences/assign", api.assignPreferences)
	protected.PUT("/settings/public", api.updatePublicSettings)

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
		}
		fileServer.ServeHTTP(c.Writer, c.Request)
	})
	return router
}
