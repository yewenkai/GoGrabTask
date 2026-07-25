package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestUserHandlersRejectInvalidIDsBeforeDatabase(t *testing.T) {
	gin.SetMode(gin.TestMode)
	api := &API{logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	router := gin.New()
	router.PATCH("/users/:id", api.updateUser)
	router.POST("/users/:id/reset-password", api.resetPassword)

	for _, request := range []*http.Request{
		httptest.NewRequest(http.MethodPatch, "/users/not-a-uuid", nil),
		httptest.NewRequest(http.MethodPost, "/users/not-a-uuid/reset-password", nil),
	} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusNotFound {
			t.Fatalf("expected invalid user ID to return 404, got %d", response.Code)
		}
	}
}
