// Package users registra usuarios: POST /api/v1/users.
package users

// [Esqueleto M03-T02] Completa los TODO(tú) y borra este bloque de pistas al terminar.
//
// Referencia Kotlin: user/web/UserDtos.kt, UserController.kt, domain/UserService.kt.
// Esquema: tabla users en db/migrations/000002 (+ created_by en 000009).
//
// Organiza en tres piezas, aunque por ahora todas vivan en este paquete:
// handler (HTTP), servicio (reglas) y repositorio (SQL). En M03-T03 el
// servicio dejará de depender de *pgxpool.Pool y pasará a depender de una
// interfaz. Si hoy las separas bien, ese cambio es pequeño.
//
// TODO(tú) 1 · Tipos. RegisterUserRequest {email, password, displayName} y
//   UserResponse {id, email, displayName, createdAt}. Los nombres JSON van en
//   camelCase, y en el MISMO orden que Kotlin (compara con el contrato
//   docs/contrato/openapi-v1.yaml). ⚠️ UserResponse NUNCA lleva el hash.
//
// TODO(tú) 2 · Validación con tu paquete validate. Mensajes EXACTOS de Kotlin:
//   - email:       "El email es obligatorio." / "El email no es válido."
//   - password:    "La contraseña es obligatoria." / "La contraseña debe tener al menos 8 caracteres."
//   - displayName: "El nombre es obligatorio."
//   Recuerda las reglas de paridad de M02-T04 (¿@Email acepta ""? ¿@Size
//   evalúa ""?). Con password "" Kotlin devuelve DOS errores en el mismo campo.
//
// TODO(tú) 3 · Servicio Register.
//   - Email: strings.TrimSpace + strings.ToLower. displayName: TrimSpace.
//   - BCrypt: golang.org/x/crypto/bcrypt con bcrypt.DefaultCost (10, igual
//     que BCryptPasswordEncoder de Spring). Con prefijo $2a$ los dos lados se
//     entienden; es el criterio de aceptación de "login en Kotlin".
//     Trampa: bcrypt solo usa 72 bytes, y GenerateFromPassword devuelve
//     ErrPasswordTooLong si hay más. ¿Qué responde tu API? Pruébalo también
//     en Kotlin con una contraseña de 80 caracteres.
//     Decide y explícalo en el PR.
//   - id: uuid.New() (github.com/google/uuid). status: "ACTIVE".
//     created_by: NULL (en el auto-registro no hay usuario autenticado).
//   - Fechas: time.Now().UTC(). Trampa: Postgres guarda MICROsegundos y Go
//     tiene nanosegundos. Si respondes el time.Time que generaste, el
//     createdAt del POST no coincide con el que leerás después de la BD.
//     Busca time.Time.Truncate, o usa RETURNING.
//
// TODO(tú) 4 · Email duplicado → 409 "Ya existe una cuenta registrada con ese email."
//   - El índice único es ux_users_email ON users (lower(email)): la BD ya
//     compara sin mayúsculas.
//   - Opción A: SELECT antes de insertar (como Kotlin, existsByEmailIgnoreCase).
//     Problema: dos registros simultáneos pasan los dos el SELECT.
//   - Opción B: INSERT directo y traducir la violación de unicidad. Con pgx:
//     errors.As(err, &pgErr) con *pgconn.PgError y pgErr.Code == "23505"
//     (pgerrcode.UniqueViolation si quieres la constante).
//   - ¿Cuál eliges y por qué? (pregunta para el PR). El error sale como
//     apperr de conflicto, así WriteError ya lo convierte en 409.
//
// TODO(tú) 5 · Handler y ruta.
//   - DecodeJSON → validar → servicio → WriteJSON(w, 201, resp). Errores → WriteError.
//   - Register(mux, …) como en health. Ruta "POST /api/v1/users".
//   - Conéctalo en cmd/api/main.go. Ojo: hoy newServer recibe health.Database
//     y users necesita el pool. ¿Cambias la firma o la armas distinto?
//
// TODO(tú) 6 · Formato de createdAt (paridad). Java Instant imprime los
//   decimales en grupos de 3 (".120" ms, ".123450" µs) y Go RFC3339Nano quita
//   TODOS los ceros (".12"). Compara con ./scripts/paridad.sh y, si difiere,
//   anótalo en el PR (se resuelve en M06 con tipos propios; aquí solo detéctalo).
//
// 📚 `go doc golang.org/x/crypto/bcrypt`, `go doc github.com/jackc/pgx/v5/pgconn.PgError`,
// `go doc time.Time.Truncate`.
