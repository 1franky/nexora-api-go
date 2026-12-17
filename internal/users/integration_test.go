package users

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/1franky/nexora-api-go/internal/platform/database/dbtest"
	"github.com/1franky/nexora-api-go/internal/platform/httpx"
)

// postUser manda un POST a /api/v1/users y devuelve la respuesta.
func postUser(t *testing.T, mux *http.ServeMux, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(
		t.Context(),
		http.MethodPost,
		"/api/v1/users",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return rec
}

func TestRegister_OK(t *testing.T) {
	pool := dbtest.New(t)

	mux := http.NewServeMux()
	RegisterUser(mux, pool)

	rec := postUser(t, mux, `{
		"email": "Ana@Example.COM",
		"password": "password123",
		"displayName": "  Ana  "
	}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body: %s",
			rec.Code, http.StatusCreated, rec.Body.String())
	}

	body := rec.Body.String()

	var resp UserResponse
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Fatalf("decodificar respuesta: %v", err)
	}

	if resp.Email != "ana@example.com" {
		t.Errorf("email = %q, want %q", resp.Email, "ana@example.com")
	}

	if resp.DisplayName != "Ana" {
		t.Errorf("displayName = %q, want %q", resp.DisplayName, "Ana")
	}

	id, err := uuid.Parse(resp.ID)
	if err != nil {
		t.Fatalf("ID no es un UUID válido: %v", err)
	}

	if id == uuid.Nil {
		t.Error("ID no debe ser uuid.Nil")
	}

	if strings.Contains(body, "password") || strings.Contains(body, "$2a$") {
		t.Error("la respuesta no debe exponer la contraseña ni su hash")
	}

	var (
		hash      string
		status    string
		createdBy *uuid.UUID
		createdAt time.Time
	)

	err = pool.QueryRow(
		t.Context(),
		`SELECT password_hash, status, created_by, created_at
		 FROM users
		 WHERE id = $1`,
		id,
	).Scan(&hash, &status, &createdBy, &createdAt)

	if err != nil {
		t.Fatalf("consultar usuario en PostgreSQL: %v", err)
	}

	if !strings.HasPrefix(hash, "$2a$") {
		t.Errorf("hash = %q, debe comenzar con $2a$", hash)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(hash),
		[]byte("password123"),
	); err != nil {
		t.Errorf("el hash no corresponde a la contraseña original: %v", err)
	}

	if status != "ACTIVE" {
		t.Errorf("status = %q, want %q", status, "ACTIVE")
	}

	if createdBy != nil {
		t.Errorf("createdBy = %v, want nil", createdBy)
	}

	if !createdAt.Equal(resp.CreatedAt) {
		t.Errorf("createdAt en BD = %v, respuesta = %v",
			createdAt, resp.CreatedAt)
	}
}

// [Esqueleto M03-T03] TODO(tú) 5 · TestPgUserRepository_FindByEmail (integración).
//   - dbtest.New(t), un pgUserRepository{db: pool}, guarda un user con Save
//     (email "ana@example.com") y búscalo como "ANA@Example.com":
//     encontrado, con TODOS los campos iguales (fechas con Equal).
//   - Busca "nadie@example.com": "no encontrado" según la forma que elegiste
//     en el TODO 2, y que NO sea un error de BD.
//   - Mutaciones que deben morir: WHERE email = $1 (sin lower), devolver
//     pgx.ErrNoRows tal cual, escanear columnas en otro orden.

func TestRegister_DuplicateEmail(t *testing.T) {
	pool := dbtest.New(t)

	mux := http.NewServeMux()
	RegisterUser(mux, pool)

	first := postUser(t, mux, `{
		"email": "ana@example.com",
		"password": "password123",
		"displayName": "Ana"
	}`)

	if first.Code != http.StatusCreated {
		t.Fatalf("primer registro: status = %d, want %d; body: %s",
			first.Code, http.StatusCreated, first.Body.String())
	}

	second := postUser(t, mux, `{
		"email": "ANA@EXAMPLE.COM",
		"password": "password123",
		"displayName": "Ana duplicada"
	}`)

	if second.Code != http.StatusConflict {
		t.Fatalf("segundo registro: status = %d, want %d; body: %s",
			second.Code, http.StatusConflict, second.Body.String())
	}

	var apiErr httpx.APIError
	if err := json.Unmarshal(second.Body.Bytes(), &apiErr); err != nil {
		t.Fatalf("decodificar error HTTP: %v", err)
	}

	const expectedMessage = "Ya existe una cuenta registrada con ese email."

	if apiErr.Message != expectedMessage {
		t.Errorf("mensaje = %q, want %q", apiErr.Message, expectedMessage)
	}

	var count int
	err := pool.QueryRow(
		t.Context(),
		`SELECT count(*) FROM users`,
	).Scan(&count)

	if err != nil {
		t.Fatalf("consultar cantidad de usuarios: %v", err)
	}

	if count != 1 {
		t.Errorf("usuarios registrados = %d, want 1", count)
	}
}
