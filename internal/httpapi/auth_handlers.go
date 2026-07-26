package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/gograbtask/gograbtask/internal/buildinfo"
	"github.com/gograbtask/gograbtask/internal/domain"
)

func (a *API) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (a *API) ready(c *gin.Context) {
	ctx := c.Request.Context()
	if err := a.store.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready"})
		return
	}
	if err := a.service.Redis.Ping(ctx).Err(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}

func (a *API) meta(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"name":          "GoGrabTask",
		"version":       buildinfo.Version,
		"commit":        buildinfo.Commit,
		"build_time":    buildinfo.BuildTime,
		"license":       "Apache-2.0",
		"open_source":   true,
		"locales":       []string{"en", "zh-CN"},
		"demo_mode":     a.config.SeedDemoData,
		"max_upload_mb": a.config.MaxUploadBytes / (1024 * 1024),
	})
}

func (a *API) login(c *gin.Context) {
	ctx := c.Request.Context()
	rateKey := "login-rate:" + c.ClientIP()
	attempts, err := a.service.Redis.Incr(ctx, rateKey).Result()
	if err == nil && attempts == 1 {
		_ = a.service.Redis.Expire(ctx, rateKey, 10*time.Minute).Err()
	}
	if attempts > 20 {
		c.Header("Retry-After", "600")
		var body errorBody
		body.Error.Code = "rate_limited"
		body.Error.Message = "Too many login attempts. Try again in ten minutes."
		c.JSON(http.StatusTooManyRequests, body)
		return
	}
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || strings.TrimSpace(input.Username) == "" || input.Password == "" {
		validationError(c, "Username and password are required.")
		return
	}
	user, token, expiresAt, err := a.service.Login(ctx, input.Username, input.Password)
	if err != nil {
		writeError(c, err)
		return
	}
	_ = a.service.Redis.Del(ctx, rateKey).Err()
	a.setSessionCookie(c, token, expiresAt)
	c.JSON(http.StatusOK, gin.H{"user": user, "expires_at": expiresAt})
}

func (a *API) setSessionCookie(c *gin.Context, token string, expiresAt time.Time) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(
		sessionCookie,
		token,
		int(time.Until(expiresAt).Seconds()),
		"/",
		"",
		a.config.CookieSecure,
		true,
	)
}

func (a *API) me(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"user": currentUser(c)})
}

func (a *API) logout(c *gin.Context) {
	claims := currentClaims(c)
	_ = a.sessions.Revoke(c.Request.Context(), claims.ID)
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookie, "", -1, "/", "", a.config.CookieSecure, true)
	c.Status(http.StatusNoContent)
}

func (a *API) changePassword(c *gin.Context) {
	var input struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		validationError(c, "Both the current and new passwords are required.")
		return
	}
	if err := a.service.ChangePassword(c.Request.Context(), currentUser(c), input.OldPassword, input.NewPassword); err != nil {
		writeError(c, err)
		return
	}
	user, err := a.store.GetUserByID(c.Request.Context(), currentUser(c).ID)
	if err != nil {
		writeError(c, err)
		return
	}
	if err := a.sessions.RevokeUser(c.Request.Context(), user.ID); err != nil {
		a.logger.Warn("revoke sessions after password change", "error", err, "user_id", user.ID)
	}
	token, expiresAt, err := a.sessions.Issue(c.Request.Context(), user)
	if err != nil {
		writeError(c, err)
		return
	}
	a.setSessionCookie(c, token, expiresAt)
	c.Status(http.StatusNoContent)
}

func (a *API) websocket(c *gin.Context) {
	conn, err := a.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		a.logger.Warn("websocket upgrade failed", "error", err)
		return
	}
	conn.SetReadLimit(1024)
	_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	})
	a.broker.Add(conn)
}

func isNotFound(err error) bool {
	return errors.Is(err, domain.ErrNotFound)
}
