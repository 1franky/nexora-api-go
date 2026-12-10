package httpx

import (
	"context"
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

	// [Revisión #11] wrapcheck se silencia SOLO aquí y con la razón: un
	// decorador de ResponseWriter debe devolver el error tal cual (contrato
	// de io.Writer). Cambiar el .yml lo apagaría en todo el proyecto.
	return n, err //nolint:wrapcheck // decorador de ResponseWriter: el error se devuelve tal cual (contrato de io.Writer)
}

// Unwrap permite a http.ResponseController acceder al ResponseWriter original.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// Logging registra una línea por request, al terminar de atenderla: método,
// ruta, status, duración y bytes escritos. Usa nivel Error si el status es
// >= 500 e Info en otro caso. Nunca registra el cuerpo ni los headers (el
// header Authorization llevará el JWT).
//
// Debe ir POR FUERA de Recover (Chain(h, Logging, Recover)) para ver el 500
// que Recover responde cuando hay un panic.
func Logging(logger *slog.Logger) Middleware {
	if logger == nil {
		logger = slog.Default()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			recorder := newStatusRecorder(w)
			ctx := r.Context()

			// [Revisión #11] ctx se pasa como parámetro a propósito: el linter
			// contextcheck exige que una función que usa un contexto lo reciba
			// explícitamente. (Claude sugirió quitarlo en la ronda 1; era incorrecto.)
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
				// [Revisión #11] Comparación directa, como hace la propia stdlib
				// (net/http compara `v != ErrAbortHandler`): el panic lleva el
				// valor centinela tal cual, nunca envuelto, así que asError +
				// errors.Is sobraban.
				if rec == http.ErrAbortHandler { //nolint:errorlint // centinela de net/http, nunca va envuelto
					panic(rec)
				}

				logger.Error(
					"panic recuperado durante el procesamiento HTTP",
					"method", r.Method,
					"path", r.URL.Path,
					"panic", rec,
					"stack", string(debug.Stack()),
				)

				// No enviar el valor del panic al cliente. writeAPIError no registra
				// nada: el panic ya quedó en el log de arriba (un solo log por panic).
				writeAPIError(w, r, http.StatusInternalServerError, genericInternalErrorMessage, []FieldError{})
			}()

			next.ServeHTTP(w, r)
		})
	}
}
