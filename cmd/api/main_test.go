package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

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
