package middleware

import "net/http"

// PanicMiddleware — перехват паник с логированием.
func (mw *MiddleWare) PanicMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				mw.log.Errorf("[PANIC] RECOVERED: %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
