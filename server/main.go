package main

import (
	"antifraud/config"
	"antifraud/domain"
	"antifraud/hasher"
	"antifraud/repository/postgres"
	"antifraud/service"
	"antifraud/service/rules"
	transhttp "antifraud/transport/http"
	"antifraud/transport/http/middleware"
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.Load()

	logger := middleware.Init(cfg.Env)

	pool, err := pgxpool.New(context.Background(), cfg.PostgresDSN)
	if err != nil {
		logger.Error("failed to connect to postgres", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()
	if err := pool.Ping(context.Background()); err != nil {
		logger.Error("failed to ping to postgres", slog.String("error", err.Error()))
		os.Exit(1)
	}

	repo := postgres.NewGraphRepository(pool)

	fraudRules := []domain.Rule{rules.NewCardClusterRule(repo), rules.NewDeviceClusterRule(repo), rules.NewAddressClusterRule(repo)}

	engine := service.NewEngine(fraudRules, cfg.EngineTimeout)
	handler := transhttp.NewHandler(engine, hasher.NewNormalizer(), repo, logger)

	router := transhttp.NewRouter(handler, cfg.RequestTimeout)

	srv := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	logger.Info("starting server", slog.String("addr", srv.Addr))
	if err := srv.ListenAndServe(); err != nil {
		logger.Error("server failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
