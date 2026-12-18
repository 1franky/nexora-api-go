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

type fakeUserRepository struct {
	users   map[string]user
	saveErr error
	calls   int
}

func newFakeUserRepository() *fakeUserRepository {
	return &fakeUserRepository{
		users: make(map[string]user),
	}
}

func (f *fakeUserRepository) Save(_ context.Context, u user) error {
	f.calls++
	if f.saveErr != nil {
		return f.saveErr
	}

	f.users[strings.ToLower(u.Email)] = u

	return nil
}

func TestUserService_Create_OK(t *testing.T) {
	fixedTime := time.Date(2026, 12, 17, 10, 0, 0, 123456789, time.UTC)
	repo := newFakeUserRepository()
	svc := newUserService(repo, func() time.Time {
		return fixedTime
	})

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

	expected := time.Date(2026, 12, 17, 10, 0, 0, 123456000, time.UTC)
	if !created.CreatedAt.Equal(expected) {
		t.Errorf("CreatedAt = %v, want %v", created.CreatedAt, expected)
	}

	if !strings.HasPrefix(created.PasswordHash, "$2a$") {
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
	fixedTime := time.Date(2026, 12, 17, 10, 0, 0, 123456789, time.UTC)

	repo := newFakeUserRepository()
	repo.saveErr = expectedErr
	svc := newUserService(repo, func() time.Time {
		return fixedTime
	})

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
	fixedTime := time.Date(2026, 12, 17, 10, 0, 0, 123456789, time.UTC)
	repo := newFakeUserRepository()
	svc := newUserService(repo, func() time.Time {
		return fixedTime
	})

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
