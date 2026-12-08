// Command server runs the DevsConnect HTTP API.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"devsconnect/internal/api"
	"devsconnect/internal/store"
)

type config struct {
	port        string
	databaseURL string
	secret      string
	uploadsDir  string
	frontendDir string
}

func loadConfig() config {
	getenv := func(key, fallback string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return fallback
	}
	return config{
		port:        getenv("PORT", "5000"),
		databaseURL: os.Getenv("DATABASE_URL"),
		secret:      os.Getenv("SECRET"),
		uploadsDir:  getenv("UPLOADS_DIR", "src/routes/uploads"),
		frontendDir: getenv("FRONTEND_DIR", "frontend/dist"),
	}
}

func main() {
	// Same optional .env loading as the dotenv/config import in server.js.
	_ = godotenv.Load()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	cfg := loadConfig()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.databaseURL == "" {
		logger.Error("DATABASE_URL is not set")
		os.Exit(1)
	}

	pool, err := pgxpool.New(ctx, cfg.databaseURL)
	if err != nil {
		logger.Error("invalid DATABASE_URL", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	pingCtx, cancelPing := context.WithTimeout(ctx, 20*time.Second)
	err = pool.Ping(pingCtx)
	cancelPing()
	if err != nil {
		logger.Error("failed to connect to the database", "error", err)
		os.Exit(1)
	}
	if err := store.Migrate(ctx, pool); err != nil {
		logger.Error("failed to apply database migrations", "error", err)
		os.Exit(1)
	}
	logger.Info("connected to the database; schema up to date")

	handler := api.New(store.New(pool), cfg.secret, cfg.uploadsDir, cfg.frontendDir, logger).Handler()
	srv := &http.Server{
		Addr:              ":" + cfg.port,
		Handler:           handler,
		ReadHeaderTimeout: 15 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.Info("server running", "port", cfg.port)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if err != nil && err != http.ErrServerClosed {
			logger.Error("server stopped", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
		}
	}
}
