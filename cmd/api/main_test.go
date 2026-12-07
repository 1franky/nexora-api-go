package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/1franky/nexora-api-go/internal/platform/config"
)

func TestNewServer(t *testing.T) {
	cfg := config.Config{
		ServerPort: 4321,
	}

	srv := newServer(cfg)

	if srv.Addr != ":4321" {
		t.Errorf("Addr = %q, want %q", srv.Addr, ":4321")
	}

	if srv.ReadHeaderTimeout <= 0 {
		t.Errorf("ReadHeaderTimeout = %v, want > 0", srv.ReadHeaderTimeout)
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/actuator/health", nil)
	rec := httptest.NewRecorder()

	srv.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET /actuator/health: code = %d, want %d", rec.Code, http.StatusOK)
	}
}

// TODO(tú) [M01-T03] TestRun_ShutdownOnCancel — el apagado limpio, probado.
//
//  1. cfg := config.Config{ServerPort: 0}. Puerto 0 = "el sistema elige uno
//     libre": así la prueba nunca choca con tu `make run` ni con el CI.
//     (config.Load rechaza 0, pero aquí armas el struct a mano.)
//  2. ctx, cancel := context.WithCancel(t.Context())
//  3. Corre run(ctx, cfg) en una goroutine y manda su error a un canal.
//  4. cancel() → simula el Ctrl+C.
//  5. select:
//     - err := <-errCh → debe ser nil (apagado limpio).
//     - <-time.After(2 * time.Second) → t.Fatal("run no terminó"): una
//       prueba que se cuelga es peor que una que falla.
//
// Extra (recomendado): un caso de error de arranque. Ocupa un puerto con
// net.Listen("tcp", "127.0.0.1:0"), pásale ese mismo puerto a run y espera
// que devuelva error SIN cancelar ctx. Pista: l.Addr().(*net.TCPAddr).Port.
//
// Mutaciones que esta prueba debe detectar:
//   - run que ignora ctx (nunca regresa) → timeout.
//   - run que devuelve http.ErrServerClosed como si fuera un error real.

// TODO(tú) [M01-T03] TestNewLogger — tabla {appEnv, ¿JSON?}.
//
//	var buf bytes.Buffer
//	newLogger(tt.appEnv, &buf).Info("hola", "k", "v")
//
// Para "prod" la línea debe ser JSON válido (json.Valid(buf.Bytes())).
// Para "dev" no (o: contiene `msg=hola`). Gracias a que newLogger recibe un
// io.Writer, la prueba no tiene que capturar os.Stdout. Esa es la razón del
// parámetro: "accept interfaces".
