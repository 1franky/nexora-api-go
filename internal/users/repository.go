package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/1franky/nexora-api-go/internal/platform/apperr"
)

// Database es lo único que users necesita de la base (exec y QueryRow)
// *pgxpool.Pool la cumple sin declararlo (las interfaces en Go son implícitas).
type Database interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// pgUserRepository implementa userRepository con Postgres.
type pgUserRepository struct {
	db Database
}

func (s *pgUserRepository) Save(ctx context.Context, u user) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO users (id, email, password_hash, display_name, status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		u.ID, u.Email, u.PasswordHash, u.DisplayName, u.Status, u.CreatedAt, u.UpdatedAt,
	)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return apperr.Conflict("Ya existe una cuenta registrada con ese email.")
	}
	if err != nil {
		return fmt.Errorf("insertar usuario: %w", err)
	}
	return nil
}

func (s *pgUserRepository) FindByEmail(ctx context.Context, email string) (user, bool, error) {
	var u user
	err := s.db.QueryRow(ctx,
		`SELECT id, email, password_hash, display_name, status, created_at, updated_at
         FROM users
         WHERE lower(email) = lower($1)`,
		email,
	).Scan(
		&u.ID,
		&u.Email,
		&u.PasswordHash,
		&u.DisplayName,
		&u.Status,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return user{}, false, nil
	}

	if err != nil {
		return user{}, false, fmt.Errorf("buscar usuario por email: %w", err)
	}

	return u, true, nil
}
