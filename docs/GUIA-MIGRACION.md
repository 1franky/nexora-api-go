# Guía de migración: nexora-api (Kotlin) → nexora-api-go (Go)

Objetivo doble:

1. **Aprender Go** construyendo algo real, de lo simple a lo complejo.
2. Terminar con un API en Go que **reemplace** a la de Kotlin sin que web, Android ni
   watch-companion se enteren: misma base de datos, mismo contrato
   ([`contrato/openapi-v1.yaml`](./contrato/openapi-v1.yaml)), mismas reglas.

Documentos relacionados:

| Documento | Para qué |
|---|---|
| [`ANALISIS-API-KOTLIN.md`](./ANALISIS-API-KOTLIN.md) | Qué hace el API actual, reglas de negocio, trampas de compatibilidad |
| [`TAREAS.md`](./TAREAS.md) | **La lista de tareas** que vas a ir marcando, con criterios de aceptación |
| [`EVALUACION.md`](./EVALUACION.md) | Rúbrica con la que reviso cada PR y bitácora de calificaciones |
| [`DATOS-DE-PRUEBA.md`](./DATOS-DE-PRUEBA.md) | Usuarios, ids y escenarios que trae la base de Docker |

---

## 1. Cómo vamos a trabajar

```text
 tú                                         yo (Claude)
 ──                                         ──────────
 1. Tomas la siguiente tarea de TAREAS.md
 2. git switch -c tarea/M02-T03-registro
 3. Programas + pruebas + `make check`
 4. git push y abres PR a main
 5. "revisa el PR #N"            ───────►   6. Leo el diff, corro pruebas y paridad
                                            7. Comentarios en el PR (línea por línea)
                                            8. Calificación con la rúbrica
 9. Corriges lo que haga falta   ◄───────
10. Mergeas (squash) y marcas [x] la tarea   11. Registro la nota en EVALUACION.md
```

Reglas del juego:

