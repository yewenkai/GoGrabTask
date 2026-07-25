package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/gograbtask/gograbtask/internal/domain"
	"github.com/gograbtask/gograbtask/internal/service"
)

func (a *API) listUsers(c *gin.Context) {
	user := currentUser(c)
	users, err := a.store.ListUsers(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	if user.Role != domain.RoleSuper {
		filtered := make([]domain.User, 0)
		for _, item := range users {
			if item.Department == user.Department {
				filtered = append(filtered, item)
			}
		}
		users = filtered
	}
	c.JSON(http.StatusOK, gin.H{"items": users})
}

func (a *API) createUser(c *gin.Context) {
	var input service.CreateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		validationError(c, "Complete all required user fields.")
		return
	}
	user, err := a.service.CreateUser(c.Request.Context(), currentUser(c), input)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (a *API) updateUser(c *gin.Context) {
	if !validID(c.Param("id")) {
		writeError(c, domain.ErrNotFound)
		return
	}
	var input service.UpdateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		validationError(c, "The user update is invalid.")
		return
	}
	user, err := a.service.UpdateUser(c.Request.Context(), currentUser(c), c.Param("id"), input)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (a *API) resetPassword(c *gin.Context) {
	if !validID(c.Param("id")) {
		writeError(c, domain.ErrNotFound)
		return
	}
	password, err := a.service.ResetPassword(c.Request.Context(), currentUser(c), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"temporary_password": password})
}
