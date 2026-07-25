package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/gograbtask/gograbtask/internal/domain"
)

func TestCSRFMiddlewareRejectsUntrustedBrowserOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(csrfMiddleware([]string{"https://tasks.example.com"}))
	router.POST("/change", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	request := httptest.NewRequest(http.MethodPost, "/change", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: "session"})
	request.Header.Set("Origin", "https://attacker.example.net")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected an untrusted origin to be rejected, got %d", response.Code)
	}
}

func TestCSRFMiddlewareDoesNotTrustArbitraryAuthorizationHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(csrfMiddleware([]string{"https://tasks.example.com"}))
	router.POST("/change", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	request := httptest.NewRequest(http.MethodPost, "/change", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: "session"})
	request.Header.Set("Authorization", "Basic not-a-bearer-token")
	request.Header.Set("Origin", "https://attacker.example.net")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("expected a non-bearer header to remain CSRF protected, got %d", response.Code)
	}
}

func TestCSRFMiddlewareAllowsTrustedOriginAndBearerClients(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(csrfMiddleware([]string{"https://tasks.example.com"}))
	router.POST("/change", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	for name, configure := range map[string]func(*http.Request){
		"trusted cookie request": func(request *http.Request) {
			request.AddCookie(&http.Cookie{Name: sessionCookie, Value: "session"})
			request.Header.Set("Origin", "https://tasks.example.com")
		},
		"bearer API client": func(request *http.Request) {
			request.Header.Set("Authorization", "Bearer token")
			request.Header.Set("Origin", "https://attacker.example.net")
		},
	} {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/change", nil)
			configure(request)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusNoContent {
				t.Fatalf("expected request to pass, got %d", response.Code)
			}
		})
	}
}

func TestTemporaryPasswordBlocksWorkspace(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(userContextKey, domain.User{MustChangePassword: true})
	})
	router.Use(requirePasswordChanged())
	router.GET("/workspace", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/workspace", nil))
	if response.Code != http.StatusForbidden {
		t.Fatalf("expected temporary password gate, got %d", response.Code)
	}
}

func TestProductionSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	router := gin.New()
	router.Use(requestMiddleware(logger, true, []string{"https://tasks.example.com"}))
	router.GET("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if response.Header().Get("Strict-Transport-Security") == "" {
		t.Fatal("expected HSTS in production")
	}
	if response.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("expected a content security policy")
	}
}
