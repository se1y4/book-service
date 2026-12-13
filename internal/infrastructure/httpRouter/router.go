package httpRouter

import (
	"net/http"

	"github.com/gorilla/mux"
)

// Middleware — контракт middleware'ов (реализация — infrastructure/middleware).
type Middleware interface {
	PanicMiddleware(next http.Handler) http.Handler
	AccessLogMiddleware(next http.Handler) http.Handler
	CorsPolicyMiddleware(next http.Handler) http.Handler
}

// DefaultController — контракт стандартных хендлеров.
type DefaultController interface {
	Health(w http.ResponseWriter, r *http.Request)
	NotFound(w http.ResponseWriter, r *http.Request)
}

// BooksController — контракт хендлеров фичи «books».
type BooksController interface {
	List(w http.ResponseWriter, r *http.Request)
	GetByID(w http.ResponseWriter, r *http.Request)
}

// HTTPRouter — маршрутизатор сервиса.
type HTTPRouter struct {
	booksController   BooksController
	defaultController DefaultController
	mw                Middleware
	mux               *mux.Router
}

// NewHTTPRouter — конструктор: подключение контроллеров, middleware, хендлеров.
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

// ServeHTTP — реализация http.Handler.
func (router *HTTPRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	router.mux.ServeHTTP(w, r)
}
