// [Asistida M03-T01] Paquete database_test (caja negra): dbtest importa
// database, así que una prueba dentro de `package database` que importe dbtest
// formaría un ciclo de imports.
package database_test

import (
	"context"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/1franky/nexora-api-go/internal/platform/database"
	"github.com/1franky/nexora-api-go/internal/platform/database/dbtest"
)

func TestConnect(t *testing.T) {
	pool := dbtest.New(t)
	ctx := t.Context()

	var one int
	if err := pool.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil {
		t.Fatalf("SELECT 1: %v", err)
	}
	if one != 1 {
		t.Errorf("SELECT 1 = %d, want 1", one)
	}

	// Las migraciones quedaron aplicadas: versión 15 (la del último
	// db/migrations/0000NN) y sin dirty. El número va fijo a propósito: si se
	// agrega una migración, esta prueba obliga a revisarla.
	var (
		version int64
		dirty   bool
	)
	if err := pool.QueryRow(ctx, "SELECT version, dirty FROM schema_migrations").Scan(&version, &dirty); err != nil {
		t.Fatalf("leer schema_migrations: %v", err)
	}
	if version != 15 || dirty {
		t.Errorf("schema_migrations = (%d, dirty=%v), want (15, false)", version, dirty)
	}

	var usersTable bool
	if err := pool.QueryRow(ctx, "SELECT to_regclass('public.users') IS NOT NULL").Scan(&usersTable); err != nil {
		t.Fatalf("buscar tabla users: %v", err)
	}
	if !usersTable {
		t.Error("la tabla users no existe: ¿se aplicaron las migraciones?")
	}
}

func TestConnect_Unreachable(t *testing.T) {
	const password = "secreto-prueba"

	tests := []struct {
		name string
		addr func(t *testing.T) string
	}{
		{
			name: "nadie escucha (puerto cerrado)",
			addr: func(*testing.T) string { return "127.0.0.1:1" },
		},
		{
			// Acepta la conexión TCP y nunca contesta el handshake de
			// Postgres: sin timeout propio, Connect esperaría para siempre.
			name: "escucha pero no responde",
			addr: silentListener,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			url := "postgres://nexora:" + password + "@" + tt.addr(t) + "/nexora?sslmode=disable"

			// Contexto SIN deadline: el único límite debe ser el de Connect.
			// Se llama en una goroutine para que, si falta ese límite, la
			// prueba falle a los 10 s en vez de colgarse hasta el timeout de go test.
			errCh := make(chan error, 1)
			go func() {
				pool, err := database.Connect(context.Background(), url) //nolint:contextcheck // a propósito: sin deadline externo
				if err == nil {
					pool.Close()
				}
				errCh <- err
			}()

			var err error
			select {
			case err = <-errCh:
			case <-time.After(10 * time.Second):
				t.Fatal("Connect sigue esperando tras 10 s: ¿falta el timeout propio?")
			}

			if err == nil {
				t.Fatal("Connect() err = nil, want error")
			}
			if strings.Contains(err.Error(), password) {
				t.Errorf("el error expone la contraseña: %v", err)
			}
		})
	}
}

// silentListener abre un puerto que acepta conexiones y no responde nada.
func silentListener(t *testing.T) string {
	t.Helper()

	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	var (
		mu    sync.Mutex
		conns []net.Conn
	)
	t.Cleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		for _, c := range conns {
			_ = c.Close()
		}
	})

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return // el listener se cerró
			}
			mu.Lock()
			conns = append(conns, conn) // se guarda sin responder nada
			mu.Unlock()
		}
	}()

	return ln.Addr().String()
}
