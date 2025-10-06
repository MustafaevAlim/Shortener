package app

import (
	"context"
	"net/http"
	"sync"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"

	"shortener/internal/repository"
)

type App struct {
	DB     repository.Storager
	Server *ginext.Engine
	Host   string
	Cache  repository.Cacher
}

func (a *App) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup

	wg.Add(1)

	srv := &http.Server{
		Addr:    a.Host,
		Handler: a.Server,
	}

	go func() {
		defer wg.Done()
		if err := srv.ListenAndServe(); err != nil {
			zlog.Logger.Error().Msg(err.Error())
			cancel()
			return
		}
	}()

	<-ctx.Done()

	err := srv.Shutdown(ctx)
	if err != nil {
		zlog.Logger.Error().Msg(err.Error())
	}
	wg.Wait()

	return nil
}
