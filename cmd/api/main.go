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
)

func newServer(cfg config.Config) *http.Server {
	mux := http.NewServeMux()
	health.Register(mux)

	addr := fmt.Sprintf(":%d", cfg.ServerPort)

	return &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
}

func newLogger(appEnv string, w io.Writer) *slog.Logger {
	if appEnv == "prod" {
		return slog.New(slog.NewJSONHandler(w, nil))
	}
	return slog.New(slog.NewTextHandler(w, nil))
}

func run(ctx context.Context, cfg config.Config) error {
	srv := newServer(cfg)

	errCh := make(chan error, 1)

	slog.Info(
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

func runApp(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return run(ctx, cfg)
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuración inválida", "error", err)
		os.Exit(1)
	}

	slog.SetDefault(newLogger(cfg.AppEnv, os.Stdout))

	if err := runApp(cfg); err != nil {
		slog.Error("nexora-api-go detenido con error", "error", err)
		os.Exit(1)
	}
}
