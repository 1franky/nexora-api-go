# Lista de tareas

Marca `[x]` cuando el PR de la tarea esté mergeado. Rama sugerida: `tarea/<ID>-<slug>`
(ej. `tarea/M03-T02-registro`). Cada tarea dice **qué** debe pasar, no **cómo**:
el cómo es lo que vas a aprender. Contexto de cada módulo en [`GUIA-MIGRACION.md`](./GUIA-MIGRACION.md).

Convenciones para todas las tareas:

- Rutas bajo `/api/v1`. Respuestas y errores según [`contrato/openapi-v1.yaml`](./contrato/openapi-v1.yaml).
- "**Paridad**" = `./scripts/paridad.sh` muestra cero diferencias contra Kotlin para esa ruta.
- "**Lo ajeno es 404**" = pedir un recurso de Beto con el token de Ana responde 404 con el mismo
  mensaje que si no existiera.
- `make check` en verde es requisito de todo PR (no se repite en cada tarea).
- Datos de prueba: [`DATOS-DE-PRUEBA.md`](./DATOS-DE-PRUEBA.md).

Progreso: **13 / 68**

---

## M00 — Preparación ⭐

- [x] **M00-T01 · Instalar el entorno.** `brew install go golangci-lint golang-migrate`. Verifica
  `go version` (1.27 o superior), `golangci-lint --version` (v2), `migrate -version`. Configura tu editor con
  `gopls` (VS Code: extensión "Go"; JetBrains: GoLand o plugin Go).
  - ✅ Pega en el PR de M00-T03 la salida de los tres comandos.
- [ ] **M00-T02 · Tour of Go.** Completa *Basics*, *Methods and interfaces* y *Generics* de
  <https://go.dev/tour/>. Guarda en `katas/tour/` 3 ejercicios que te hayan costado (con tu solución).
  - ✅ Los 3 ejercicios compilan y tienen una prueba `_test.go` cada uno.
- [x] **M00-T03 · Inicializar el módulo.** `go mod init github.com/1franky/nexora-api-go`, crea
  `cmd/api/main.go` que imprima `nexora-api-go arrancando` y termina. `make run` debe ejecutarlo.
  - ✅ `go build ./...` y `go vet ./...` pasan; el CI de GitHub corre en verde por primera vez.
- [x] **M00-T04 · Levantar la base.** `make db-up`, conéctate con `make db-psql` (o TablePlus a
  `localhost:5433`) y responde en el PR, con la consulta SQL que usaste: ¿cuál es el saldo de
  "Nómina BBVA"? ¿cuántas cuotas PENDING tiene el plan de Liverpool?
  - ✅ Consultas correctas en la descripción del PR (puede ser el mismo PR que M00-T03).

## M01 — Hola HTTP ⭐

- [x] **M01-T01 · Configuración.** Paquete `internal/platform/config` con `Load() (Config, error)`
  que lee de entorno: `SERVER_PORT` (default 3015), `DATABASE_URL`, `JWT_SECRET`,
  `JWT_ACCESS_TOKEN_TTL_MINUTES` (15), `JWT_REFRESH_TOKEN_TTL_DAYS` (30), `CORS_ALLOWED_ORIGINS`
  (lista separada por comas). Variables nuevas se irán agregando en módulos posteriores.
  - ✅ Error claro si falta una obligatoria o si `JWT_SECRET` tiene < 32 bytes.
  - ✅ Prueba en tabla con `t.Setenv` cubriendo defaults, valores inválidos y lista de orígenes.
- [x] **M01-T02 · Servidor y health.** `GET /actuator/health` → `200 {"groups":["liveness","readiness"],"status":"UP"}`.
  Rutas registradas con patrones de Go 1.22 (`"GET /actuator/health"`).
  - ✅ Prueba con `httptest`. Un `POST /actuator/health` responde 405.
