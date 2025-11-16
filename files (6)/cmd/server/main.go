package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"example.com/crm/internal/api"
	"example.com/crm/internal/auth"
	"example.com/crm/internal/repository"
	"example.com/crm/internal/scheduler"
	"example.com/crm/pkg/util"
)

func main() {
	logger := util.NewLogger()
	defer logger.Sync()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		logger.Fatal("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		logger.Fatal("failed to connect db", zap.Error(err))
	}
	defer pool.Close()

	// Repos
	repos := repository.NewRepositories(pool, logger)

	// Auth
	jwtConf := auth.NewConfigFromEnv()
	authSvc := auth.NewJWTService(jwtConf)

	// Services (wire together implementations)
	// TODO: instantiate services using repo implementations

	// Router
	r := api.NewRouter(api.RouterDeps{
		DB:     pool,
		Repos:  repos,
		Auth:   authSvc,
		Logger: logger,
	})

	// Scheduler
	s := scheduler.NewScheduler(repos, logger)
	s.Start()
	defer s.Stop()

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	// graceful shutdown
	idleConnsClosed := make(chan struct{})
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt)
		<-c
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		close(idleConnsClosed)
	}()

	logger.Info("starting server", zap.String("addr", srv.Addr))
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("server error", zap.Error(err))
	}
	<-idleConnsClosed
	logger.Info("shutdown complete")
}