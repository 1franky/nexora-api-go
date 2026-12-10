package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"time"
)

// Middleware envuelve un http.Handler para añadir comportamiento
// antes o después de ejecutar el siguiente handler.
type Middleware func(http.Handler) http.Handler

// Chain compone middlewares alrededor de un handler.
// El primer middleware de la lista es el más externo.
// Por ejemplo, Chain(h, A, B) equivale a A(B(h)).
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for _, mw := range slices.Backward(mws) {
		if mw != nil {
			h = mw(h)
		}
	}
	return h
}

type statusRecorder struct {
	http.ResponseWriter
	status      int
	bytes       int
	wroteHeader bool
}

func newStatusRecorder(w http.ResponseWriter) *statusRecorder {
	return &statusRecorder{
		ResponseWriter: w,
		status:         http.StatusOK,
	}
}

// WriteHeader registra y envía únicamente el primer status.
func (r *statusRecorder) WriteHeader(status int) {
	if r.wroteHeader {
		return
	}

	r.status = status
	r.wroteHeader = true
	r.ResponseWriter.WriteHeader(status)
}

// Write garantiza que una respuesta sin WriteHeader tenga status 200.
func (r *statusRecorder) Write(p []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}

	n, err := r.ResponseWriter.Write(p)
	r.bytes += n

	return n, err
}

// Unwrap permite a http.ResponseController acceder al ResponseWriter original.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// Logging Debe registrar logs el middleware > 500 error en otro caso Info
func Logging(logger *slog.Logger) Middleware {
	if logger == nil {
		logger = slog.Default()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			recorder := newStatusRecorder(w)
			ctx := r.Context()

			defer func(ctx context.Context) {
				duration := time.Since(start)

				level := slog.LevelInfo
				if recorder.status >= http.StatusInternalServerError {
					level = slog.LevelError
				}

				logger.Log(
					ctx,
					level,
					"HTTP request",
					"method", r.Method,
					"path", r.URL.Path,
					"status", recorder.status,
					"duration", duration,
					"bytes", recorder.bytes,
				)
			}(ctx)

			next.ServeHTTP(recorder, r)
		})
	}
}

// Recover captura panics, registra el valor y el stack trace, y responde con un error genérico mediante WriteError.
func Recover(logger *slog.Logger) Middleware {
	if logger == nil {
		logger = slog.Default()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				rec := recover()
				if rec == nil {
					return
				}

				// Este panic pertenece al mecanismo interno de net/http.
				// Debemos permitir que net/http lo gestione.
				if errors.Is(asError(rec), http.ErrAbortHandler) {
					panic(rec)
				}

				logger.Error(
					"panic recuperado durante el procesamiento HTTP",
					"method", r.Method,
					"path", r.URL.Path,
					"panic", rec,
					"stack", string(debug.Stack()),
				)

				// No enviar el valor del panic al cliente.
				WriteError(w, r, errors.New("panic interno recuperado"))
			}()

			next.ServeHTTP(w, r)
		})
	}
}

func asError(v any) error {
	err, ok := v.(error)
	if !ok {
		return nil
	}
	return err
}
