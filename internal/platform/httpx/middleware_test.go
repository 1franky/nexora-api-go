package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestLogger() (*slog.Logger, *bytes.Buffer) {
	var output bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&output, nil))

	return logger, &output
}

func TestChain(t *testing.T) {
	t.Run("ejecuta los middlewares en el orden declarado", func(t *testing.T) {
		var trace []string

		middleware := func(name string) Middleware {
			return func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					trace = append(trace, name+"-antes")
					next.ServeHTTP(w, r)
					trace = append(trace, name+"-después")
				})
			}
		}

		handler := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			trace = append(trace, "h")
		})

		chained := Chain(handler, middleware("A"), middleware("B"))

		chained.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(
			context.Background(),
			http.MethodGet,
			"/",
			nil,
		))

		expected := []string{
			"A-antes",
			"B-antes",
			"h",
			"B-después",
			"A-después",
		}

		if len(trace) != len(expected) {
			t.Fatalf("longitud inesperada: got %v, want %v", trace, expected)
		}

		for i := range expected {
			if trace[i] != expected[i] {
				t.Errorf("trace[%d]: got %q, want %q", i, trace[i], expected[i])
			}
		}
	})

	t.Run("sin middlewares conserva el comportamiento del handler", func(t *testing.T) {
		called := false

		handler := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			called = true
		})

		got := Chain(handler)

		got.ServeHTTP(
			httptest.NewRecorder(),
			httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil),
		)

		if !called {
			t.Fatal("el handler original debería haberse ejecutado")
		}
	})

	t.Run("ignora middlewares nil", func(t *testing.T) {
		called := false

		handler := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			called = true
		})

		got := Chain(handler, nil, nil)

		got.ServeHTTP(
			httptest.NewRecorder(),
			httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil),
		)

		if !called {
			t.Fatal("el handler original debería haberse ejecutado")
		}
	})

}

func TestStatusRecorder(t *testing.T) {
	tests := []struct {
		name       string
		write      func(*statusRecorder)
		wantStatus int
		wantBytes  int
	}{
		{
			name: "WriteHeader 201",
			write: func(r *statusRecorder) {
				r.WriteHeader(http.StatusCreated)
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "Write sin WriteHeader",
			write: func(r *statusRecorder) {
				_, _ = r.Write([]byte("ok"))
			},
			wantStatus: http.StatusOK,
			wantBytes:  2,
		},
		{
			name: "WriteHeader 404 y después Write",
			write: func(r *statusRecorder) {
				r.WriteHeader(http.StatusNotFound)
				_, _ = r.Write([]byte("no"))
			},
			wantStatus: http.StatusNotFound,
			wantBytes:  2,
		},
		{
			name: "conserva el primer status",
			write: func(r *statusRecorder) {
				r.WriteHeader(http.StatusNotFound)
				r.WriteHeader(http.StatusCreated)
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "sin escritura conserva 200",
			write:      func(_ *statusRecorder) {},
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := httptest.NewRecorder()
			recorder := newStatusRecorder(original)

			tt.write(recorder)

			if recorder.status != tt.wantStatus {
				t.Errorf("status: got %d, want %d", recorder.status, tt.wantStatus)
			}

			if recorder.bytes != tt.wantBytes {
				t.Errorf("bytes: got %d, want %d", recorder.bytes, tt.wantBytes)
			}

			if !recorder.wroteHeader && tt.wantStatus != http.StatusOK {
				t.Error("wroteHeader debería ser true")
			}
		})
	}

	t.Run("Unwrap devuelve el ResponseWriter original", func(t *testing.T) {
		original := httptest.NewRecorder()
		recorder := newStatusRecorder(original)

		if recorder.Unwrap() != original {
			t.Fatal("Unwrap no devolvió el ResponseWriter original")
		}
	})

	t.Run("ResponseController puede hacer Flush", func(t *testing.T) {
		original := httptest.NewRecorder()
		recorder := newStatusRecorder(original)

		controller := http.NewResponseController(recorder)

		if err := controller.Flush(); err != nil {
			t.Fatalf("Flush devolvió error: %v", err)
		}

		if !original.Flushed {
			t.Error("el ResponseWriter original debería haber recibido Flush")
		}
	})
}

func TestLogging(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		wantLevel string
	}{
		{
			name:      "200 usa nivel INFO",
			status:    http.StatusOK,
			wantLevel: "INFO",
		},
		{
			name:      "404 usa nivel INFO",
			status:    http.StatusNotFound,
			wantLevel: "INFO",
		},
		{
			name:      "500 usa nivel ERROR",
			status:    http.StatusInternalServerError,
			wantLevel: "ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, output := newTestLogger()

			handler := Logging(logger)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			}))

			req := httptest.NewRequestWithContext(
				context.Background(),
				http.MethodPost,
				"/api/v1/users",
				nil,
			)

			req.Header.Set("Authorization", "Bearer secreto")

			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)

			var logEntry map[string]any

			if err := json.Unmarshal(output.Bytes(), &logEntry); err != nil {
				t.Fatalf("no se pudo decodificar el log: %v", err)
			}

			if got := logEntry["level"]; got != tt.wantLevel {
				t.Errorf("level: got %v, want %s", got, tt.wantLevel)
			}

			if got := logEntry["method"]; got != http.MethodPost {
				t.Errorf("method: got %v, want POST", got)
			}

			if got := logEntry["path"]; got != "/api/v1/users" {
				t.Errorf("path: got %v, want /api/v1/users", got)
			}

			if got := logEntry["status"]; got != float64(tt.status) {
				t.Errorf("status: got %v, want %d", got, tt.status)
			}

			if _, exists := logEntry["duration"]; !exists {
				t.Error("el log debería contener duration")
			}

			if got := logEntry["bytes"]; got != float64(0) {
				t.Errorf("bytes: got %v, want 0", got)
			}

			if strings.Contains(output.String(), "secreto") {
				t.Error("el log no debe contener el token de Authorization")
			}
		})
	}

	// [Revisión #11] Antes esta subprueba no comprobaba nada (solo que no hubiera
	// panic). Ahora verifica que la línea sale por slog.Default.
	t.Run("logger nil utiliza slog.Default", func(t *testing.T) {
		defaultLogs := captureLogs(t)

		handler := Logging(nil)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

		handler.ServeHTTP(
			httptest.NewRecorder(),
			httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil),
		)

		if !strings.Contains(defaultLogs.String(), "status=200") {
			t.Errorf("slog.Default = %q, want una línea con status=200", defaultLogs.String())
		}
	})
}

