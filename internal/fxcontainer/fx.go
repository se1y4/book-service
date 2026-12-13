package fxcontainer

import (
	"net/http"

	"git.drom.ru/book-services/book-service/internal/adapters/controller"
	"git.drom.ru/book-services/book-service/internal/adapters/presenter"
	"git.drom.ru/book-services/book-service/internal/adapters/repository"
	"git.drom.ru/book-services/book-service/internal/domain/dto"
	"git.drom.ru/book-services/book-service/internal/domain/interactor"
	"git.drom.ru/book-services/book-service/internal/infrastructure/conf"
	"git.drom.ru/book-services/book-service/internal/infrastructure/database"
	"git.drom.ru/book-services/book-service/internal/infrastructure/httpRouter"
	"git.drom.ru/book-services/book-service/internal/infrastructure/httpServer"
	"git.drom.ru/book-services/book-service/internal/infrastructure/logger"
	"git.drom.ru/book-services/book-service/internal/infrastructure/middleware"
	"github.com/sirupsen/logrus"
	"go.uber.org/fx"
)

// CreateApp — граф зависимостей сервиса:
// config -> log -> db -> repository -> interactor -> presenter -> controller -> router -> server.
func CreateApp(serviceName string) fx.Option {
	return fx.Options(
		newConfig(),
		newLog(),
		newDBConnection(),
		newMiddleWare(),
		createRepositories(),
		createInteractors(),
		createPresenters(),
		createControllers(),
		newHTTPHandler(),
		newHTTPServer(),
	)
}

func newConfig() fx.Option {
	return fx.Provide(conf.NewConf)
}

func newLog() fx.Option {
	return fx.Provide(logger.NewLogger)
}

func newDBConnection() fx.Option {
	return fx.Provide(func(config *dto.Config) (*database.Connection, error) {
		return database.GetConnection(config.Db)
	})
}

func newMiddleWare() fx.Option {
	return fx.Provide(fx.Annotate(func(
		config *dto.Config,
		log *logrus.Logger,
	) *middleware.MiddleWare {
		return middleware.NewMiddleWare(log, &config.CorsSettings)
	}, fx.As(new(httpRouter.Middleware))))
}

func createRepositories() fx.Option {
	return fx.Provide(fx.Annotate(
		repository.NewBooksRepository,
		fx.As(new(interactor.BooksRepository)),
	))
}

func createInteractors() fx.Option {
	return fx.Options(
		fx.Provide(fx.Annotate(
			interactor.NewListBooksInteractor,
			fx.As(new(controller.ListBooksService)),
		)),
		fx.Provide(fx.Annotate(
			interactor.NewGetBookByIdInteractor,
			fx.As(new(controller.GetBookByIdService)),
		)),
	)
}

func createPresenters() fx.Option {
	return fx.Provide(fx.Annotate(
		presenter.NewBooksPresenter,
		fx.As(new(controller.BooksPresenter)),
	))
}

func createControllers() fx.Option {
	return fx.Options(
		fx.Provide(fx.Annotate(
			controller.NewDefaultController,
			fx.As(new(httpRouter.DefaultController)),
		)),
		fx.Provide(fx.Annotate(
			controller.NewBooksController,
			fx.As(new(httpRouter.BooksController)),
		)),
	)
}

func newHTTPHandler() fx.Option {
	return fx.Provide(fx.Annotate(
		httpRouter.NewHTTPRouter,
		fx.As(new(http.Handler)),
	))
}

func newHTTPServer() fx.Option {
	return fx.Provide(func(
		config *dto.Config,
		handler http.Handler,
	) *http.Server {
		return httpServer.NewHTTPServer(handler, &config.HTTPServer)
	})
}
