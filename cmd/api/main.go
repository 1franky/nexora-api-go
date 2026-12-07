// Command api arranca el servidor HTTP de nexora-api-go.
package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/1franky/nexora-api-go/internal/health"
	"github.com/1franky/nexora-api-go/internal/platform/config"
)

func newServer(cfg config.Config) *http.Server {
	mux := http.NewServeMux()
	health.Register(mux)

	addr := fmt.Sprintf(":%d", cfg.ServerPort)

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	slog.Info(
		"nexora-api-go arrancando",
		"addr", srv.Addr,
		"port", cfg.ServerPort,
		"app_env", cfg.AppEnv,
	)

	return srv

}

func main() {
	cfg, err := config.Load()

	if err != nil {
		slog.Error("configuración inválida", "error", err)
		os.Exit(1)
	}

	srv := newServer(cfg)

	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("HTTP server failed", "error", err)
		os.Exit(1)
	}

}
