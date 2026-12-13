package middleware

import (
	"net/http"
	"strings"
)

// CorsPolicyMiddleware — CORS-заголовки из конфига.
func (mw *MiddleWare) CorsPolicyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if mw.corsSettings.CorsOrigin == "*" {
			w.Header().Set("Access-Control-Allow-Origin", mw.corsSettings.CorsOrigin)
		} else {
			origin := r.Header.Get("Origin")
			if strings.Contains(mw.corsSettings.CorsOrigin, origin) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", mw.corsSettings.CorsCredentials)
			}
		}

		w.Header().Set("Access-Control-Max-Age", mw.corsSettings.CorsMaxAge)
		w.Header().Set("Access-Control-Allow-Methods", mw.corsSettings.CorsMethods)
		w.Header().Set("Access-Control-Allow-Headers", mw.corsSettings.CorsHeaders)

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
