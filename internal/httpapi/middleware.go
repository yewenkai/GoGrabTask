package httpapi

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/gograbtask/gograbtask/internal/auth"
	"github.com/gograbtask/gograbtask/internal/domain"
	"github.com/gograbtask/gograbtask/internal/store"
)

func requestMiddleware(logger *slog.Logger, production bool, origins []string) gin.HandlerFunc {
	connectSources := []string{"'self'"}
	for _, origin := range origins {
		switch {
		case strings.HasPrefix(origin, "https://"):
			connectSources = append(connectSources, "wss://"+strings.TrimPrefix(origin, "https://"))
		case strings.HasPrefix(origin, "http://"):
			connectSources = append(connectSources, "ws://"+strings.TrimPrefix(origin, "http://"))
		}
	}
	return func(c *gin.Context) {
		start := time.Now()
		requestID := strings.TrimSpace(c.GetHeader("X-Request-ID"))
		if requestID == "" {
			requestID = uuid.NewString()
		}
		c.Header("X-Request-ID", requestID)
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "same-origin")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		c.Header("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; connect-src "+strings.Join(connectSources, " ")+"; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		if production {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.Header("Cache-Control", "no-store")
		}
		c.Next()
		logger.Info("request",
			"request_id", requestID,
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"ip", c.ClientIP(),
		)
	}
}

func corsMiddleware(origins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && slices.Contains(origins, origin) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Public-Password, X-Request-ID")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func csrfMiddleware(origins []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead ||
			c.Request.Method == http.MethodOptions || bearerToken(c.GetHeader("Authorization")) != "" {
			c.Next()
			return
		}
		if _, err := c.Cookie(sessionCookie); err != nil {
			c.Next()
			return
		}
		origin := c.GetHeader("Origin")
		fetchSite := strings.ToLower(c.GetHeader("Sec-Fetch-Site"))
		if (origin != "" && !slices.Contains(origins, origin)) ||
			(origin == "" && fetchSite != "" && fetchSite != "same-origin" && fetchSite != "none") {
			writeError(c, domain.ErrForbidden)
			c.Abort()
			return
		}
		c.Next()
	}
}

func authMiddleware(manager *auth.Manager, data *store.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := bearerToken(c.GetHeader("Authorization"))
		if tokenString == "" {
			tokenString, _ = c.Cookie(sessionCookie)
		}
		if tokenString == "" {
			writeError(c, domain.ErrUnauthorized)
			c.Abort()
			return
		}
		claims, err := manager.Validate(c.Request.Context(), tokenString)
		if err != nil {
			writeError(c, domain.ErrUnauthorized)
			c.Abort()
			return
		}
		user, err := data.GetUserByID(c.Request.Context(), claims.Subject)
		if err != nil || !user.Active ||
			subtle.ConstantTimeCompare([]byte(user.Username), []byte(claims.Username)) != 1 {
			writeError(c, domain.ErrUnauthorized)
			c.Abort()
			return
		}
		c.Set(userContextKey, user)
		c.Set(claimsContextKey, claims)
		c.Next()
	}
}

func requirePasswordChanged() gin.HandlerFunc {
	return func(c *gin.Context) {
		if currentUser(c).MustChangePassword {
			writeError(c, domain.ErrPasswordChange)
			c.Abort()
			return
		}
		c.Next()
	}
}

func bearerToken(header string) string {
	parts := strings.Fields(header)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}
	return ""
}
