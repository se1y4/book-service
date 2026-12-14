package httpRouter

import (
	"net/http"
	"net/http/pprof"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func (router *HTTPRouter) setupHandlers() {
	router.mux.HandleFunc("/", router.booksController.List).
		Methods(http.MethodGet, http.MethodOptions).
		Name("listBooks")

	router.mux.HandleFunc("/id/{id}", router.booksController.GetByID).
		Methods(http.MethodGet, http.MethodOptions).
		Name("getBookById")

	router.mux.HandleFunc("/debug/pprof/", pprof.Index)
	router.mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	router.mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	router.mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	router.mux.HandleFunc("/debug/pprof/trace", pprof.Trace)

	router.mux.HandleFunc("/health", router.defaultController.Health).
		Methods(http.MethodGet).
		Name("health")

	router.mux.Handle("/metrics", promhttp.Handler())
	router.mux.NotFoundHandler = http.HandlerFunc(router.defaultController.NotFound)
}
