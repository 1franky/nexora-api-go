package users

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/1franky/nexora-api-go/internal/platform/apperr"
)

type fakeDatabase struct {
	commandTag pgconn.CommandTag
	err        error
	calls      int
	query      string
	args       []any
}

func (f *fakeDatabase) Exec(
	_ context.Context,
	sql string,
	arguments ...any,
) (pgconn.CommandTag, error) {
	f.calls++
	f.query = sql
	f.args = arguments

	return f.commandTag, f.err
}

func (f *fakeDatabase) QueryRow(_ context.Context, _ string, _ ...any) pgx.Row {
	// ninguna prueba de este paquete lo llama; si alguna lo hace, devolver nil provoca un panic"
	return nil
}

func TestPgUserRepository_Save_OK(t *testing.T) {
	db := &fakeDatabase{
		commandTag: pgconn.NewCommandTag("INSERT 0 1"),
	}

	repo := &pgUserRepository{db: db}

	u := user{
		Email:        "ana@example.com",
		PasswordHash: "hashed-password",
		DisplayName:  "Ana",
		Status:       "ACTIVE",
	}

	err := repo.Save(context.Background(), u)

	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	if db.calls != 1 {
		t.Errorf("Exec() calls = %d, want 1", db.calls)
	}

	if len(db.args) != 7 {
		t.Errorf("SQL arguments = %d, want 7", len(db.args))
	}
}

func TestPgUserRepository_Save_DuplicateEmail(t *testing.T) {
	db := &fakeDatabase{
		err: &pgconn.PgError{
			Code: "23505",
		},
	}

	repo := &pgUserRepository{db: db}

	err := repo.Save(context.Background(), user{})

	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("error = %v, want apperr.ErrConflict", err)
	}
	if msg, _ := apperr.Message(err); msg != "Ya existe una cuenta registrada con ese email." {
		t.Errorf("message = %q, want %q", msg, "Ya existe una cuenta registrada con ese email.")
	}
}

func TestPgUserRepository_Save_DatabaseError(t *testing.T) {
	expectedErr := errors.New("connection refused")

	db := &fakeDatabase{
		err: expectedErr,
	}

	repo := &pgUserRepository{db: db}

	err := repo.Save(context.Background(), user{})

	if err == nil {
		t.Fatal("expected database error")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("error = %v, want wrapped database error", err)
	}
}
