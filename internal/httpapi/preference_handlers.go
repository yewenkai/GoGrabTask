package httpapi

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/gograbtask/gograbtask/internal/domain"
)

func (a *API) listPreferences(c *gin.Context) {
	weekKey := strings.TrimSpace(c.Query("week_key"))
	if weekKey == "" {
		validationError(c, "week_key is required.")
		return
	}
	user := currentUser(c)
	userID := user.ID
	if user.Role == domain.RoleSuper || user.Role == domain.RoleAdmin {
		userID = c.Query("user_id")
		if userID != "" && !validID(userID) {
			validationError(c, "user_id is invalid.")
			return
		}
	}
	preferences, err := a.store.ListPreferences(c.Request.Context(), userID, weekKey)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": preferences})
}

func (a *API) setMyPreferences(c *gin.Context) {
	var input struct {
		WeekKey string   `json:"week_key"`
		TaskIDs []string `json:"task_ids"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		validationError(c, "Week and ordered task choices are required.")
		return
	}
	if err := a.service.SetPreferences(c.Request.Context(), currentUser(c), input.WeekKey, input.TaskIDs); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (a *API) assignPreferences(c *gin.Context) {
	var input struct {
		WeekKey string `json:"week_key"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		validationError(c, "week_key is required.")
		return
	}
	count, err := a.service.AssignPreferences(c.Request.Context(), currentUser(c), input.WeekKey)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (a *API) getPublicSettings(c *gin.Context) {
	settings, err := a.service.PublicSettings(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, settings)
}

func (a *API) updatePublicSettings(c *gin.Context) {
	var input struct {
		Enabled       bool   `json:"enabled"`
		Password      string `json:"password"`
		ClearPassword bool   `json:"clear_password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		validationError(c, "Public access settings are invalid.")
		return
	}
	settings, err := a.service.SetPublicSettings(
		c.Request.Context(), currentUser(c), input.Enabled, input.Password, input.ClearPassword,
	)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, settings)
}
