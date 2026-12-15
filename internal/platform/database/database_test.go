package database

import "testing"

// [Esqueleto M03-T01] Borra los t.Skip al empezar.
//
// TestConnect (integración, criterio de aceptación). Con dbtest.New(t),
//   `SELECT 1` y Scan a un int: debe dar 1. Comprueba también que las
//   migraciones quedaron aplicadas. Por ejemplo, que la tabla users existe
//   (to_regclass('public.users') IS NOT NULL).
//   ⚠️ Ciclo de imports: dbtest importa database. Si esta prueba está en
//   `package database` e importa dbtest, no compila. Usa `package database_test`
//   (prueba de caja negra, desde fuera del paquete).
//
// TestConnect_Unreachable. Tabla sin Docker, dos filas:
//   - "nadie escucha". Puerto cerrado (ej. 127.0.0.1:1): la conexión se
//     rechaza al instante y Connect devuelve error.
//   - "escucha pero no responde". Abre tú un net.Listen("tcp", "127.0.0.1:0")
//     que acepta conexiones y nunca contesta. Sin timeout propio, Connect
//     se queda colgado. Comprueba que falla en un tiempo acotado. Si tu
//     timeout es parámetro, usa uno corto en la prueba.
//   - 🔒 En las dos, la URL lleva una contraseña ("secreto-prueba"), y
//     err.Error() NO debe contenerla.
//
// Mutaciones que deben morir:
//   - Connect sin Ping (devuelve el pool de pgxpool.New directo)
//   - Connect que mete la URL en el error
//   - Connect sin timeout propio (usa el ctx tal cual)
//   - New sin aplicar migraciones

func TestConnect(t *testing.T)             { t.Skip("TODO(tú)") }
func TestConnect_Unreachable(t *testing.T) { t.Skip("TODO(tú)") }
