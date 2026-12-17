package users

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/1franky/nexora-api-go/internal/platform/apperr"
)

// [Esqueleto M03-T03] TODO(tú) 4 · Pruebas.
//   - TestUserService_Create_UsesClock: reloj fijo con nanosegundos →
//     CreatedAt == UpdatedAt == la hora truncada a µs, y en UTC.
//     Mutaciones que deben morir (también en macOS): quitar Truncate, usar
//     time.Now() en vez del campo, CreatedAt ≠ UpdatedAt.
//   - fakeUserRepository tendrá que implementar FindByEmail. Un doble "en
//     memoria" de verdad guarda en un map[string]user (clave: email en
//     minúsculas): Save escribe, FindByEmail lee. Así el doble se comporta
//     como la BD y no solo cuenta llamadas.

type fakeUserRepository struct {
	savedUser user
	saveErr   error
	calls     int
}

func (f *fakeUserRepository) Save(_ context.Context, u user) error {
	f.calls++
	f.savedUser = u
	return f.saveErr
}

func TestUserService_Create_OK(t *testing.T) {
	repo := &fakeUserRepository{}
	svc := &userService{repository: repo}

	req := RegisterUserRequest{
		Email:       "  Ana@Example.COM ",
		Password:    "password123",
		DisplayName: "  Ana Pérez  ",
	}

	created, err := svc.Create(context.Background(), req)

	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if repo.calls != 1 {
		t.Fatalf("Save() calls = %d, want 1", repo.calls)
	}

	if created.Email != "ana@example.com" {
		t.Errorf("Email = %q, want ana@example.com", created.Email)
	}

	if created.DisplayName != "Ana Pérez" {
		t.Errorf("DisplayName = %q, want Ana Pérez", created.DisplayName)
	}

	if created.Status != "ACTIVE" {
		t.Errorf("Status = %q, want ACTIVE", created.Status)
	}

	if created.ID == uuid.Nil {
		t.Error("ID must not be nil")
	}

	if created.CreatedAt.IsZero() {
		t.Error("CreatedAt must not be zero")
	}

	if !created.CreatedAt.Equal(created.UpdatedAt) {
		t.Error("CreatedAt and UpdatedAt must be equal")
	}

	if created.CreatedAt.Location() != time.UTC {
		t.Error("CreatedAt must be UTC")
	}

	if !strings.HasPrefix(repo.savedUser.PasswordHash, "$2a$") {
		t.Error("PasswordHash must be a bcrypt hash")
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(created.PasswordHash),
		[]byte(req.Password),
	); err != nil {
		t.Errorf("Password hash does not match: %v", err)
	}
}

func TestUserService_Create_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	repo := &fakeUserRepository{
		saveErr: expectedErr,
	}

	svc := &userService{repository: repo}

	req := RegisterUserRequest{
		Email:       "ana@example.com",
		Password:    "password123",
		DisplayName: "Ana",
	}

	_, err := svc.Create(context.Background(), req)

	if !errors.Is(err, expectedErr) {
		t.Errorf("error = %v, want %v", err, expectedErr)
	}
}

func TestUserService_Create_PasswordTooLong(t *testing.T) {
	repo := &fakeUserRepository{}
	svc := &userService{repository: repo}

	req := RegisterUserRequest{
		Email:       "ana@example.com",
		Password:    strings.Repeat("a", 73),
		DisplayName: "Ana",
	}

	_, err := svc.Create(context.Background(), req)

	if !errors.Is(err, apperr.ErrBusinessRule) {
		t.Fatalf("error = %v, want apperr.ErrBusinessRule", err)
	}
	if msg, _ := apperr.Message(err); msg != "La contraseña es demasiado larga." {
		t.Errorf("message = %q, want %q", msg, "La contraseña es demasiado larga.")
	}

	if repo.calls != 0 {
		t.Error("repository should not be called")
	}
}
