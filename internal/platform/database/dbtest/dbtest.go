// Package dbtest levanta un Postgres desechable para las pruebas de integración.
package dbtest

// [Esqueleto M03-T01] Completa los TODO(tú) y borra este bloque de pistas al terminar.
//
// ¿Por qué un paquete aparte y no un archivo _test.go? Los _test.go solo los
// ve su propio paquete. En M03-T02 las pruebas de users necesitarán una BD, y
// en M05 las de categories, etc. Un paquete normal (dbtest) lo pueden
// importar todas. Lo mismo hace la stdlib con net/http/httptest.
//
// TODO(tú) 1 · New(t *testing.T) *pgxpool.Pool
//   Arranca un contenedor postgres:16-alpine (la MISMA imagen que compose.yaml),
//   aplica las migraciones y devuelve un pool conectado. Si algo falla:
//   t.Fatalf, sin devolver el error. Un helper de pruebas que devuelve error
//   obliga a cada prueba a repetir el mismo if.
//   - Llama t.Helper() primero: así, si falla, el error apunta a la línea de
//     la prueba que llamó a New y no a dbtest.
//   - Limpieza con t.Cleanup: el pool y el contenedor. ¿En qué orden? Los
//     Cleanup corren al revés de como se registran (como defer).
//     testcontainers.CleanupContainer(t, ctr) ya registra el suyo.
//   - Módulo: github.com/testcontainers/testcontainers-go/modules/postgres.
//     Mira `go doc .../modules/postgres.Run` y las opciones With* y
//     BasicWaitStrategies (sin una estrategia de espera, a veces te conectas
//     antes de que Postgres acepte conexiones).
//   - ConnectionString(ctx, "sslmode=disable") te da la URL. Usa TU Connect
//     de database para abrir el pool: así la prueba también lo cubre.
//
// TODO(tú) 2 · Migraciones con golang-migrate (las mismas db/migrations que
//   aplica db/init en Docker).
//   - El driver se registra con un import en blanco (`_ "..."`), como
//     database/sql. Necesitas dos: uno de source (de dónde salen los .sql) y
//     uno de database. Para pgx v5 el esquema de la URL es pgx5:// (no
//     postgres://): ¿cómo conviertes una en la otra?
//   - m.Up() devuelve migrate.ErrNoChange si no había nada que aplicar. Eso
//     no es un fallo. Compáralo con errors.Is.
//   - Trampa: la ruta. `go test` corre con el directorio del PAQUETE como
//     directorio actual, no la raíz del repo. Una ruta relativa
//     "db/migrations" funciona desde un paquete y falla desde otro. Opciones:
//       a) go:embed. Un paquete en db/ que embebe migrations/*.sql, más el
//          source iofs de migrate. Funciona igual desde cualquier paquete
//          y también en el binario.
//       b) runtime.Caller(0) para ubicar este archivo y subir hasta la raíz.
//     Elige una y explica en el PR por qué.
//   - Verifica la versión con m.Version(): debe ser 15 y dirty=false.
//
// TODO(tú) 3 · Decide qué pasa si Docker no está corriendo (el CI sí lo tiene).
//   ¿Falla la prueba o se salta (t.Skip)? Si se salta en tu Mac, ¿cómo te
//   enteras de que nunca corrió? Una opción: saltar solo con `go test -short`
//   (testing.Short()). Explica tu decisión en el PR.
//
// Costo: cada contenedor tarda ~3–6 s. Por ahora, uno por prueba está bien. Si
// en M03-T02 hay muchas pruebas, la idea es compartirlo con TestMain. No lo
// optimices todavía.
