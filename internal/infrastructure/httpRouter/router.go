package httpRouter

import (
	"net/http"

	"github.com/gorilla/mux"
)

type Middleware interface {
	PanicMiddleware(next http.Handler) http.Handler
	AccessLogMiddleware(next http.Handler) http.Handler
	CorsPolicyMiddleware(next http.Handler) http.Handler
}

type DefaultController interface {
	Health(w http.ResponseWriter, r *http.Request)
	NotFound(w http.ResponseWriter, r *http.Request)
}

type BooksController interface {
	List(w http.ResponseWriter, r *http.Request)
	GetByID(w http.ResponseWriter, r *http.Request)
}

type HTTPRouter struct {
	booksController   BooksController
	defaultController DefaultController
	mw                Middleware
	mux               *mux.Router
}

func NewHTTPRouter(
	booksController BooksController,
	defaultController DefaultController,
	mw Middleware,
) *HTTPRouter {
	httpRouter := &HTTPRouter{
		booksController:   booksController,
		defaultController: defaultController,
		mw:                mw,
		mux:               mux.NewRouter(),
	}

	httpRouter.setupHandlers()
	httpRouter.setupMiddleware()

	return httpRouter
}

func (router *HTTPRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	router.mux.ServeHTTP(w, r)
}
