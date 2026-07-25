package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/gograbtask/gograbtask/internal/domain"
)

func TestSanitizeMaterialName(t *testing.T) {
	if got := sanitizeMaterialName(`..\..\report.pdf`, ".pdf"); got != "report.pdf" {
		t.Fatalf("expected a base filename, got %q", got)
	}
	if got := sanitizeMaterialName("bad\r\nname.pdf", ".pdf"); strings.ContainsAny(got, "\r\n") {
		t.Fatalf("expected control characters to be removed, got %q", got)
	}
	longName := strings.Repeat("资", 100) + ".pdf"
	if got := sanitizeMaterialName(longName, ".pdf"); len(got) > 200 || !strings.HasSuffix(got, ".pdf") {
		t.Fatalf("expected a bounded UTF-8 filename with its extension, got %q", got)
	}
}

func TestPublicTaskFilterIgnoresAuthenticatedScopes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, scope := range []string{"mine", "created"} {
		request := httptest.NewRequest(http.MethodGet, "/public/tasks?scope="+scope, nil)
		context, _ := gin.CreateTestContext(httptest.NewRecorder())
		context.Request = request

		filter := parseTaskFilter(context)
		if filter.AssigneeID != "" || filter.CreatedByID != "" {
			t.Fatalf("public %s scope must not create a user filter: %+v", scope, filter)
		}
	}
}

func TestAuthenticatedTaskFilterAppliesScope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userID := "0d58594d-f80b-48f6-902d-6d1272d048c6"
	request := httptest.NewRequest(http.MethodGet, "/tasks?scope=mine", nil)
	context, _ := gin.CreateTestContext(httptest.NewRecorder())
	context.Request = request
	context.Set(userContextKey, domain.User{ID: userID})

	filter := parseTaskFilter(context)
	if filter.AssigneeID != userID {
		t.Fatalf("expected assignee filter %q, got %q", userID, filter.AssigneeID)
	}
}
