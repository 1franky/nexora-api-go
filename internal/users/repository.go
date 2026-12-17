package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/1franky/nexora-api-go/internal/platform/apperr"
)

// Database es lo único que users necesita de la base para exec
// *pgxpool.Pool la cumple sin declararlo (las interfaces en Go son implícitas).
type Database interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

// [Esqueleto M03-T03] TODO(tú) 1 · ¿Quién declara esta interfaz?
//   La usa userService (service.go), pero vive aquí, junto a quien la
//   IMPLEMENTA. En Go la regla es al revés que en Spring: la interfaz va con
//   quien la CONSUME (como health.Database o tu userCreator en handler.go).
//   Muévela a service.go y explica en el PR por qué (es el criterio ✅ de la
//   tarea). Pista: "accept interfaces, return structs"; ¿qué pasaría si mañana
//   otro paquete necesitara solo Save?
//
// TODO(tú) 2 · FindByEmail(ctx, email) — lo usará el login (M04-T01).
//   - Kotlin: UserRepository.findByEmailIgnoreCase → Optional<User>.
//   - SQL: el índice es ux_users_email ON users (lower(email)). Para que
//     Postgres lo USE, el WHERE debe decir lower(email) = lower($1)
//     (con email = $1 haría un scan completo y además distinguiría mayúsculas).
//   - Necesitas leer una fila: Database solo tiene Exec. Agrega QueryRow con
//     la firma EXACTA de *pgxpool.Pool (go doc github.com/jackc/pgx/v5/pgxpool Pool.QueryRow).
//     Ojo: okDB en cmd/api/main_test.go y fakeDatabase en repository_test.go
//     tendrán que cumplirla también.
//   - "No existe" NO es un error de BD. pgx devuelve pgx.ErrNoRows en Scan.
//     Elige cómo lo expresas y justifícalo en el PR:
//       a) (user, bool, error)        — como el "comma ok" de los mapas
//       b) un centinela errUserNotFound y errors.Is en quien llama
//     ¿Cuál se parece más a Optional? ¿Cuál obliga más a quien llama a revisarlo?
//   - Escanea TODAS las columnas de user (el login necesita PasswordHash y Status).

type userRepository interface {
	Save(ctx context.Context, u user) error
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
