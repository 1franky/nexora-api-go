package users

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterUser(t *testing.T) {
	db := &fakeDatabase{}

	mux := http.NewServeMux()

	RegisterUser(mux, db)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{
			name:       "POST users route registered",
			method:     http.MethodPost,
			path:       "/api/v1/users",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "GET users route not registered",
			method:     http.MethodGet,
			path:       "/api/v1/users",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(context.Background(), tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf(
					"status = %d, want %d",
					rec.Code,
					tt.wantStatus,
				)
			}
		})
	}

	if db.calls != 0 {
		t.Errorf("database Exec() calls = %d, want 0", db.calls)
	}
}
