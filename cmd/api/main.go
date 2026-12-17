// Command api arranca el servidor HTTP de nexora-api-go.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/1franky/nexora-api-go/internal/health"
	"github.com/1franky/nexora-api-go/internal/platform/config"
	"github.com/1franky/nexora-api-go/internal/platform/database"
	"github.com/1franky/nexora-api-go/internal/platform/httpx"
	"github.com/1franky/nexora-api-go/internal/users"
)

type appDB interface {
	health.Database
	users.Database
}

func newServer(cfg config.Config, logger *slog.Logger, db appDB) *http.Server {
	mux := http.NewServeMux()
	health.Register(mux, db)
	users.RegisterUser(mux, db)

	addr := fmt.Sprintf(":%d", cfg.ServerPort)

	return &http.Server{
		Addr:              addr,
		Handler:           newHandler(mux, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}
}

// newHandler envuelve h con los middlewares globales.
func newHandler(h http.Handler, logger *slog.Logger) http.Handler {
	return httpx.Chain(
		h,
		httpx.Logging(logger),
		httpx.Recover(logger),
	)
}

func newLogger(appEnv string, w io.Writer) *slog.Logger {
	if appEnv == "prod" {
		return slog.New(slog.NewJSONHandler(w, nil))
	}

	return slog.New(slog.NewTextHandler(w, nil))
}

func run(ctx context.Context, cfg config.Config, logger *slog.Logger, db appDB) error {
	srv := newServer(cfg, logger, db)

	errCh := make(chan error, 1)

	logger.Info(
		"nexora-api-go arrancando",
		"addr", srv.Addr,
		"port", cfg.ServerPort,
		"app_env", cfg.AppEnv,
	)

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err, ok := <-errCh:
		if ok && err != nil {
			return fmt.Errorf("listen and serve: %w", err)
		}
		return nil

	case <-ctx.Done():
		// context.WithoutCancel conserva valores si los hubiera sin heredar la cancelación de ctx.
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}
		return nil
	}
}

func runApp(cfg config.Config, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	defer pool.Close()

	return run(ctx, cfg, logger, pool)
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuración inválida", "error", err)
		os.Exit(1)
	}

	logger := newLogger(cfg.AppEnv, os.Stdout)
	slog.SetDefault(logger)

	if err := runApp(cfg, logger); err != nil {
		logger.Error("nexora-api-go detenido con error", "error", err)
		os.Exit(1)
	}
}
