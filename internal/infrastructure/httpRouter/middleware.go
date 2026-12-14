package httpRouter

import "github.com/gorilla/mux"

func (wr *HTTPRouter) setupMiddleware() {
	mwFuncs := []mux.MiddlewareFunc{
		wr.mw.PanicMiddleware,
		wr.mw.AccessLogMiddleware,
		wr.mw.CorsPolicyMiddleware,
	}

	for _, fmw := range mwFuncs {
		wr.mux.Use(fmw)
	}
}
