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

func TestPgUserRepository_FindByEmail(t *testing.T) {
	pool := dbtest.New(t)
	repo := &pgUserRepository{db: pool}
	ahora := time.Date(2026, 12, 17, 10, 0, 0, 123456789, time.UTC).
		UTC().
		Truncate(time.Microsecond)

	saved := user{
		ID:           uuid.New(),
		Email:        "ana@example.com",
		PasswordHash: "passwordHash",
		DisplayName:  "ana",
		Status:       "ACTIVE",
		CreatedAt:    ahora,
		UpdatedAt:    ahora,
	}
	if err := repo.Save(t.Context(), saved); err != nil {
		t.Fatalf("Save() = %v", err)
	}

	t.Run("encontrado con otra capitalización", func(t *testing.T) {
		got, ok, err := repo.FindByEmail(t.Context(), "ANA@Example.com")
		if err != nil || !ok {
			t.Fatalf("FindByEmail() = (_, %v, %v), want (_, true, nil)", ok, err)
		}
		if got.CreatedAt.Equal(saved.CreatedAt) {
			got.CreatedAt = saved.CreatedAt
		}
		if got.UpdatedAt.Equal(saved.UpdatedAt) {
			got.UpdatedAt = saved.UpdatedAt
		}
		if got != saved {
			t.Errorf("got %+v, want %+v", got, saved)
		}
	})

	t.Run("no encontrado no es error", func(t *testing.T) {
		_, ok, err := repo.FindByEmail(t.Context(), "nadie@example.com")
		if err != nil {
			t.Fatalf("err = %v, want nil", err) // si devolvieras pgx.ErrNoRows, falla aquí
		}
		if ok {
			t.Error("ok = true, want false")
		}
	})
}
