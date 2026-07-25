package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/gograbtask/gograbtask/internal/domain"
)

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func writeError(c *gin.Context, err error) {
	status, code, message := http.StatusInternalServerError, "internal_error", "An unexpected error occurred."
	switch {
	case errors.Is(err, domain.ErrUnauthorized):
		status, code, message = http.StatusUnauthorized, "unauthorized", "Authentication is required or the credentials are invalid."
	case errors.Is(err, domain.ErrForbidden):
		status, code, message = http.StatusForbidden, "forbidden", "You do not have permission to perform this action."
	case errors.Is(err, domain.ErrPasswordChange):
		status, code, message = http.StatusForbidden, "password_change_required", "Change the temporary password before continuing."
	case errors.Is(err, domain.ErrNotFound):
		status, code, message = http.StatusNotFound, "not_found", "The requested resource was not found."
	case errors.Is(err, domain.ErrConflict):
		status, code, message = http.StatusConflict, "conflict", "The task was already claimed or the resource already exists."
	case errors.Is(err, domain.ErrInvalidTransition):
		status, code, message = http.StatusConflict, "invalid_transition", "The task is no longer in a state that allows this action."
	case errors.Is(err, domain.ErrInvalidInput):
		status, code, message = http.StatusBadRequest, "invalid_input", "The request contains invalid or incomplete data."
	}
	if status == http.StatusInternalServerError {
		slog.Error("request failed", "error", err, "path", c.Request.URL.Path)
	}
	var body errorBody
	body.Error.Code = code
	body.Error.Message = message
	c.AbortWithStatusJSON(status, body)
}

func validationError(c *gin.Context, message string) {
	var body errorBody
	body.Error.Code = "invalid_input"
	body.Error.Message = strings.TrimSpace(message)
	c.AbortWithStatusJSON(http.StatusBadRequest, body)
}
