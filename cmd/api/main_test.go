package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/1franky/nexora-api-go/internal/platform/config"
)

func newTestLogger() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	return logger, &buf
}

// okDB es un doble de health.Database que siempre responde: las pruebas de
// main no necesitan Postgres.
type okDB struct{}

func (okDB) Ping(context.Context) error { return nil }
func (okDB) Exec(_ context.Context, _ string, _ ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errors.New("okDB: Exec no disponible en pruebas")
}
func (okDB) QueryRow(_ context.Context, _ string, _ ...any) pgx.Row {
	// ninguna prueba de este paquete lo llama; si alguna lo hace, devolver nil provoca un panic"
	return nil
}

func TestNewServer(t *testing.T) {
	logger, output := newTestLogger()

	cfg := config.Config{
		ServerPort: 4321,
	}

	srv := newServer(cfg, logger, okDB{})

	if srv.Addr != ":4321" {
		t.Errorf("Addr = %q, want %q", srv.Addr, ":4321")
	}

	if srv.ReadHeaderTimeout != 5*time.Second {
		t.Errorf("ReadHeaderTimeout = %v, want %v", srv.ReadHeaderTimeout, 5*time.Second)
	}

	if srv.Handler == nil {
		t.Fatal("Handler no debe ser nil")
	}

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		"/actuator/health",
		nil,
	)

	rec := httptest.NewRecorder()

	srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET /actuator/health: code = %d, want %d", rec.Code, http.StatusOK)
	}

	// Comprueba que Logging está integrado en el servidor.
	if output.Len() == 0 {
		t.Error("el middleware Logging debería haber registrado la solicitud")
	}

	var logEntry map[string]any

	if err := json.Unmarshal(bytes.TrimSpace(output.Bytes()), &logEntry); err != nil {
		t.Fatalf("no se pudo decodificar el log: %v", err)
	}

	if got := logEntry["method"]; got != http.MethodGet {
		t.Errorf("method = %v, want GET", got)
	}

	if got := logEntry["path"]; got != "/actuator/health" {
		t.Errorf("path = %v, want /actuator/health", got)
	}

	if got := logEntry["status"]; got != float64(http.StatusOK) {
		t.Errorf("status = %v, want 200", got)
	}
}

func TestNewHandler_PanicLogs500(t *testing.T) {
	logger, output := newTestLogger()

	mux := http.NewServeMux()
	mux.HandleFunc("/panic", func(_ http.ResponseWriter, _ *http.Request) {
		panic("boom")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/panic", nil)

	newHandler(mux, logger).ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("code = %d, want 500", rec.Code)
	}

	// Busca la línea de Logging (msg "HTTP request") entre las del logger.
	var requestLog map[string]any
	for line := range strings.Lines(output.String()) {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("línea de log no es JSON: %q", line)
		}
		if entry["msg"] == "HTTP request" {
			requestLog = entry
		}
	}

	if requestLog == nil {
		t.Fatalf("no hay log de Logging; logs:\n%s", output.String())
	}
	if got := requestLog["status"]; got != float64(http.StatusInternalServerError) {
		t.Errorf("status en el log = %v, want 500 (¿Recover quedó por fuera de Logging?)", got)
	}
	if got := requestLog["level"]; got != "ERROR" {
		t.Errorf("level = %v, want ERROR", got)
	}
}

