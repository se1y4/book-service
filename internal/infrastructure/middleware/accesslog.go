package middleware

import "net/http"

// AccessLogMiddleware — логирование входящих запросов (кроме /health и /metrics).
func (mw *MiddleWare) AccessLogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" && r.URL.Path != "/metrics" {
			mw.log.Debugf(
				"[%s] Ip:%s Path: %s Query: %s Header: %v\n",
				r.Method, mw.getIP(r), r.URL.Path, r.URL.Query(), r.Header,
			)
		}

		next.ServeHTTP(w, r)
	})
}
