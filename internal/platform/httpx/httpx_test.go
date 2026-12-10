package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/1franky/nexora-api-go/internal/platform/apperr"
	"github.com/1franky/nexora-api-go/internal/platform/validate"
)

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

type samplePayload struct {
	ID    int      `json:"id"`
	Tags  []string `json:"tags"`
	Items []string `json:"items"`
}

func TestWriteJSON(t *testing.T) {
	tests := []struct {
		name         string
		status       int
		payload      any
		wantBody     string
		wantContains []string
	}{
		{
			name:   "struct con slice vacio serializa como [] y slice nil como null",
			status: http.StatusCreated,
			payload: samplePayload{
				ID:    10,
				Tags:  []string{},
				Items: nil,
			},
			wantBody:     `{"id":10,"tags":[],"items":null}` + "\n",
			wantContains: []string{`"tags":[]`, `"items":null`},
		},
		{
			name:   "APIError con fieldErrors vacio serializa como []",
			status: http.StatusNotFound,
			payload: APIError{
				Timestamp:   time.Date(2026, 12, 8, 20, 8, 0, 0, time.UTC),
				Status:      http.StatusNotFound,
				Error:       http.StatusText(http.StatusNotFound),
				Message:     "Cuenta no encontrada.",
				Path:        "/api/v1/accounts/1",
				FieldErrors: []FieldError{},
			},
			wantBody: `{"timestamp":"2026-12-08T20:08:00Z","status":404,"error":"Not Found",` +
				`"message":"Cuenta no encontrada.","path":"/api/v1/accounts/1","fieldErrors":[]}` + "\n",
			wantContains: []string{`"fieldErrors":[]`, `"status":404`, `"error":"Not Found"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			WriteJSON(rec, tt.status, tt.payload)

			if rec.Code != tt.status {
				t.Fatalf("rec.Code = %d, want %d", rec.Code, tt.status)
			}

			gotCT := rec.Header().Get("Content-Type")
			wantCT := "application/json; charset=utf-8"
			if gotCT != wantCT {
				t.Errorf("Content-Type = %q, want %q", gotCT, wantCT)
			}

			rawBody := rec.Body.String()
			if tt.wantBody != "" && rawBody != tt.wantBody {
				t.Errorf("body = %q, want %q", rawBody, tt.wantBody)
			}

			for _, sub := range tt.wantContains {
				if !strings.Contains(rawBody, sub) {
					t.Errorf("body %q does not contain %q", rawBody, sub)
				}
			}
		})
	}
}

func TestWriteError(t *testing.T) {
	const reqPathWithQuery = "/api/v1/accounts/acc-123?page=2&expand=owner"
	const wantPathWithoutQuery = "/api/v1/accounts/acc-123"
	const secretDBErr = "pgx: password=secreta host=db.internal"

	tests := []struct {
		name           string
		err            error
		path           string
		wantStatus     int
		wantError      string
		wantMessage    string
		forbiddenInMsg string
		wantLogged     bool
	}{
		{
			name:        "ErrNotFound -> 404",
			err:         apperr.NotFound("Cuenta no encontrada."),
			path:        reqPathWithQuery,
			wantStatus:  http.StatusNotFound,
			wantError:   "Not Found",
			wantMessage: "Cuenta no encontrada.",
		},
		{
			name:        "ErrBusinessRule -> 400",
			err:         apperr.BusinessRule("El monto debe ser mayor a cero."),
			path:        reqPathWithQuery,
			wantStatus:  http.StatusBadRequest,
			wantError:   "Bad Request",
			wantMessage: "El monto debe ser mayor a cero.",
		},
		{
			name:        "ErrForbidden -> 403",
			err:         apperr.Forbidden("No tienes permisos sobre esta cuenta."),
			path:        reqPathWithQuery,
			wantStatus:  http.StatusForbidden,
			wantError:   "Forbidden",
			wantMessage: "No tienes permisos sobre esta cuenta.",
		},
		{
			name:        "ErrConflict -> 409",
			err:         apperr.Conflict("Ya existe un registro con ese identificador."),
			path:        reqPathWithQuery,
			wantStatus:  http.StatusConflict,
			wantError:   "Conflict",
			wantMessage: "Ya existe un registro con ese identificador.",
		},
		{
			name:        "ErrUnauthorized -> 401",
			err:         apperr.Unauthorized("Credenciales inválidas."),
			path:        reqPathWithQuery,
			wantStatus:  http.StatusUnauthorized,
			wantError:   "Unauthorized",
			wantMessage: "Credenciales inválidas.",
		},
		{
			name: "DomainError envuelto dos veces con %w -> conserva 404 y mensaje",
			err: fmt.Errorf("usecase: %w",
				fmt.Errorf("repo: %w", apperr.NotFound("Movimiento no encontrado.")),
			),
			path:        reqPathWithQuery,
			wantStatus:  http.StatusNotFound,
			wantError:   "Not Found",
			wantMessage: "Movimiento no encontrado.",
		},
		{
			name:           "error desconocido -> 500 con mensaje generico y sin filtrar detalle interno",
			err:            errors.New(secretDBErr),
			path:           reqPathWithQuery,
			wantStatus:     http.StatusInternalServerError,
			wantError:      "Internal Server Error",
			wantMessage:    genericInternalErrorMessage,
			forbiddenInMsg: secretDBErr,
			wantLogged:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := captureLogs(t) // [Revisión #7]
			before := time.Now().UTC()
			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil)

			WriteError(rec, req, tt.err)

			after := time.Now().UTC()

			if rec.Code != tt.wantStatus {
				t.Fatalf("rec.Code = %d, want %d", rec.Code, tt.wantStatus)
			}

			rawBody := rec.Body.String()
			if !strings.Contains(rawBody, `"fieldErrors":[]`) {
				t.Errorf("body %q does not contain literal \"fieldErrors\":[]", rawBody)
			}

			var rawMap map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &rawMap); err != nil {
				t.Fatalf("json.Unmarshal to map failed: %v", err)
			}

			tsRaw, ok := rawMap["timestamp"].(string)
			if !ok {
				t.Fatalf("timestamp field is not a string: %T (%v)", rawMap["timestamp"], rawMap["timestamp"])
			}
			if !strings.HasSuffix(tsRaw, "Z") {
				t.Errorf("timestamp = %q, want UTC suffix 'Z'", tsRaw)
			}

			var body APIError
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("json.Unmarshal to APIError failed: %v", err)
			}

			if body.Status != tt.wantStatus {
				t.Errorf("body.Status = %d, want %d", body.Status, tt.wantStatus)
			}
			if body.Error != tt.wantError {
				t.Errorf("body.Error = %q, want %q", body.Error, tt.wantError)
			}
			if body.Message != tt.wantMessage {
				t.Errorf("body.Message = %q, want %q", body.Message, tt.wantMessage)
			}
			if body.Path != wantPathWithoutQuery {
				t.Errorf("body.Path = %q, want %q (without query string)", body.Path, wantPathWithoutQuery)
			}
			if body.FieldErrors == nil || len(body.FieldErrors) != 0 {
				t.Errorf("body.FieldErrors = %#v, want empty non-nil slice", body.FieldErrors)
			}
			if body.Timestamp.Before(before.Add(-time.Second)) || body.Timestamp.After(after.Add(time.Second)) {
				t.Errorf("body.Timestamp = %v out of expected window [%v, %v]", body.Timestamp, before, after)
			}
			if tt.forbiddenInMsg != "" && strings.Contains(body.Message, tt.forbiddenInMsg) {
				t.Errorf("body.Message %q leaked forbidden internal detail %q", body.Message, tt.forbiddenInMsg)
			}

			gotLogs := logs.String()
			if tt.wantLogged {
				if !strings.Contains(gotLogs, secretDBErr) {
					t.Errorf("logs = %q, want them to contain the real error %q", gotLogs, secretDBErr)
				}
				if !strings.Contains(gotLogs, wantPathWithoutQuery) {
					t.Errorf("logs = %q, want them to contain path %q", gotLogs, wantPathWithoutQuery)
				}
			} else if gotLogs != "" {
				t.Errorf("logs = %q, want nothing logged for a domain error", gotLogs)
			}
		})
	}
}

func TestWriteError_NilRequest(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, nil, apperr.NotFound("Recurso no encontrado."))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("rec.Code = %d, want %d", rec.Code, http.StatusNotFound)
	}

	var body APIError
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if body.Path != "" {
		t.Errorf("body.Path = %q, want empty string when request is nil", body.Path)
	}
	if body.Message != "Recurso no encontrado." {
		t.Errorf("body.Message = %q, want %q", body.Message, "Recurso no encontrado.")
	}
}

func TestWriteErrorValidation(t *testing.T) {
	var v validate.Validator

	v.Required("email", "", "El email es obligatorio.")
	v.MinLen("password", "123", 8,
		"La contraseña debe tener al menos 8 caracteres.")

	err := v.Err()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/users", nil)
	rec := httptest.NewRecorder()

	WriteError(rec, req, err)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d",
			rec.Code, http.StatusBadRequest)
	}

	var payload APIError
	if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
		t.Fatalf("error decodificando JSON: %v", err)
	}

	if payload.Message != "La solicitud contiene datos inválidos." {
		t.Errorf("message = %q", payload.Message)
	}

	// Lista completa (campo + mensaje + orden): comparar solo el campo dejaba
	// pasar un WriteError que perdiera o cambiara los mensajes.
	wantFieldErrors := []FieldError{
		{Field: "email", Message: "El email es obligatorio."},
		{Field: "password", Message: "La contraseña debe tener al menos 8 caracteres."},
	}
	if !reflect.DeepEqual(payload.FieldErrors, wantFieldErrors) {
		t.Errorf("fieldErrors =\n  %+v\nwant\n  %+v", payload.FieldErrors, wantFieldErrors)
	}
}

func TestWriteErrorWrappedValidation(t *testing.T) {
	var v validate.Validator
	v.Required("email", "", "El email es obligatorio.")

	err := fmt.Errorf("error procesando solicitud: %w", v.Err())

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/users", nil)
	rec := httptest.NewRecorder()

	WriteError(rec, req, err)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestWriteErrorNonValidationHasEmptyFieldErrors(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/users", nil)
	rec := httptest.NewRecorder()

	WriteError(rec, req, errors.New("error interno"))

	var payload APIError
	if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
		t.Fatalf("error decodificando JSON: %v", err)
	}

	if len(payload.FieldErrors) != 0 {
		t.Errorf("fieldErrors = %v, want empty",
			payload.FieldErrors)
	}
}

type failingWriter struct {
	header http.Header
	status int
}

func (f *failingWriter) Header() http.Header {
	if f.header == nil {
		f.header = make(http.Header)
	}
	return f.header
}

func (f *failingWriter) WriteHeader(statusCode int) {
	f.status = statusCode
}

func (f *failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("simulated write failure")
}

func TestWriteJSON_EncodeErrorIsLogged(t *testing.T) {
	logs := captureLogs(t)
	fw := &failingWriter{}
	WriteJSON(fw, http.StatusOK, map[string]string{"ok": "true"})

	if fw.status != http.StatusOK {
		t.Errorf("fw.status = %d, want %d", fw.status, http.StatusOK)
	}
	if !strings.Contains(logs.String(), "simulated write failure") {
		t.Errorf("logs = %q, want them to contain the write error", logs.String())
	}
}
