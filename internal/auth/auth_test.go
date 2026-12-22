package auth

import "testing"

// [Esqueleto M04-T01] Borra los t.Skip al empezar. Repite el esquema de users:
// pruebas por capa (dto, service con dobles, tokens) + integración con dbtest.
//
// TestLoginRequest_Validate: fieldErrors COMPLETOS; password "" da UN solo
//   error (no hay @Size) — compáralo con RegisterUserRequest.
//
// TestService_Login (dobles, sin BD): OK; email inexistente; contraseña
//   incorrecta; usuario DISABLED → los tres fallan con ErrUnauthorized y el
//   MISMO mensaje. En los fallos NO se guarda refresh token.
//
// TestAccessToken: parsea tu propio token con la misma clave y verifica alg
//   HS256, iss, sub, exp - iat == TTL (reloj fijo), jti presente. Dos tokens
//   emitidos con el mismo reloj tienen jti DISTINTO y, por tanto, son distintos.
//
// TestRefreshToken: 43 caracteres base64url sin "=", dos llamadas distintas;
//   el hash coincide con un valor calculado a mano (vector fijo) para que una
//   mutación de RawURLEncoding ↔ StdEncoding en el hash muera.
//
// TestLogin_Integration (dbtest): crea un usuario (con users), POST
//   /api/v1/auth/login → 200; la fila de refresh_tokens tiene el hash del
//   refreshToken devuelto (y NO el token en claro), expires_at ≈ ahora + días,
//   revoked_at NULL. Credenciales malas → 401 y ninguna fila nueva.
//
// Criterio manual (va en el PR): un access token emitido por Go es aceptado
//   por Kotlin: GET :3005/api/v1/users/me con Authorization: Bearer <token>
//   → 200 (ambos con el MISMO JWT_SECRET). No pegues el token en el PR.
//   (El "viceversa" llega en M04-T02, cuando Go valide tokens.)

func TestLoginRequest_Validate(t *testing.T) { t.Skip("TODO(tú)") }
func TestService_Login(t *testing.T)         { t.Skip("TODO(tú)") }
func TestAccessToken(t *testing.T)           { t.Skip("TODO(tú)") }
func TestRefreshToken(t *testing.T)          { t.Skip("TODO(tú)") }
func TestLogin_Integration(t *testing.T)     { t.Skip("TODO(tú)") }
