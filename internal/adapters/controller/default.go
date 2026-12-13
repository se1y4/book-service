package controller

import (
	"net/http"

	"github.com/sirupsen/logrus"
)

// DefaultController — стандартные хендлеры каркаса (health, not found).
type DefaultController struct {
	logger *logrus.Logger
}

// NewDefaultController — конструктор.
func NewDefaultController(logger *logrus.Logger) *DefaultController {
	return &DefaultController{
		logger: logger,
	}
}

// Health — GET /health — проверка живости сервиса.
func (ac *DefaultController) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(http.StatusText(http.StatusOK)))
}

// NotFound — fallback для несуществующих путей.
func (ac *DefaultController) NotFound(w http.ResponseWriter, r *http.Request) {
	ac.logger.Infof("[%s] Not Found Path: %s Query: %s Header: %v\n", r.Method, r.URL.Path, r.URL.Query(), r.Header)
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(http.StatusText(http.StatusNotFound)))
}
