package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/gograbtask/gograbtask/internal/auth"
	"github.com/gograbtask/gograbtask/internal/domain"
)

const (
	userContextKey   = "current_user"
	claimsContextKey = "session_claims"
)

func currentUser(c *gin.Context) domain.User {
	value, _ := c.Get(userContextKey)
	user, _ := value.(domain.User)
	return user
}

func currentClaims(c *gin.Context) auth.Claims {
	value, _ := c.Get(claimsContextKey)
	claims, _ := value.(auth.Claims)
	return claims
}
