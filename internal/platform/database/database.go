// Package database abre el pool de conexiones a Postgres.
package database

// [Esqueleto M03-T01] Completa los TODO(tú) y borra este bloque de pistas al terminar.
//
// Dependencias (agrégalas tú con `go get`, así ves cómo cambia go.mod):
//
//	github.com/jackc/pgx/v5
//	github.com/golang-migrate/migrate/v4
//	github.com/testcontainers/testcontainers-go/modules/postgres
//
// En Kotlin, Spring + HikariCP armaban el pool solos con application.yml. Aquí
// lo armas tú: *pgxpool.Pool ya es un pool (seguro entre goroutines), se crea
// UNA vez en main y se comparte. Nunca crees un pool por request.
//
// TODO(tú) 1 · Connect(ctx context.Context, url string) (*pgxpool.Pool, error)
//   - Trampa 1: pgxpool.New NO se conecta todavía (las conexiones se abren
//     cuando se necesitan). Si la URL apunta a una base apagada, New
//     devuelve un pool sin error. Por eso la tarea pide un Ping: fallar al
//     arrancar es mejor que fallar en el primer request.
//   - Trampa 2: el timeout. Si Postgres no responde, ¿cuánto espera el Ping?
//     Lo que diga el ctx que te pasan. Pon un límite propio con
//     context.WithTimeout. ¿Constante o parámetro? Decídelo y explícalo en el PR.
//   - Trampa 3: si el Ping falla, el pool YA existe. ¿Qué tienes que hacer con
//     él antes de devolver el error?
//   - 🔒 Seguridad: la URL lleva la contraseña
//     (postgres://usuario:CLAVE@host/...). Nunca la metas en el mensaje de
//     error ni en un log. Envuelve el error con contexto sin la URL.
//
// TODO(tú) 2 · Usa Connect en cmd/api/main.go.
//   - ¿Dónde se cierra el pool? Piensa en el orden del apagado: ¿primero
//     srv.Shutdown o primero pool.Close? ¿Qué pasa con un request que sigue
//     en vuelo si cierras el pool antes?
//   - Pregunta para el PR: si la BD está apagada al ARRANCAR, ¿el proceso
//     termina (fail fast) o arranca y reporta DOWN en health? Elige uno y
//     justifícalo. (Pista: piensa en Docker/systemd reiniciando el proceso.)
//
// TODO(tú) 3 · El helper de pruebas está en el paquete dbtest (ver ahí).
//
// TODO(tú) 4 · Health con la BD (ver el bloque en internal/health/health.go).
//
// 📚 Antes de empezar: `go doc github.com/jackc/pgx/v5/pgxpool.New`,
// `go doc github.com/jackc/pgx/v5/pgxpool.Pool.Ping` y la sección
// "Connection pool" del README de pgx.
