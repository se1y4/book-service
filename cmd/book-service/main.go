package main

import (
	"context"
	"log"
	"net/http"

	"git.drom.ru/book-services/book-service/internal/fxcontainer"
	"go.uber.org/fx"
)

const serviceName = "book-service"

func main() {
	if err := runfx(); err != nil {
		log.Fatalln(err)
	}
}

func runfx() error {
	errorChan := make(chan error, 1)
	app := fx.New(createApp(errorChan))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := app.Start(ctx); err != nil {
		return err
	}

	select {
	case err := <-errorChan:
		log.Printf("http error, shutting down: %v", err)
	case <-app.Done():
		log.Println("got http graceful exit signal")
	}

	return app.Stop(ctx)
}

func createApp(errorChan chan error) fx.Option {
	return fx.Options(
		fx.Supply(errorChan),
		fxcontainer.CreateApp(serviceName),
		fx.Invoke(registerRun),
	)
}

// registerRun — запуск и graceful-остановка HTTP-сервера.
func registerRun(lc fx.Lifecycle, httpSrv *http.Server, errorChan chan error) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				errorChan <- httpSrv.ListenAndServe()
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return httpSrv.Shutdown(ctx)
		},
	})
}
