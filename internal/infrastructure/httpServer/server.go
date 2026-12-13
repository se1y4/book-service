package httpServer

import (
	"net/http"
	"time"

	"git.drom.ru/book-services/book-service/internal/domain/dto"
)

// NewHTTPServer — HTTP-сервер с таймаутами из конфига.
func NewHTTPServer(httpRouter http.Handler, cfg *dto.HTTPServer) *http.Server {
	return &http.Server{
		Addr:         cfg.HTTPIp + cfg.HTTPPort,
		Handler:      httpRouter,
		ReadTimeout:  time.Duration(cfg.HTTPReadTimeOut) * time.Second,
		WriteTimeout: time.Duration(cfg.HTTPWriteTimeOut) * time.Second,
	}
}
