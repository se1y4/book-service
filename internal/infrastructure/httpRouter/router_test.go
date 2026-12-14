package httpRouter

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"git.drom.ru/book-services/book-service/internal/domain/dto"
	"git.drom.ru/book-services/book-service/internal/infrastructure/middleware"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

type stubBooksController struct{}

func (stubBooksController) List(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (stubBooksController) GetByID(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

type stubDefaultController struct{}

func (stubDefaultController) Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (stubDefaultController) NotFound(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNotFound)
}

func newCORSRouter() *HTTPRouter {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)
	cors := &dto.CorsSettings{
		CorsOrigin:      "*",
		CorsMaxAge:      "86400",
		CorsMethods:     "GET, OPTIONS",
		CorsHeaders:     "Content-Type",
		CorsCredentials: "true",
	}
	mw := middleware.NewMiddleWare(logger, cors)
	return NewHTTPRouter(stubBooksController{}, stubDefaultController{}, mw)
}

func TestCORSOptionsPreflight(t *testing.T) {
	router := newCORSRouter()

	for _, path := range []string{"/", "/id/3"} {
		req := httptest.NewRequest(http.MethodOptions, path, nil)
		req.Header.Set("Origin", "http://example.com")
		req.Header.Set("Access-Control-Request-Method", "GET")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNoContent, rec.Code, "path=%s", path)
		assert.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, "86400", rec.Header().Get("Access-Control-Max-Age"))
	}
}

func TestCORSOriginHeaderOnGet(t *testing.T) {
	router := newCORSRouter()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	req.Header.Set("Origin", "http://example.com")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))
}
