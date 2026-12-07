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

	// TODO(tú) [M01-T03] (pendiente de la revisión del PR #3): mueve este
	// log a run(), justo antes de arrancar. Un constructor solo ARMA; no avisa.
	slog.Info(
		"nexora-api-go arrancando",
		"addr", srv.Addr,
		"port", cfg.ServerPort,
		"app_env", cfg.AppEnv,
	)

	return srv

}

// TODO(tú) [M01-T03] · Apagado limpio + logs con slog.
//
// Objetivo: con Ctrl+C (SIGINT) o SIGTERM (lo que manda Docker al parar un
// contenedor) el servidor deja de aceptar conexiones nuevas, espera hasta
// 10 s a que terminen las peticiones en curso y el proceso sale con código 0.
//
// Diseño sugerido (el mismo patrón que newServer: sacar lógica de main para
// poder probarla):
//
//	// run arranca el servidor y lo apaga limpio cuando ctx se cancela.
//	func run(ctx context.Context, cfg config.Config) error
//
//	// newLogger devuelve un logger JSON si appEnv es "prod" y texto si no.
//	func newLogger(appEnv string, w io.Writer) *slog.Logger
//
// Pasos para run (en orden):
//  1. srv := newServer(cfg)
//  2. Arranca srv.ListenAndServe() en una GOROUTINE y manda su error por un
//     canal (chan error, con buffer de 1: ¿por qué 1? piensa qué pasa si
//     nadie lo lee).
//  3. Espera con `select` lo que pase PRIMERO:
//     - <-errCh  → el servidor no pudo arrancar (puerto ocupado…): devuélvelo.
//     - <-ctx.Done() → pidieron apagar: sigue al paso 4.
//  4. shutdownCtx con context.WithTimeout(context.Background(), 10*time.Second)
//     (¿por qué NO derivarlo de ctx? ctx ya está cancelado…). defer cancel().
//  5. srv.Shutdown(shutdownCtx): devuelve el error envuelto con %w si falla.
//
// Y main queda:
//  1. cfg := config.Load() (si falla: log + os.Exit(1), como ya lo tienes).
//  2. slog.SetDefault(newLogger(cfg.AppEnv, os.Stdout)).
//  3. ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
//     defer stop()
//  4. if err := run(ctx, cfg); err != nil { log + os.Exit(1) }
//
// ⚠️ os.Exit NO ejecuta los defer. Piensa dónde queda el `defer stop()`
// respecto a los os.Exit (gocritic tiene una regla para esto: exitAfterDefer).
//
// Para el PR (criterio de aceptación): explica con TUS palabras qué hace
// signal.NotifyContext y por qué ListenAndServe corre en una goroutine.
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