func TestRun(t *testing.T) {
	t.Run("apagado limpio al cancelar el contexto", func(t *testing.T) {
		port := getFreePort(t)

		cfg := config.Config{
			ServerPort: port,
		}

		logger, _ := newTestLogger()

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		errCh := make(chan error, 1)

		go func() {
			errCh <- run(ctx, cfg, logger, okDB{})
		}()

		// Espera a que el servidor realmente esté escuchando.
		waitForServer(t, port, errCh)

		cancel()

		select {
		case err := <-errCh:
			if err != nil {
				t.Fatalf("run() = %v, want nil", err)
			}

		case <-time.After(3 * time.Second):
			t.Fatal("run no terminó tras cancelar el contexto")
		}
	})

	t.Run("error de arranque cuando el puerto está ocupado", func(t *testing.T) {
		listener, err := (&net.ListenConfig{}).Listen(
			context.Background(),
			"tcp",
			":0",
		)
		if err != nil {
			t.Fatalf("no se pudo reservar un puerto: %v", err)
		}
		defer listener.Close()

		port := listener.Addr().(*net.TCPAddr).Port

		cfg := config.Config{
			ServerPort: port,
			AppEnv:     "test",
		}

		logger, _ := newTestLogger()

		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()

		err = run(ctx, cfg, logger, okDB{})
		if err == nil {
			t.Fatal("se esperaba un error al iniciar el servidor")
		}

		if !errors.Is(err, syscall.EADDRINUSE) {
			t.Fatalf("se esperaba EADDRINUSE, se obtuvo: %v", err)
		}
	})
}

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name     string
		appEnv   string
		wantJSON bool
		wantMsg  string
	}{
		{
			name:     "prod usa formato JSON",
			appEnv:   "prod",
			wantJSON: true,
			wantMsg:  `"msg":"hola"`,
		},
		{
			name:     "dev usa formato texto",
			appEnv:   "dev",
			wantJSON: false,
			wantMsg:  "msg=hola",
		},
		{
			name:     "vacío usa formato texto",
			appEnv:   "",
			wantJSON: false,
			wantMsg:  "msg=hola",
		},
		{
			name:     "otro entorno usa formato texto",
			appEnv:   "test",
			wantJSON: false,
			wantMsg:  "msg=hola",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			logger := newLogger(tt.appEnv, &buf)
			logger.Info("hola", "k", "v")

			line := strings.TrimSpace(buf.String())

			if line == "" {
				t.Fatal("el logger no escribió nada")
			}

			gotJSON := json.Valid([]byte(line))
			if gotJSON != tt.wantJSON {
				t.Fatalf(
					"appEnv=%q: json.Valid = %v, want %v; línea: %s",
					tt.appEnv,
					gotJSON,
					tt.wantJSON,
					line,
				)
			}

			if !strings.Contains(line, tt.wantMsg) {
				t.Errorf(
					"appEnv=%q: línea = %s, want que contenga %q",
					tt.appEnv,
					line,
					tt.wantMsg,
				)
			}
		})
	}
}

// getFreePort obtiene un puerto TCP disponible.
// El listener se cierra antes de devolverlo para que el servidor pueda utilizarlo.
func getFreePort(t *testing.T) int {
	t.Helper()

	ln, err := (&net.ListenConfig{}).Listen(
		context.Background(),
		"tcp",
		"127.0.0.1:0",
	)
	if err != nil {
		t.Fatalf("obtener puerto disponible: %v", err)
	}

	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		_ = ln.Close()
		t.Fatalf("ln.Addr() es %T, want *net.TCPAddr", ln.Addr())
	}

	port := addr.Port

	if err := ln.Close(); err != nil {
		t.Fatalf("cerrar listener temporal: %v", err)
	}

	return port
}

// waitForServer espera hasta que el servidor acepte conexiones TCP.
// También detecta si run termina antes de que el servidor esté disponible.
func waitForServer(t *testing.T, port int, errCh <-chan error) {
	t.Helper()

	address := fmt.Sprintf("127.0.0.1:%d", port)
	deadline := time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		select {
		case err := <-errCh:
			t.Fatalf("run terminó antes de iniciar el servidor: %v", err)
		default:
		}

		dialer := net.Dialer{
			Timeout: 50 * time.Millisecond,
		}

		conn, err := dialer.DialContext(
			context.Background(),
			"tcp",
			address,
		)
		if err == nil {
			if closeErr := conn.Close(); closeErr != nil {
				t.Errorf("cerrar conexión de comprobación: %v", closeErr)
			}
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("el servidor no comenzó a escuchar en %s", address)
}
