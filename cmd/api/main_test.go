package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/1franky/nexora-api-go/internal/platform/config"
)

func TestNewServer(t *testing.T) {
	cfg := config.Config{
		ServerPort: 4321,
	}

	srv := newServer(cfg)

	if srv.Addr != ":4321" {
		t.Errorf("Addr = %q, want %q", srv.Addr, ":4321")
	}

	if srv.ReadHeaderTimeout <= 0 {
		t.Errorf("ReadHeaderTimeout = %v, want > 0", srv.ReadHeaderTimeout)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/actuator/health", nil)
	rec := httptest.NewRecorder()

	srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET /actuator/health: code = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestRun(t *testing.T) {
	t.Run("apagado limpio al cancelar el contexto", func(t *testing.T) {
		cfg := config.Config{
			ServerPort: 0,
		}

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		errCh := make(chan error, 1)
		go func() {
			errCh <- run(ctx, cfg)
		}()

		time.Sleep(50 * time.Millisecond)
		cancel()

		select {
		case err := <-errCh:
			if err != nil {
				t.Fatalf("run() = %v, want nil", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("run no terminó tras cancelar el contexto")
		}
	})

	t.Run("error de arranque cuando el puerto ya está ocupado", func(t *testing.T) {
		var lc net.ListenConfig
		ln, err := lc.Listen(t.Context(), "tcp", ":0")
		if err != nil {
			t.Fatalf("listen tcp: %v", err)
		}
		defer func() {
			_ = ln.Close()
		}()

		tcpAddr, ok := ln.Addr().(*net.TCPAddr)
		if !ok {
			t.Fatalf("ln.Addr() es %T, want *net.TCPAddr", ln.Addr())
		}

		cfg := config.Config{
			ServerPort: tcpAddr.Port,
		}

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		errCh := make(chan error, 1)
		go func() {
			errCh <- run(ctx, cfg)
		}()

		select {
		case err := <-errCh:
			if err == nil {
				t.Fatal("run() = nil, want error (puerto ocupado)")
			}
			if !errors.Is(err, syscall.EADDRINUSE) {
				t.Errorf("run() = %v, want un error que envuelva EADDRINUSE", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("run no reportó el error de arranque en 2 s")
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
			if got := json.Valid([]byte(line)); got != tt.wantJSON {
				t.Fatalf("appEnv=%q: json.Valid = %v, want %v; línea: %s", tt.appEnv, got, tt.wantJSON, line)
			}
			if !strings.Contains(line, tt.wantMsg) {
				t.Errorf("appEnv=%q: línea = %s, want que contenga %q", tt.appEnv, line, tt.wantMsg)
			}
		})
	}
}