func TestRecover(t *testing.T) {
	t.Run("recupera panic y responde 500", func(t *testing.T) {
		// [Revisión #11] defaultLogs captura slog.Default (el que usa WriteError).
		// Debe quedar VACÍO: el panic se registra una sola vez, con el logger de Recover.
		defaultLogs := captureLogs(t)
		logger, output := newTestLogger()

		handler := Recover(logger)(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			panic("boom")
		}))

		recorder := httptest.NewRecorder()

		handler.ServeHTTP(
			recorder,
			httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/panic", nil),
		)

		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("status: got %d, want 500", recorder.Code)
		}

		if strings.Contains(recorder.Body.String(), "boom") {
			t.Error("el mensaje del panic no debe exponerse al cliente")
		}

		if !strings.Contains(output.String(), "boom") {
			t.Error("el log debería contener el valor del panic")
		}

		if !strings.Contains(output.String(), "stack") {
			t.Error("el log debería contener el stack trace")
		}

		if got := strings.Count(strings.TrimSpace(output.String()), "\n") + 1; got != 1 {
			t.Errorf("líneas de log de Recover = %d, want 1:\n%s", got, output.String())
		}

		if defaultLogs.Len() != 0 {
			t.Errorf("un panic debe dejar UN solo log; WriteError registró además:\n%s", defaultLogs.String())
		}

		var body APIError
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatalf("el cuerpo no es un APIError: %v", err)
		}
		if body.Message != genericInternalErrorMessage || body.Path != "/panic" || body.FieldErrors == nil {
			t.Errorf("APIError = %+v, want mensaje genérico, path /panic y fieldErrors []", body)
		}
	})

	t.Run("propaga ErrAbortHandler", func(t *testing.T) {
		logger, _ := newTestLogger()

		handler := Recover(logger)(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			panic(http.ErrAbortHandler)
		}))

		defer func() {
			rec := recover()

			if rec != http.ErrAbortHandler { //nolint:errorlint // centinela de net/http, nunca va envuelto
				t.Fatalf("panic: got %v, want http.ErrAbortHandler", rec)
			}
		}()

		handler.ServeHTTP(
			httptest.NewRecorder(),
			httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil),
		)
	})

	t.Run("handler normal no genera log de panic", func(t *testing.T) {
		logger, output := newTestLogger()

		handler := Recover(logger)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
		}))

		recorder := httptest.NewRecorder()

		handler.ServeHTTP(
			recorder,
			httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil),
		)

		if recorder.Code != http.StatusOK {
			t.Errorf("status: got %d, want 200", recorder.Code)
		}

		if recorder.Body.String() != "ok" {
			t.Errorf("body: got %q, want ok", recorder.Body.String())
		}

		if output.Len() != 0 {
			t.Errorf("no debería generar logs de panic: %s", output.String())
		}
	})

	// [Revisión #11] Igual que en Logging: ahora comprueba que el panic sale por slog.Default.
	t.Run("logger nil utiliza slog.Default", func(t *testing.T) {
		defaultLogs := captureLogs(t)

		handler := Recover(nil)(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
			panic("boom")
		}))

		handler.ServeHTTP(
			httptest.NewRecorder(),
			httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil),
		)

		if !strings.Contains(defaultLogs.String(), "boom") {
			t.Errorf("slog.Default = %q, want el valor del panic", defaultLogs.String())
		}
	})
}

