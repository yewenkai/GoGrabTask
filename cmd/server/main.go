package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/gograbtask/gograbtask/internal/auth"
	"github.com/gograbtask/gograbtask/internal/buildinfo"
	"github.com/gograbtask/gograbtask/internal/config"
	"github.com/gograbtask/gograbtask/internal/httpapi"
	"github.com/gograbtask/gograbtask/internal/realtime"
	"github.com/gograbtask/gograbtask/internal/service"
	"github.com/gograbtask/gograbtask/internal/store"
	webassets "github.com/gograbtask/gograbtask/web"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	data, err := store.Open(ctx, cfg.DatabaseURL, cfg.DatabaseMaxConns, cfg.DatabaseMinConns)
	if err != nil {
		return err
	}
	defer data.Close()
	if err := data.Migrate(ctx); err != nil {
		return err
	}

	redisOptions, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("parse REDIS_URL: %w", err)
	}
	redisClient := redis.NewClient(redisOptions)
	defer func() { _ = redisClient.Close() }()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("connect to Redis: %w", err)
	}

	sessions := auth.NewManager(cfg.JWTSecret, cfg.SessionTTL, redisClient)
	broker := realtime.NewBroker(redisClient, logger)
	appService := &service.Service{
		Store: data, Sessions: sessions, Redis: redisClient, Broker: broker, Config: cfg,
	}
	if err := appService.Bootstrap(ctx); err != nil {
		return err
	}
	go broker.Run(ctx)
	go appService.RunScheduler(ctx)

	router := httpapi.NewRouter(
		appService, data, sessions, broker, cfg, logger, webassets.Assets(),
	)
	server := &http.Server{
		Addr:              net.JoinHostPort(cfg.BindAddress, cfg.Port),
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	serverErrors := make(chan error, 1)
	go func() {
		logger.Info(
			"GoGrabTask is ready",
			"address", server.Addr,
			"environment", cfg.Environment,
			"version", buildinfo.Version,
			"commit", buildinfo.Commit,
		)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	}
	shutdownContext, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()
	return server.Shutdown(shutdownContext)
}
