// Package auth emite los tokens de la API: POST /api/v1/auth/login.
package auth

// [Esqueleto M04-T01] Completa los TODO(tú) y borra este bloque al terminar.
//
// Referencia Kotlin: auth/domain/AuthService.kt (login, issueTokenPair,
// buildAccessToken, generateOpaqueToken, hash), auth/web/AuthDtos.kt
// (LoginRequest, TokenResponse), config/JwtConfig.kt (la clave HMAC).
// Esquema: refresh_tokens en db/migrations/000006 (+ created_by en 000009).
//
// Organízalo como users: dto.go, service.go, repository.go, tokens.go,
// handler.go y aquí solo el armado (Register). Mismas reglas de M03: cada
// interfaz la declara quien la consume, reloj inyectado, valores cero útiles.
//
// TODO(tú) 1 · DTOs (dto.go).
//   - LoginRequest {email, password}. Mensajes EXACTOS de Kotlin:
//     email: "El email es obligatorio." / "El email no es válido."
//     password: "La contraseña es obligatoria."  (¡aquí NO hay mínimo de 8!)
//   - TokenResponse {accessToken, refreshToken, tokenType, expiresInSeconds}
//     en ese orden; tokenType siempre "Bearer"; expiresInSeconds es la vida
//     del ACCESS token (TTL en minutos × 60), no la del refresh.
//
// TODO(tú) 2 · Buscar al usuario: auth necesita users.FindByEmail, pero hoy
//   user y pgUserRepository son NO exportados. Decisión de diseño (explícala
//   en el PR):
//     a) users exporta lo mínimo (un tipo User y un constructor de su
//        repositorio) y auth declara SU interfaz con solo FindByEmail.
//     b) auth lee la tabla users por su cuenta.
//   Pista: la pregunta 1 del cierre de M03 (satisfacción implícita) aplica
//   ENTRE paquetes. ¿Qué paquete importa a cuál? ¿Hay riesgo de ciclo?
//
// TODO(tú) 3 · Login (service.go). Igual que Kotlin:
//   - no existe, status != "ACTIVE" o bcrypt.CompareHashAndPassword falla →
//     apperr.Unauthorized("Email o contraseña inválidos.") — el MISMO mensaje
//     en los tres casos (no revelar qué emails existen).
//   - 📚 Kotlin responde más rápido cuando el email no existe (no corre
//     bcrypt). Eso también filtra información (timing). ¿Lo igualas? Opcional;
//     si lo haces, explícalo.
//
// TODO(tú) 4 · Access token (tokens.go). JWT HS256 con
//   iss="nexora-api", sub=<id del usuario>, iat, exp=iat+TTL, jti=uuid nuevo.
//   - Librería: github.com/golang-jwt/jwt/v5 (`go get` y `go doc
//     github.com/golang-jwt/jwt/v5.NewWithClaims`). RegisteredClaims ya trae
//     esos campos.
//   - La clave: los BYTES de cfg.JWTSecret, igual que Kotlin
//     (SecretKeySpec(secret.toByteArray())). Si no es la misma clave y el
//     mismo algoritmo, Kotlin rechazará tus tokens.
//   - ⚠️ NUNCA imprimas el secreto ni un token completo en logs o errores.
//   - ¿Por qué el jti? Lee el comentario de buildAccessToken en Kotlin.
//
// TODO(tú) 5 · Refresh token (tokens.go + repository.go).
//   - 32 bytes de crypto/rand (NO math/rand), codificados base64url SIN
//     padding (go doc encoding/base64.RawURLEncoding).
//   - En la BD se guarda SOLO el hash: SHA-256 del token y base64 ESTÁNDAR
//     (con padding), igual que Kotlin: Base64.getEncoder() ≠ getUrlEncoder().
//     Si cambias de codificación, el refresh de M04-T04 no encontrará el token
//     cuando Kotlin y Go convivan.
//   - Fila: id uuid nuevo, user_id, token_hash, expires_at = ahora + días de
//     TTL, revoked_at NULL, created_at/updated_at (µs), created_by NULL.
//
// TODO(tú) 6 · Handler y ruta: POST /api/v1/auth/login → 200 TokenResponse.
//   DecodeJSON → Validate → servicio → WriteJSON. Conéctalo en main.go: auth
//   necesita la BD (como users) y la configuración JWT (secreto y TTLs).
//
// 📚 go doc crypto/rand.Read · go doc crypto/sha256.Sum256 ·
//    go doc github.com/golang-jwt/jwt/v5.RegisteredClaims