func TestServerSurvivesPanic(t *testing.T) {
	logger, _ := newTestLogger()

	mux := http.NewServeMux()

	mux.HandleFunc("/panic", func(_ http.ResponseWriter, _ *http.Request) {
		panic("boom")
	})

	mux.HandleFunc("/ok", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	handler := Chain(
		mux,
		Logging(logger),
		Recover(logger),
	)

	server := httptest.NewServer(handler)
	defer server.Close()

	t.Run("panic responde 500", func(t *testing.T) {
		req, err := http.NewRequestWithContext(
			context.Background(),
			http.MethodGet,
			server.URL+"/panic",
			nil,
		)
		if err != nil {
			t.Fatalf("crear request: %v", err)
		}

		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatalf("request /panic: %v", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("leer body: %v", err)
		}

		if resp.StatusCode != http.StatusInternalServerError {
			t.Errorf("status: got %d, want 500", resp.StatusCode)
		}

		if strings.Contains(string(body), "boom") {
			t.Error("el body no debe revelar el panic")
		}
	})

	t.Run("el mismo servidor sigue respondiendo", func(t *testing.T) {
		req, err := http.NewRequestWithContext(
			context.Background(),
			http.MethodGet,
			server.URL+"/ok",
			nil,
		)
		if err != nil {
			t.Fatalf("crear request: %v", err)
		}

		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatalf("request /ok: %v", err)
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("leer body: %v", err)
		}

		if resp.StatusCode != http.StatusOK {
			t.Errorf("status: got %d, want 200", resp.StatusCode)
		}

		if string(body) != "ok" {
			t.Errorf("body: got %q, want ok", body)
		}
	})
}

func TestRecoverDoesNotExposePanicValue(t *testing.T) {
	logger, _ := newTestLogger()

	handler := Recover(logger)(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		panic(errors.New("información confidencial"))
	}))

	recorder := httptest.NewRecorder()

	handler.ServeHTTP(
		recorder,
		httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil),
	)

	if strings.Contains(recorder.Body.String(), "información confidencial") {
		t.Fatal("el valor del panic fue expuesto")
	}
}

func TestStatusRecorderWriteError(t *testing.T) {
	// Comprueba que Write devuelve el resultado del ResponseWriter original.
	original := &failingResponseWriter{}
	recorder := newStatusRecorder(original)

	n, err := recorder.Write([]byte("test"))

	if n != 0 {
		t.Errorf("bytes escritos: got %d, want 0", n)
	}

	if err == nil {
		t.Fatal("se esperaba un error de escritura")
	}

	if recorder.status != http.StatusOK {
		t.Errorf("status: got %d, want 200", recorder.status)
	}
}

type failingResponseWriter struct{}

func (f *failingResponseWriter) Header() http.Header {
	return make(http.Header)
}

func (f *failingResponseWriter) WriteHeader(_ int) {}

func (f *failingResponseWriter) Write(_ []byte) (int, error) {
	return 0, errors.New("write failed")
}