- **Una tarea = una rama = un PR.** PRs chicos se revisan mejor y se aprende más.
- **Escribe tú el código.** Puedes preguntarme dudas conceptuales ("¿qué es un
  receiver?", "¿por qué no compila esto?") — te explico con ejemplos que **no** son la
  solución de la tarea. Si me pides la solución, te la doy, pero esa tarea queda marcada
  como *asistida* en la bitácora.
- **Nada se mergea con `make check` en rojo** (formato, vet, lint, pruebas).
- Cada módulo termina con una **revisión de cierre**: te hago 3–5 preguntas sobre los
  conceptos de Go del módulo y una mini‑katas de 15 min. Eso también cuenta en la nota.

---

## 2. Decisiones de stack (y por qué)

La regla general: **biblioteca estándar primero**. Solo se agrega una dependencia cuando
la stdlib no lo resuelve bien o es lo que usa toda la industria.

| Necesidad | Elección | Por qué |
|---|---|---|
| HTTP / router | `net/http` (`ServeMux` con patrones `"GET /api/v1/accounts/{id}"`, Go ≥ 1.22) | Aprendes la base sobre la que están hechos todos los frameworks |
| PostgreSQL | `github.com/jackc/pgx/v5` + `pgxpool` | El driver de facto; SQL escrito a mano para que entiendas `Query`/`Scan` |
| Migraciones | `github.com/golang-migrate/migrate/v4` | Lee los mismos `.sql` que Flyway; la base de Docker ya viene en la versión 15 |
| Dinero | `github.com/shopspring/decimal` | Equivalente a `BigDecimal`. **Nunca `float64` para dinero** |
| UUID | `github.com/google/uuid` | Estándar de facto |
| JWT | `github.com/golang-jwt/jwt/v5` | HS256 compatible con los tokens de Kotlin (mismo `JWT_SECRET` → tokens intercambiables) |
| BCrypt / HKDF / etc. | `golang.org/x/crypto` | Mantenido por el equipo de Go |
| Orden en español | `golang.org/x/text/collate` | Equivalente al `Collator` de Java |
| Logs | `log/slog` (stdlib) | Logs estructurados sin dependencias |
| Validación | **paquete propio** (`internal/platform/validate`) | Mensajes en español idénticos a Kotlin y practicas funciones, closures y maps |
| Pruebas | `testing` + `net/http/httptest` + `github.com/google/go-cmp` | Stdlib primero; `go-cmp` para diffs legibles |
| Pruebas con BD | `github.com/testcontainers/testcontainers-go` (módulo postgres) | Igual que Kotlin: un Postgres efímero por suite |
| Jobs programados | `github.com/robfig/cron/v3` | Cron con zona horaria (`CRON_TZ=America/Mexico_City`) |
| Concurrencia | `golang.org/x/sync/errgroup` | Paralelizar consultas del dashboard con cancelación |
| Lint | `golangci-lint` v2 (config en `.golangci.yml`) | El linter que usa todo el mundo |
| Contrato | `github.com/getkin/kin-openapi` (en pruebas) | Validar que tus respuestas cumplen `openapi-v1.yaml` |

Sin ORM a propósito: en Go la norma es SQL explícito. Si al final del módulo 6 te
cansas de escribir `Scan`, evaluamos `sqlc` (genera código a partir de SQL) como tarea extra.

---

## 3. Arquitectura objetivo

```text
nexora-api-go/
├── cmd/
│   └── api/
│       └── main.go              # arma dependencias y arranca el servidor (nada de lógica)
├── internal/                    # todo lo de aquí NO es importable desde otros módulos Go
│   ├── platform/                # piezas técnicas compartidas
│   │   ├── config/              # lee variables de entorno → struct Config
│   │   ├── database/            # pool pgx, helper de transacciones (WithTx)
│   │   ├── httpx/               # JSON, APIError, middlewares (logging, recover, auth, CORS…)
│   │   ├── validate/            # validaciones con mensajes en español
│   │   ├── money/               # tipo Money / helpers sobre decimal
│   │   ├── civil/               # tipos Date ("2026-12-03") y YearMonth ("2026-12")
│   │   └── clock/               # reloj inyectable (Now/Today en America/Mexico_City)
│   ├── user/                    # un paquete por módulo de negocio…
│   ├── auth/
│   ├── category/
│   ├── account/
│   ├── exchangerate/
│   ├── transaction/
│   ├── audit/
│   ├── report/
│   ├── creditcard/
│   ├── installment/
│   ├── budget/
│   ├── notification/
│   ├── dashboard/
│   ├── scheduledcharge/
│   ├── email/
│   └── sat/
├── db/migrations/               # mismos SQL que Flyway (formato golang-migrate)
├── db/seed/seed.sql             # datos de prueba
└── docs/
```

Dentro de cada módulo (ejemplo `internal/category/`):

| Archivo | Equivale en Kotlin a | Contiene |
|---|---|---|
| `category.go` | `domain/Category.kt` | structs y "enums" (`type CategoryType string` + constantes) |
| `repository.go` | `domain/CategoryRepository.kt` | SQL con pgx |
| `service.go` | `domain/CategoryService.kt` | reglas de negocio; recibe interfaces |
| `handler.go` | `web/CategoryController.kt` + `CategoryDtos.kt` | decodifica request, llama al servicio, escribe JSON |
| `*_test.go` | `src/test/...` | pruebas unitarias e integración |

Principios que iremos aplicando (y que reviso en cada PR):

1. **"Accept interfaces, return structs."** El servicio declara la interfaz mínima que
   necesita (`type accountGetter interface { GetOwned(ctx, userID, id) (Account, error) }`);
   así no hay ciclos de imports y es trivial probar con dobles.
2. **`context.Context` como primer parámetro** de todo lo que toca red o base de datos.
3. **Errores como valores.** Nada de `panic` para reglas de negocio: `return fmt.Errorf("…: %w", err)`
   y `errors.Is/As` en el borde HTTP para traducir a 404/400/409.
4. **`main.go` es el único lugar que "cablea"** dependencias (inyección manual, sin framework).
5. **El reloj se inyecta.** Nada de `time.Now()` suelto en la lógica: así pruebas "qué pasa
   el 31 de enero" sin esperar al 31 de enero.

---

## 4. Ruta de aprendizaje por módulos

Ordenados de **menor a mayor complejidad**. Cada módulo introduce conceptos de Go nuevos
y reutiliza los anteriores. Las tareas concretas están en [`TAREAS.md`](./TAREAS.md).

| # | Módulo | Qué construyes | Conceptos de Go nuevos | Dificultad |
|---|---|---|---|---|
| M00 | Preparación | Instalar Go, herramientas, Tour of Go | toolchain, `go mod`, paquetes | ⭐ |
| M01 | Hola HTTP | Servidor, `/actuator/health`, config, apagado limpio | `net/http`, structs, funciones, `os`, señales, `defer` | ⭐ |
| M02 | Plataforma HTTP | `APIError`, JSON, validación, middlewares | interfaces, errores (`errors.Is/As`), closures, tipos de función, table-driven tests | ⭐⭐ |
| M03 | Base de datos + Usuarios | Pool pgx, migraciones, `POST /users` | `context`, pgx, punteros, bcrypt, pruebas de integración | ⭐⭐ |
| M04 | Autenticación | login/refresh/logout, middleware JWT, `/users/me` | JWT, `crypto/*`, valores en `context`, middleware encadenado | ⭐⭐ |
| M05 | Categorías | CRUD completo con propiedad | repositorio/servicio/handler, `PathValue`, collation | ⭐⭐ |
| M06 | Cuentas + tipo de cambio | Cuentas, `summary`, cliente HTTP externo con caché | `decimal`, `http.Client`, timeouts, upsert, dobles de prueba | ⭐⭐⭐ |
| M07 | Movimientos y transferencias | Ingresos, gastos, transferencias, editar/borrar, auditoría | **transacciones de BD**, `defer tx.Rollback`, consistencia | ⭐⭐⭐ |
| M08 | Auditoría y reportes | `GET /audit-log`, `GET /reports` | `time`, maps, `slices`/`sort`, **genéricos** | ⭐⭐⭐ |
| M09 | Tarjetas de crédito | Ciclo de facturación, compras, pagos | funciones puras, pruebas exhaustivas de fechas, composición | ⭐⭐⭐⭐ |
| M10 | MSI / MCI | Planes a meses, cuotas, próximo pago | redondeo con decimal, romper ciclos con interfaces | ⭐⭐⭐⭐ |
| M11 | Presupuestos y notificaciones | Progreso de presupuestos, alertas, job diario | **goroutines**, `cron`, cancelación con `context`, apagado limpio de jobs | ⭐⭐⭐⭐ |
| M12 | Dashboard | Agregado de todo | **`errgroup`**, concurrencia, benchmarks | ⭐⭐⭐⭐ |
| M13 | Cargos programados | Reglas recurrentes + job con `FOR UPDATE` | bloqueos pesimistas, carreras (`go test -race`), idempotencia | ⭐⭐⭐⭐ |
| M14 | Transversales | Idempotency-Key, rate limit, CORS, recuperación de contraseña, contrato OpenAPI | `sync.Mutex`, `ResponseWriter` envuelto, `io`, email por HTTP | ⭐⭐⭐⭐ |
| M15 | SAT (jefe final) | e.firma cifrada, SOAP, XMLDSig, CFDI, PDF | `crypto/aes` GCM, `crypto/x509`, `encoding/xml`, `archive/zip` | ⭐⭐⭐⭐⭐ |
| M16 | Producción y corte | Dockerfile, CI, paridad total, plan de reemplazo | builds multi-stage, binarios estáticos, observabilidad | ⭐⭐⭐ |

### Por qué este orden

- **M01–M02** no tocan la base: te concentras en la sintaxis y en cómo Go maneja HTTP y errores.
- **M03–M05** introducen la base de datos con módulos de reglas simples.
- **M06–M08** agregan dinero, transacciones y agregaciones: el corazón financiero.
- **M09–M10** son lógica de fechas pura con muchas aristas: ideal para dominar las pruebas en tabla.
- **M11–M13** introducen la concurrencia (lo más característico de Go) cuando ya dominas el resto.
- **M14** son piezas transversales que requieren entender bien `http.Handler`.
- **M15** es opcional para "pasar" el curso, pero necesario para el reemplazo total.

---

## 5. Detalle de cada módulo

> Formato: **Objetivo · Conceptos · Lecturas · Referencia Kotlin · Trampas**.
> Las lecturas son en inglés (la documentación oficial de Go lo es); el resto del curso es en español.

### M00 — Preparación
- **Objetivo:** tener Go y las herramientas funcionando, y una primera pasada por el lenguaje.
- **Conceptos:** `go run/build/test`, `go.mod`, paquetes, visibilidad por mayúscula, `gofmt`.
- **Lecturas:** [A Tour of Go](https://go.dev/tour/) (Basics + Methods and interfaces) ·
  [How to Write Go Code](https://go.dev/doc/code) · [Effective Go](https://go.dev/doc/effective_go) (léelo en diagonal, volverás a él).
- **Trampas:** en Go no hay clases, herencia ni excepciones. Viniendo de Kotlin, lo que más
  cuesta es aceptar el `if err != nil` en cada paso: es a propósito.

### M01 — Hola HTTP
- **Objetivo:** un binario que levanta un servidor en el puerto configurado, responde
  `GET /actuator/health` igual que Spring y se apaga limpio con Ctrl+C.
- **Conceptos:** `http.ServeMux`, `http.HandlerFunc`, `encoding/json`, structs con tags,
  `os.LookupEnv`, `signal.NotifyContext`, `http.Server.Shutdown`, `defer`.
- **Lecturas:** [Go by Example: HTTP Server](https://gobyexample.com/http-server) ·
  [Routing enhancements in Go 1.22](https://go.dev/blog/routing-enhancements).
- **Referencia Kotlin:** `application.yml`, `NexoraApiApplication.kt`.
- **Trampas:** `http.ListenAndServe` bloquea; el apagado limpio requiere lanzar el servidor en una goroutine.

### M02 — Plataforma HTTP
- **Objetivo:** el "kit" que usarán todos los handlers: respuesta JSON, `APIError`, errores de
  dominio → HTTP, decodificación estricta de JSON, validación con mensajes en español,
  middlewares de logging y recuperación de pánicos.
- **Conceptos:** interfaces (`error` es una interfaz), errores centinela y tipos de error,
  `errors.Is`/`errors.As`, `%w`, funciones como valores, middlewares `func(http.Handler) http.Handler`,
  pruebas en tabla, `httptest.NewRecorder`.
- **Lecturas:** [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors) ·
  [Go by Example: Errors](https://gobyexample.com/errors) · [Table driven tests](https://go.dev/wiki/TableDrivenTests).
- **Referencia Kotlin:** `common/web/APIError.kt`, `GlobalExceptionHandler.kt`, `common/domain/DomainExceptions.kt`.
- **Trampas:** un `nil` de tipo concreto guardado en una interfaz **no es** `nil`
  (`var e *MyErr = nil; var err error = e; err != nil` → `true`).

### M03 — Base de datos + Usuarios
- **Objetivo:** conectar a Postgres con `pgxpool`, correr migraciones en pruebas y exponer
  `POST /api/v1/users`.
- **Conceptos:** `context.Context`, `pgxpool.Pool`, `QueryRow(...).Scan(...)`, `pgx.ErrNoRows`,
  códigos de error de Postgres (`23505` = unique violation), punteros para opcionales,
  `golang.org/x/crypto/bcrypt`, testcontainers.
- **Lecturas:** [pgx README](https://github.com/jackc/pgx) · [Go Concurrency Patterns: Context](https://go.dev/blog/context).
- **Referencia Kotlin:** `user/`, `common/domain/BaseEntity.kt`, `B7AuthTests.kt`.
- **Trampas:** el índice único es `lower(email)`; compara emails sin distinguir mayúsculas.

### M04 — Autenticación
- **Objetivo:** login, refresh con rotación, logout, middleware que valida el Bearer token y
  pone el `userID` en el contexto, `GET /users/me`.
- **Conceptos:** `golang-jwt/jwt/v5`, `crypto/rand`, `crypto/sha256`, `encoding/base64`
  (URL sin padding vs estándar), claves de contexto con tipo propio, encadenar middlewares.
- **Referencia Kotlin:** `auth/domain/AuthService.kt`, `config/JwtConfig.kt`, `config/SecurityConfig.kt`.
- **Trampas:** el hash del refresh token es **SHA-256 en base64 estándar** (con padding) y el
  token en claro es **base64url sin padding**: si los mezclas, los tokens emitidos por Kotlin no
  funcionarán en Go y viceversa.

### M05 — Categorías
- **Objetivo:** primer CRUD completo con el patrón repositorio/servicio/handler y la regla
  "lo ajeno es 404".
- **Conceptos:** `r.PathValue("id")`, `uuid.Parse`, tipos "enum" (`type CategoryType string`),
  métodos con receptor, `x/text/collate`.
- **Referencia Kotlin:** `category/`, `CategoryManagementTests.kt`.

### M06 — Cuentas + tipo de cambio
- **Objetivo:** cuentas, saldo disponible/patrimonio en MXN y el cliente de Frankfurter con caché en BD.
- **Conceptos:** `decimal.Decimal`, `http.Client` con timeouts, `httptest.NewServer` como doble
  del API externa, `INSERT … ON CONFLICT`, interfaces para inyectar el cliente.
- **Referencia Kotlin:** `account/`, `exchangerate/`, `ExchangeRateConversionTests.kt`.
- **Trampas:** `decimal` serializa a string por defecto; el reloj del "24 h de frescura" debe ser inyectable.

### M07 — Movimientos y transferencias
- **Objetivo:** el ledger. Cada operación (movimiento + saldo + auditoría) en **una** transacción.
- **Conceptos:** `pool.Begin`, `defer tx.Rollback(ctx)` (no-op tras `Commit`), interfaz `DBTX`
  común a pool y tx, helper `WithTx(ctx, func(tx) error)`, `UPDATE … RETURNING`.
- **Referencia Kotlin:** `transaction/`, `audit/`, `B2FinanzasBasicasTests.kt`, `TransactionEditDeleteTests.kt`, `TransactionListingTests.kt`.
- **Trampas:** en Kotlin la transacción se propaga sola entre servicios; en Go **la pasas tú**.

### M08 — Auditoría y reportes
- **Objetivo:** `GET /audit-log` y `GET /reports` con agregaciones por categoría y por mes.
- **Conceptos:** genéricos (`func SumBy[T any](items []T, f func(T) decimal.Decimal) decimal.Decimal`),
  `maps`, `slices.SortFunc`, `time.Date`/`AddDate`, tipo `YearMonth`.
- **Referencia Kotlin:** `audit/`, `report/`, `ReportTests.kt`.

### M09 — Tarjetas de crédito
- **Objetivo:** el calculador del ciclo de facturación (función pura) y tarjetas, compras, pagos.
- **Conceptos:** funciones puras sin dependencias, pruebas en tabla con decenas de casos,
  `time.Month`, fin de mes, composición de servicios.
- **Referencia Kotlin:** `creditcard/`, `BillingCycleCalculatorTests.kt`, `B3TarjetasCreditoTests.kt`.
- **Trampas:** `time.Date(2027, 2, 31, …)` **normaliza** a 3 de marzo; tú necesitas *recortar* a 28.

### M10 — MSI / MCI
- **Objetivo:** planes a meses, cuotas, pago de cuota y el "próximo pago" de cada tarjeta.
- **Conceptos:** redondeo (`Truncate`, `Round`) con decimal, romper ciclos de dependencias con
  interfaces, consultas en lote para evitar N+1.
- **Referencia Kotlin:** `installment/`, `creditcard/domain/CardPaymentScheduleService.kt`, `B4MsiMciTests.kt`.

### M11 — Presupuestos y notificaciones
- **Objetivo:** progreso de presupuestos, generación de notificaciones con deduplicación y un
  job diario que se apaga limpio con el servidor.
- **Conceptos:** goroutines, `robfig/cron`, `context` de cancelación compartido con el servidor,
  `sync.WaitGroup`, `log/slog` en jobs.
- **Referencia Kotlin:** `budget/`, `notification/`, `B15PresupuestosTests.kt`, `B6NotificacionesTests.kt`.

### M12 — Dashboard
- **Objetivo:** el endpoint más pesado, armado con lo que ya existe, con consultas en paralelo.
- **Conceptos:** `errgroup.WithContext`, cuándo **no** paralelizar, `testing.B` (benchmarks), `pprof` básico.
- **Referencia Kotlin:** `dashboard/`, `B5DashboardTests.kt`.

### M13 — Cargos programados
- **Objetivo:** reglas recurrentes que generan movimientos, con job que no duplica aunque corra dos veces.
- **Conceptos:** `SELECT … FOR UPDATE`, transacción por elemento, pruebas de concurrencia con
  goroutines y `go test -race`.
- **Referencia Kotlin:** `scheduledcharge/`, `plan-cargos-programados.md`, `B14CargosProgramadosTests.kt`.

### M14 — Transversales
- **Objetivo:** Idempotency-Key, rate limiting, CORS, forgot/reset password con email (Resend) y
  una prueba que valida tus respuestas contra `openapi-v1.yaml`.
- **Conceptos:** envolver `http.ResponseWriter`, `io.ReadAll` + `io.NopCloser`, `sync.Mutex`,
  mapas concurrentes, interfaz `EmailSender` con implementación de consola para dev.
- **Referencia Kotlin:** `common/web/IdempotencyFilter.kt`, `RateLimitFilter.kt`, `email/`, `B8IdempotenciaTests.kt`, `B10PasswordResetTests.kt`.

### M15 — SAT (jefe final)
- **Objetivo:** paridad completa con el módulo SAT.
- **Conceptos:** `crypto/aes` + `cipher.NewGCM`, `crypto/x509`, PKCS#8 cifrado
  (`github.com/youmark/pkcs8`), firma XMLDSig (`github.com/russellhaering/goxmldsig`),
  `encoding/xml`, `archive/zip`, generación de PDF y QR.
- **Referencia Kotlin:** `sat/`, `plan-integracion-sat.md`, `sat-ws-descarga-masiva-cfdi-recibidos.md`.
- **Trampas:** es el dato más sensible del sistema. **Nunca** uses una e.firma real en pruebas
  ni la subas al repo; usa los certificados de prueba públicos del SAT.

### M16 — Producción y corte
- **Objetivo:** imagen Docker mínima, CI completo y un plan de reemplazo sin downtime
  (ejecutar ambas versiones contra la misma base y comparar respuestas antes de cambiar el tráfico).
- **Conceptos:** `CGO_ENABLED=0`, imágenes `distroless`, `-ldflags` para versión, healthchecks, métricas.

---

## 6. Paridad con Kotlin: comparar respuestas

La forma más honesta de saber si tu endpoint está bien es **compararlo con el original**.
La base de Docker es compatible con el API de Kotlin, así que puedes correr las dos versiones
a la vez contra los mismos datos:

```bash
make kotlin-up        # API Kotlin en http://localhost:3005 (necesita ../nexora-api)
make run              # tu API Go en http://localhost:3015
./scripts/paridad.sh GET /api/v1/categories      # compara ambas respuestas
```

`paridad.sh` hace login como Ana en ambas, pide la misma ruta y muestra el `diff` del JSON
normalizado (ignora `timestamp`). Como las dos usan el mismo `JWT_SECRET`, un token emitido
por una funciona en la otra.

> Ojo: los endpoints de escritura modifican la base compartida. Si los datos se ensucian,
> `make db-reset` la deja como nueva.

---

## 7. Glosario Kotlin → Go (chuleta)

| Kotlin / Spring | Go |
|---|---|
| `data class Foo(val a: Int)` | `type Foo struct { A int }` |
| `enum class Status { A, B }` | `type Status string; const ( StatusA Status = "A"; … )` |
| `val x: String?` | `x *string` (o `sql.Null*` / `pgtype.*` en la capa de BD) |
| `throw NotFoundException("…")` | `return Foo{}, fmt.Errorf("…: %w", ErrNotFound)` |
| `@ControllerAdvice` | función `writeError(w, r, err)` con `errors.Is/As` |
| `@Transactional` | `tx, _ := pool.Begin(ctx); defer tx.Rollback(ctx); …; tx.Commit(ctx)` |
| `@Service` + constructor injection | `func NewService(repo Repo, clock Clock) *Service` y cableado en `main.go` |
| `@Scheduled(cron=…)` | `cron.New(cron.WithLocation(loc)).AddFunc(…)` en una goroutine |
| `OncePerRequestFilter` | `func(next http.Handler) http.Handler` |
| `@AuthenticationPrincipal` | `userID, ok := auth.UserIDFrom(r.Context())` |
| `List<T>.map { }` | `for` (sí, un `for`; o un genérico propio) |
| `BigDecimal` | `decimal.Decimal` |
| `LocalDate` / `YearMonth` | `civil.Date` / `civil.YearMonth` (tipos tuyos) |
| JUnit + Testcontainers | `testing` + testcontainers-go |
