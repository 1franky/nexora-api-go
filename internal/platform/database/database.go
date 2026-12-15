// Package database abre el pool de conexiones a Postgres.
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const connectionTimeout = 5 * time.Second

// Connect creates a PostgreSQL connection pool and verifies connectivity.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("database: failed to create connection pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, connectionTimeout)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database: failed to ping PostgreSQL: %w", err)
	}

	return pool, nil
}

// TODO(tú) 3 · El helper de pruebas está en el paquete dbtest (ver ahí).
//
// TODO(tú) 4 · Health con la BD (ver el bloque en internal/health/health.go).
//
// 📚 Antes de empezar: `go doc github.com/jackc/pgx/v5/pgxpool.New`,
// `go doc github.com/jackc/pgx/v5/pgxpool.Pool.Ping` y la sección
// "Connection pool" del README de pgx.
