// Command server runs the user management API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"forgeflow/usermgmt/internal/config"
	"forgeflow/usermgmt/internal/handler"
	"forgeflow/usermgmt/internal/repository"
	"forgeflow/usermgmt/internal/service"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		lvl = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client, err := mongo.Connect(repository.ClientOptions(cfg.MongoURI))
	if err != nil {
		slog.Error("mongodb client setup failed")
		os.Exit(1)
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(c)
	}()

	repo := repository.NewMongoUserRepository(client.Database(cfg.MongoDB))
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	if err := client.Ping(pingCtx, nil); err != nil {
		slog.Error("mongodb connection failed", "error", err)
		cancel()
		os.Exit(1)
	}
	if err := repo.EnsureIndexes(pingCtx); err != nil {
		slog.Error("index creation failed", "error", err)
		cancel()
		os.Exit(1)
	}
	cancel()
	slog.Info("connected to mongodb")

	h := handler.NewUserHandler(service.NewUserService(repo, cfg.DefaultPageSize), cfg.MaxBodyBytes)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.NewRouter(h, cfg.CORSOrigin),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		slog.Info("server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")
	shutCtx, cancelShut := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShut()
	if err := srv.Shutdown(shutCtx); err != nil {
		slog.Error("shutdown error", "error", err)
	}
}
