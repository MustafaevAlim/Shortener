package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/zlog"

	"shortener/internal/api"
	"shortener/internal/api/handlers"
	"shortener/internal/app"
	"shortener/internal/config"
	"shortener/internal/repository"
)

func main() {

	cfg, err := config.NewConfig()
	if err != nil {
		zlog.Logger.Fatal().Msg(err.Error())
	}

	zlog.Init()
	pgDSN := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=disable", cfg.Postgre.Host, cfg.Postgre.User, cfg.Postgre.Password, cfg.Postgre.DBName)
	storage, err := repository.NewStorage(pgDSN)
	if err != nil {
		zlog.Logger.Fatal().Msg(err.Error())
	}

	cache := repository.NewCache(cfg.Redis.Host, cfg.Redis.Password, cfg.Redis.DatabaseID)

	engine := ginext.New()
	handler := handlers.NewHandler(storage, cache)
	api.SetupRoutes(handler, engine)

	a := app.App{
		Server: engine,
		Host:   ":" + cfg.Server.Port,
		DB:     storage,
		Cache:  cache,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTTIN, syscall.SIGTERM)
	defer stop()
	if err := a.Run(ctx); err != nil {
		zlog.Logger.Fatal().Msg(err.Error())
	}

}
