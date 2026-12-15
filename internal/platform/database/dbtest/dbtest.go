// Package dbtest levanta un Postgres desechable para las pruebas de integración.
//
// Es un paquete normal (no un _test.go) para que lo importen las pruebas de
// cualquier paquete: users en M03-T02, categories en M05, etc. Es la misma idea
// que net/http/httptest.
package dbtest

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // driver pgx5:// de migrate
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/1franky/nexora-api-go/db"
	"github.com/1franky/nexora-api-go/internal/platform/database"
)

// image es la MISMA imagen que compose.yaml: lo que pasa en pruebas pasa en dev.
const image = "postgres:16-alpine"

// New arranca un Postgres en un contenedor, le aplica db/migrations y devuelve
// un pool conectado. El contenedor y el pool se limpian solos al terminar t.
//
// [Asistida M03-T01] Sin Docker la prueba FALLA (no se salta en silencio): una
// prueba de integración que se salta sola nunca avisa que dejó de correr. Para
// omitirla a propósito: `go test -short ./...`.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()

	if testing.Short() {
		t.Skip("dbtest: prueba de integración (requiere Docker); omitida con -short")
	}

	ctx := t.Context()

	ctr, err := postgres.Run(ctx, image,
		postgres.WithDatabase("nexora"),
		postgres.WithUsername("nexora"),
		postgres.WithPassword("nexora"),
		postgres.BasicWaitStrategies(),
	)
	// Se registra ANTES de revisar err: si Run falló a medias, el contenedor
	// puede existir igual. CleanupContainer tolera ctr nil.
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatalf("dbtest: arrancar postgres (¿Docker está corriendo?): %v", err)
	}

	url, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("dbtest: connection string: %v", err)
	}

	if err := migrateUp(url); err != nil {
		t.Fatalf("dbtest: %v", err)
	}

	pool, err := database.Connect(ctx, url)
	if err != nil {
		t.Fatalf("dbtest: %v", err)
	}
	// Los Cleanup corren al revés: primero se cierra el pool y luego se
	// destruye el contenedor (registrado arriba).
	t.Cleanup(pool.Close)

	return pool
}

// migrateUp aplica las migraciones embebidas. golang-migrate usa el esquema
// pgx5:// para el driver de pgx v5; la URL de testcontainers es postgres://.
func migrateUp(url string) (err error) {
	src, err := iofs.New(db.Migrations, "migrations")
	if err != nil {
		return fmt.Errorf("leer migraciones: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, "pgx5://"+strings.TrimPrefix(url, "postgres://"))
	if err != nil {
		return fmt.Errorf("preparar migrate: %w", err)
	}
	defer func() {
		srcErr, dbErr := m.Close()
		err = errors.Join(err, srcErr, dbErr)
	}()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("aplicar migraciones: %w", err)
	}

	return nil
}
