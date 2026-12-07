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
		AppEnv:     "test",
	}

	srv := newServer(cfg)

	if srv.Addr != ":4321" {
		t.Fatalf("expected Addr %q, got %q", ":4321", srv.Addr)
	}

	if srv.ReadHeaderTimeout <= 0 {
		t.Fatalf("expected ReadHeaderTimeout > 0, got %v", srv.ReadHeaderTimeout)
	}

	req := httptest.NewRequest(http.MethodGet, "/actuator/health", nil)
	rec := httptest.NewRecorder()

	srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}
