// Package database abre el pool de conexiones a Postgres.
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// connectionTimeout acota el Ping inicial: si Postgres acepta la conexión TCP
// pero no responde, Connect no se queda colgado esperando al ctx de quien llama.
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