- [x] **M01-T03 · Apagado limpio.** Con Ctrl+C el servidor deja de aceptar conexiones, espera
  hasta 10 s a las peticiones en curso y sale con código 0. Logs con `log/slog` (JSON en prod,
  texto en dev según `APP_ENV`).
  - ✅ Explica en el PR, con tus palabras, qué hace `signal.NotifyContext` y por qué `ListenAndServe`
    corre en una goroutine.

## M02 — Plataforma HTTP ⭐⭐

- [x] **M02-T01 · Errores de dominio.** Paquete con `ErrNotFound`, `ErrBusinessRule`, `ErrConflict`,
  `ErrUnauthorized`, `ErrForbidden` y una forma de llevar el mensaje en español
  (ej. `type DomainError struct{ Kind error; Message string }` con `Unwrap`).
  - ✅ `errors.Is(err, ErrNotFound)` funciona aunque el error venga envuelto con `%w` dos veces.
- [x] **M02-T02 · JSON y APIError.** `httpx.WriteJSON(w, status, v)` y
  `httpx.WriteError(w, r, err)` que traduce errores de dominio a `APIError`
  (`timestamp` UTC, `status`, `error` = reason phrase, `message`, `path`, `fieldErrors: []`).
  Un error desconocido → 500 con mensaje genérico y log del error real (nunca filtrar detalles internos).
  - ✅ Prueba en tabla: cada tipo de error → código y cuerpo esperados. `fieldErrors` sale `[]`, nunca `null`.
- [x] **M02-T03 · Decodificar requests.** `httpx.DecodeJSON(r, &dst)`: rechaza JSON mal formado,
  campos desconocidos (`DisallowUnknownFields`) y cuerpos > 1 MB → 400 con `APIError`.
  - ✅ Pruebas para cada caso.
- [x] **M02-T04 · Validación.** Paquete `validate` con un acumulador de errores de campo y
  helpers (`Required`, `Email`, `MinLen`, `Pattern`, `OneOf`, `Positive`…). Si hay errores →
  400 `"La solicitud contiene datos inválidos."` + `fieldErrors` con los **mismos mensajes que Kotlin**
  (búscalos en los `*Dtos.kt`).
  - ✅ Pruebas en tabla del validador. Cero dependencias externas.
- [x] **M02-T05 · Middlewares.** `Logging` (método, ruta, status, duración — necesitarás envolver
  `ResponseWriter`), `Recover` (un `panic` → 500 + log, el servidor sigue vivo) y `Chain(h, mws...)`.
  - ✅ Prueba de que un handler que hace `panic` devuelve 500 y la siguiente petición funciona.

## M03 — Base de datos + Usuarios ⭐⭐

- [x] **M03-T01 · Pool y migraciones.** `internal/platform/database`: `Connect(ctx, url) (*pgxpool.Pool, error)`
  con ping y timeout. Helper de pruebas que levanta Postgres con testcontainers y aplica
  `db/migrations` con golang-migrate. Health pasa a reportar `DOWN` (503) si la BD no responde.
  - ✅ Una prueba de integración que arranca el contenedor y hace `SELECT 1`.
  - ✅ `migrate -path db/migrations -database "$DATABASE_URL" version` contra la base de Docker dice `15`.
- [x] **M03-T02 · Registro.** `POST /users` (`RegisterUserRequest` → `201 UserResponse`). Email en
  minúsculas y sin espacios, BCrypt, id con `uuid.New()`, `created_at/updated_at` en UTC.
  Email duplicado (sin importar mayúsculas) → `409 "Ya existe una cuenta registrada con ese email."`.
  - ✅ Pruebas de integración: alta OK, duplicado con otra capitalización, validaciones.
  - ✅ Un usuario creado con tu API puede hacer login en el API de Kotlin (BCrypt compatible).
