package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	const wantHealthBody = "{\"groups\":[\"liveness\",\"readiness\"],\"status\":\"UP\"}\n"

	tests := []struct {
		name        string
		method      string
		path        string
		wantCode    int
		wantBody    string
		wantHeaders map[string]string
	}{
		{
			name:     "GET /actuator/health returns 200 and JSON payload",
			method:   http.MethodGet,
			path:     "/actuator/health",
			wantCode: http.StatusOK,
			wantBody: wantHealthBody,
			wantHeaders: map[string]string{
				"Content-Type": "application/json; charset=utf-8",
			},
		},
		{
			name:     "POST /actuator/health returns 405 and Allow header",
			method:   http.MethodPost,
			path:     "/actuator/health",
			wantCode: http.StatusMethodNotAllowed,
			wantHeaders: map[string]string{
				"Allow": "GET, HEAD",
			},
		},
		{
			name:     "HEAD /actuator/health returns 200 with same headers as GET",
			method:   http.MethodHead,
			path:     "/actuator/health",
			wantCode: http.StatusOK,
			wantBody: "",
			wantHeaders: map[string]string{
				"Content-Type": "application/json; charset=utf-8",
			},
		},
		{
			name:     "GET /actuator/health/ with trailing slash returns 404",
			method:   http.MethodGet,
			path:     "/actuator/health/",
			wantCode: http.StatusNotFound,
		},
		{
			name:     "GET /actuator/nada returns 404",
			method:   http.MethodGet,
			path:     "/actuator/nada",
			wantCode: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			Register(mux, fakeDB{})

			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Fatalf("%s %s: code = %d, want %d", tt.method, tt.path, rec.Code, tt.wantCode)
			}

			if tt.wantBody != "" {
				if gotBody := rec.Body.String(); gotBody != tt.wantBody {
					t.Errorf("%s %s: body = %q, want %q", tt.method, tt.path, gotBody, tt.wantBody)
				}
			}

			for k, wantVal := range tt.wantHeaders {
				if gotVal := rec.Header().Get(k); gotVal != wantVal {
					t.Errorf("%s %s: header %q = %q, want %q", tt.method, tt.path, k, gotVal, wantVal)
				}
			}
		})
	}
}

func TestHealth_JSON(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux, fakeDB{})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/actuator/health", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /actuator/health: code = %d, want %d", rec.Code, http.StatusOK)
	}

	var got response
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response JSON: %v", err)
	}

	want := response{
		Groups: []string{"liveness", "readiness"},
		Status: "UP",
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("decoded response = %+v, want %+v", got, want)
	}
}

// fakeDB es un doble de Database. Con slow, el ping no termina hasta que el
// ctx se cancela (como una BD que no responde) y así prueba el timeout.
type fakeDB struct {
	err  error
	slow bool
}

func (f fakeDB) Ping(ctx context.Context) error {
	if f.slow {
		<-ctx.Done()
		return ctx.Err()
	}
	return f.err
}

func TestHealth_Database(t *testing.T) {
	const (
		bodyUP   = "{\"groups\":[\"liveness\",\"readiness\"],\"status\":\"UP\"}\n"
		bodyDOWN = "{\"groups\":[\"liveness\",\"readiness\"],\"status\":\"DOWN\"}\n"
	)

	tests := []struct {
		name     string
		method   string
		db       fakeDB
		wantCode int
		wantBody string
	}{
		{name: "BD responde → UP", method: http.MethodGet, db: fakeDB{}, wantCode: http.StatusOK, wantBody: bodyUP},
		{name: "BD con error → DOWN", method: http.MethodGet, db: fakeDB{err: errors.New("connection refused")}, wantCode: http.StatusServiceUnavailable, wantBody: bodyDOWN},
		{name: "BD lenta → DOWN por timeout", method: http.MethodGet, db: fakeDB{slow: true}, wantCode: http.StatusServiceUnavailable, wantBody: bodyDOWN},
		{name: "HEAD con BD caída → 503", method: http.MethodHead, db: fakeDB{err: errors.New("connection refused")}, wantCode: http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := http.NewServeMux()
			Register(mux, tt.db)

			// Sin deadline en el request: el límite debe ponerlo el handler.
			req := httptest.NewRequestWithContext(t.Context(), tt.method, "/actuator/health", nil)
			rec := httptest.NewRecorder()

			start := time.Now()
			mux.ServeHTTP(rec, req)

			if elapsed := time.Since(start); elapsed > 2*pingTimeout {
				t.Errorf("health tardó %v: ¿falta el timeout del ping?", elapsed)
			}
			if rec.Code != tt.wantCode {
				t.Errorf("code = %d, want %d", rec.Code, tt.wantCode)
			}
			if tt.wantBody != "" && rec.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}
