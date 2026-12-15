package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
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
			Register(mux)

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
	Register(mux)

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

// [Esqueleto M03-T01] Borra el t.Skip al empezar.
//
// TestHealth_Database. Tabla con un doble de tu interfaz (sin Docker):
//   - el ping responde nil → 200 y "UP".
//   - el ping devuelve error → 503 y el cuerpo exacto con "DOWN".
//   - el ping tarda más que tu timeout (respeta el ctx: select sobre
//     ctx.Done()) → 503, en un tiempo acotado.
//   - HEAD con la BD caída → 503.
//
// Mutaciones que deben morir:
//   - responder 200 aunque el ping falle
//   - "DOWN" con status 200, o "UP" con 503
//   - ping sin timeout propio
func TestHealth_Database(t *testing.T) { t.Skip("TODO(tú)") }