- [ ] **M03-T03 · Repositorio con interfaces.** El servicio de usuarios depende de una interfaz,
  no de `*pgxpool.Pool`. Prueba unitaria del servicio con un doble en memoria (sin BD).
  *Ampliada el 2026-12-17: lo de arriba ya quedó en M03-T02 (#15).* Además:
  reloj inyectable en el servicio (la hora no sale de `time.Now()` directo) y
  `FindByEmail` en el repositorio (sin distinguir mayúsculas; "no existe" ≠ error de BD), que usará M04-T01.
  - ✅ Explica en el PR por qué la interfaz la declara el **servicio** y no el repositorio.
  - ✅ La mutación "sin `Truncate`" muere también en macOS, sin depender del reloj real.
  - ✅ Prueba de integración de `FindByEmail`: encontrado (otra capitalización) y no encontrado.

## M04 — Autenticación ⭐⭐

- [ ] **M04-T01 · Emitir tokens.** `POST /auth/login` → `TokenResponse`. JWT HS256 con
  `iss=nexora-api`, `sub`, `iat`, `exp`, `jti`. Refresh token opaco (32 bytes, base64url sin padding),
  guardado como SHA-256 base64 en `refresh_tokens`. Usuario `DISABLED` o credenciales malas →
  `401 "Email o contraseña inválidos."` (mismo mensaje en ambos casos).
  - ✅ Un access token emitido por Go es aceptado por Kotlin (`GET /users/me` en :3005) y viceversa.
- [ ] **M04-T02 · Middleware de autenticación.** Valida `Authorization: Bearer …`, firma,
  expiración e issuer; guarda el `userID` en el contexto (`auth.UserIDFrom(ctx)`). Sin token o
  token inválido → 401 **sin cuerpo** con `WWW-Authenticate: Bearer`. Rutas públicas: `POST /users`,
  `/auth/**`, `/actuator/health`.
  - ✅ Pruebas: sin header, token expirado, firmado con otra clave, `alg: none`.
- [ ] **M04-T03 · `GET /users/me`.** Paridad.
- [ ] **M04-T04 · Refresh y logout.** Rotación (el usado queda revocado), reutilizar uno revocado
  → 401, logout idempotente → 204.
  - ✅ Prueba del flujo completo login → refresh → refresh con el viejo (401) → logout → refresh (401).

## M05 — Categorías ⭐⭐

- [ ] **M05-T01 · Crear y listar.** `POST /categories` (201), `GET /categories` ordenado en español
  (`x/text/collate`, `"Útiles escolares"` antes de `"Viajes"`), incluye archivadas.
  - ✅ Paridad en `GET`.
- [ ] **M05-T02 · Renombrar, archivar, activar.** `PATCH /{id}`, `POST /{id}/archive`, `POST /{id}/activate`.
  Id mal formado → 400; lo ajeno es 404 `"Categoría no encontrada."`.
  - ✅ Pruebas de propiedad usando la categoría de Beto (`30000000-…-0000000000b2`).

## M06 — Cuentas + tipo de cambio ⭐⭐⭐

- [ ] **M06-T01 · Dinero y fechas en JSON.** Paquetes `money` (o configuración global de `decimal`) y
  `civil` con `Date` (`"2026-12-03"`) y `YearMonth` (`"2026-12"`): `MarshalJSON`, `UnmarshalJSON`,
  y lectura/escritura con pgx.
  - ✅ Pruebas de ida y vuelta JSON y BD. `decimal` sale como número, no string.
- [ ] **M06-T02 · CRUD de cuentas.** `POST /accounts` (rechaza `CREDIT_CARD`: esas van por
  `/credit-cards`), `GET /accounts` (por nombre), `GET /{id}`, `PUT /{id}` (solo nombre e inclusiones).
  - ✅ Paridad en `GET /accounts` y `GET /accounts/{id}`.
- [ ] **M06-T03 · Cliente Frankfurter.** Interfaz `RateFetcher` + implementación HTTP con timeouts
  (3 s conexión, 5 s lectura). Moneda no soportada o error → "sin dato" (no `panic`, no 500).
  - ✅ Pruebas con `httptest.NewServer` simulando 200, 404, JSON roto y timeout.
- [ ] **M06-T04 · Servicio de tipo de cambio.** `RateToBase(ctx, currency)`: MXN → 1; caché fresca
  (< 24 h) → caché; si no, consulta y hace upsert; si falla → último conocido; si nunca hubo → 1.
  - ✅ Pruebas con reloj falso para los 5 caminos.
- [ ] **M06-T05 · `GET /accounts/summary`.** Disponible y patrimonio en MXN, escala 4, `HALF_UP`.
  - ✅ Paridad (con el seed: la cuenta en USD debe convertirse a 17.85).

## M07 — Movimientos y transferencias ⭐⭐⭐

- [ ] **M07-T01 · Transacciones de BD.** Interfaz `DBTX` (la cumplen pool y tx) y
  `WithTx(ctx, pool, func(tx pgx.Tx) error) error` que hace commit o rollback (también ante `panic`).
  - ✅ Prueba: si la función devuelve error, nada queda escrito.
- [ ] **M07-T02 · Auditoría.** `audit.Record(ctx, tx, …)` que **exige** recibir la transacción en curso
  (el equivalente a `Propagation.MANDATORY`). `GET /audit-log?limit=` (1–200, default 50).
  - ✅ Paridad en `GET /audit-log`.
- [ ] **M07-T03 · Ingresos y gastos.** `POST /transactions` (solo `INCOME`/`EXPENSE`): categoría del
  mismo tipo y activa, cuenta activa y propia, saldo actualizado y auditoría — todo en una transacción.
  - ✅ Pruebas de cada regla con el mensaje exacto de Kotlin.
- [ ] **M07-T04 · Listar movimientos.** `GET /transactions?accountId=` (opcional), orden `date DESC, created_at DESC`.
  - ✅ Paridad con y sin `accountId`.
- [ ] **M07-T05 · Transferencias.** `POST /transfers`: dos piernas con el mismo `transfer_group_id`,
  misma cuenta origen/destino → 400, una sola fila de auditoría.
  - ✅ Prueba de que si falla la segunda pierna, la primera no queda escrita.
- [ ] **M07-T06 · Editar y borrar.** `PUT /transactions/{id}` (solo `INCOME`/`EXPENSE`, ajusta por la
  diferencia), `DELETE /transactions/{id}` (transferencia borra ambas piernas; pago de tarjeta → 400).
  La regla de "compra ligada a un plan MSI" se completa en M10.
  - ✅ Prueba: crear → editar → borrar deja el saldo exactamente igual al inicial.

## M08 — Auditoría y reportes ⭐⭐⭐

- [ ] **M08-T01 · Genéricos útiles.** `Map`, `Filter`, `GroupBy`, `SumBy` genéricos con pruebas.
  (Antes de usarlos en todo, discute en el PR cuándo un `for` simple es más legible.)
- [ ] **M08-T02 · `GET /reports`.** `from`, `to` obligatorios, `accountId` y `type` opcionales; `from > to` → 400.
  Totales, por categoría (desc), por mes (todos los meses del rango, con cero si no hubo).
  - ✅ Paridad para el rango de los últimos 3 meses, con y sin filtros.

## M09 — Tarjetas de crédito ⭐⭐⭐⭐

- [ ] **M09-T01 · Ciclo de facturación.** Paquete `creditcard` con `ClosingDateOnOrAfter`,
  `PaymentDueDateFor`, `CurrentPaymentCycle` como **funciones puras**.
  - ✅ Porta los 11 casos de `BillingCycleCalculatorTests.kt` + al menos 10 propios (bisiestos,
    diciembre→enero, día 28/29/30/31, día límite = día de corte).
- [ ] **M09-T02 · Alta, consulta y edición.** `POST /credit-cards` (crea cuenta `CREDIT_CARD` + tarjeta en una transacción),
  `GET /credit-cards`, `GET /{id}` (deuda, crédito disponible, próximo corte/pago), `PUT /{id}`.
  - ✅ Paridad en `GET /credit-cards`.
- [ ] **M09-T03 · Compras.** `POST /{id}/purchases` y `PUT /{id}/purchases/{transactionId}`.
- [ ] **M09-T04 · Pagos.** `POST /{id}/payments` (no desde tarjeta ni AFORE/PPR). La parte de marcar
  cuotas pagadas se conecta en M10.

## M10 — MSI / MCI ⭐⭐⭐⭐

- [ ] **M10-T01 · Cálculo del plan.** Función pura que, dado monto, tasa, cuotas y tarjeta, calcula
  interés, total, cuota regular (truncada a 4 decimales), última cuota y fechas.
  - ✅ Prueba: la suma de cuotas es **exactamente** el total para 2…60 cuotas y montos "feos" (ej. 1000.01 a 7).
- [ ] **M10-T02 · Crear y consultar planes.** `POST /credit-cards/{id}/installment-plans`,
  `GET` (idem, sin N+1: una consulta para todas las cuotas), `GET /installment-plans/{id}`.
  - ✅ Paridad con el plan de Liverpool (`50000000-…-000000000001`).
- [ ] **M10-T03 · Editar plan y pagar cuota.** `PUT /installment-plans/{id}` (con cuotas pagadas solo
  campos descriptivos) y `POST …/installments/{iid}/pay` (plan → `COMPLETED` al pagar la última).
- [ ] **M10-T04 · Conectar con pagos y borrado.** El pago de tarjeta marca cuotas vencidas
  (≤ fin del mes del pago); `DELETE /transactions/{id}` rechaza compras ligadas a plan. Sin ciclos de imports.
  - ✅ Explica en el PR qué interfaz usaste para romper el ciclo.
- [ ] **M10-T05 · Próximo pago.** Equivalente a `CardPaymentScheduleService` (periodo de gracia,
  cuotas futuras, compras posteriores al corte). Úsalo en `GET /credit-cards/{id}`.
  - ✅ Paridad del `nextPaymentDueDate` de ambas tarjetas.

## M11 — Presupuestos y notificaciones ⭐⭐⭐⭐

- [ ] **M11-T01 · Presupuestos.** CRUD + progreso (`GET /budgets?month=`, `GET /{id}?month=`):
  gastado en MXN, restante, % con 1 decimal, estado. Unicidad general/por categoría → 409.
  - ✅ Paridad (el seed trae uno `NEAR_LIMIT` y uno `EXCEEDED`).
- [ ] **M11-T02 · Generación de notificaciones.** Pago de tarjeta, cuota por vencer y presupuestos,
  con deduplicación (aprovecha el índice único y `ON CONFLICT DO NOTHING`).
- [ ] **M11-T03 · Endpoints.** `GET /notifications?unreadOnly=` (genera al vuelo y lista),
  `POST /{id}/read`, `POST /read-all` (204).
- [ ] **M11-T04 · Job diario.** A las 08:00 `America/Mexico_City` genera para todos los usuarios;
  el error de un usuario no detiene a los demás; se detiene limpio al apagar el servidor.
  - ✅ Prueba con un "scheduler" inyectable (no esperes a las 8 am en la prueba).

## M12 — Dashboard ⭐⭐⭐⭐

- [ ] **M12-T01 · Versión secuencial.** `GET /dashboard?month=` con todos los campos de `DashboardResponse`.
  - ✅ Paridad completa.
- [ ] **M12-T02 · Versión concurrente.** Paraleliza con `errgroup` lo independiente. Benchmark
  (`testing.B`) antes/después en el PR.
  - ✅ `go test -race` limpio. Si un paso falla, los demás se cancelan.

## M13 — Cargos programados ⭐⭐⭐⭐

- [ ] **M13-T01 · Calculadora.** `FirstOnOrAfter` / `NextAfter` (mensual/anual, día 31 → último día).
  - ✅ Pruebas en tabla (incluye 29 de febrero en bisiesto y no bisiesto).
- [ ] **M13-T02 · CRUD y estados.** `POST`, `GET ?accountId=`, `GET /{id}`, `PUT /{id}`, `pause`,
  `resume`, `DELETE` (cancelación lógica), con las reglas de `plan-cargos-programados.md`.
  Al crear/reanudar se registran en la misma request los cargos ya vencidos.
- [ ] **M13-T03 · Job.** 00:05 `America/Mexico_City`: un `SELECT … FOR UPDATE` y una transacción
  por cargo; notificaciones `SCHEDULED_CHARGE_POSTED` / `FAILED`.
  - ✅ Prueba: dos goroutines procesando a la vez no duplican movimientos (`-race`).

## M14 — Transversales ⭐⭐⭐⭐

- [ ] **M14-T01 · Idempotency-Key.** Middleware para `POST` autenticados: misma key + mismo cuerpo →
  respuesta guardada; cuerpo distinto → 409; solo se guardan 2xx.
- [ ] **M14-T02 · Rate limiting.** Por IP y ruta, con los límites de Kotlin → 429 (cuerpo igual al de Kotlin).
  Limpieza de ventanas viejas para no crecer en memoria.
  - ✅ Prueba con reloj falso. Explica qué pasaría con varias instancias.
- [ ] **M14-T03 · CORS.** Preflight `OPTIONS` y headers según `CORS_ALLOWED_ORIGINS`.
- [ ] **M14-T04 · Recuperación de contraseña.** `forgot-password` / `reset-password` con interfaz
  `EmailSender` (consola en dev, Resend en prod), OTP con BCrypt, intentos máximos, revocación de sesiones.
- [ ] **M14-T05 · Contrato OpenAPI.** Prueba que valida las respuestas de los endpoints principales
  contra `docs/contrato/openapi-v1.yaml` con kin-openapi.
- [ ] **M14-T06 · Herramienta de paridad en Go.** `cmd/paridad`: reemplaza `scripts/paridad.sh` por un
  binario que recorre una lista de rutas y reporta diferencias (practica flags, `http.Client`, JSON genérico).

## M15 — SAT (jefe final) ⭐⭐⭐⭐⭐

- [ ] **M15-T01 · Cifrado.** Envelope encryption AES-256-GCM compatible con `SatCryptoService`
  (lo cifrado por Kotlin se descifra en Go).
- [ ] **M15-T02 · e.firma.** Leer `.cer` (X.509 DER) y `.key` (PKCS#8 cifrado), validar que son pareja,
  extraer RFC y vigencia. `POST/GET/DELETE /sat/certificate` (multipart).
- [ ] **M15-T03 · CFDI.** Parser de CFDI 4.0 con `encoding/xml` (los 3 del seed como casos de prueba),
  `GET /sat/invoices`, `GET /sat/invoices/{id}/xml`, contrapartes.
- [ ] **M15-T04 · Web Service SAT.** Cliente SOAP: autenticación firmada, solicitud, verificación,
  descarga y descompresión. Probado contra un servidor falso con `httptest`.
- [ ] **M15-T05 · Sincronización.** `POST /sat/sync` asíncrono + job 03:00 + notificaciones.
- [ ] **M15-T06 · PDF.** `GET /sat/invoices/{id}/pdf` con QR de verificación.

## M16 — Producción y corte ⭐⭐⭐

- [ ] **M16-T01 · Dockerfile.** Multi-stage, binario estático, imagen distroless, usuario no root,
  versión inyectada con `-ldflags`.
- [ ] **M16-T02 · Compose completo.** Servicio `api` en Go en el mismo compose que Postgres
  (como el de Kotlin), puerto 3005.
- [ ] **M16-T03 · Paridad total.** `cmd/paridad` recorre **todos** los `GET` del contrato con los tres
  usuarios de prueba: cero diferencias.
- [ ] **M16-T04 · Plan de corte.** Documento `docs/PLAN-DE-CORTE.md`: cómo desplegar en el VPS junto a
  Kotlin, comparar en sombra, cambiar el tráfico y revertir si algo falla.
