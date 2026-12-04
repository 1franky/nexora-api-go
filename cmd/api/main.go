// Command api arranca el servidor HTTP de nexora-api-go.
package main

import (
	"fmt"
	"os"

	"github.com/1franky/nexora-api-go/internal/platform/config"
)

func main() {
	cfg, err := config.Load()

	if err != nil {
		fmt.Fprintf(os.Stderr, "configuración inválida:\n%v\n", err)
		os.Exit(1)
	}

	fmt.Printf("nexora-api-go arrancando en el puerto %d (APP_ENV=%s)\n", cfg.ServerPort, cfg.AppEnv)

	// TODO(tú) [M01-T02]: arrancar el servidor HTTP.
	//
	//  1. Crea el router con http.NewServeMux().
	//  2. Cuelga las rutas: health.Register(mux)
	//     (import "github.com/1franky/nexora-api-go/internal/health").
	//  3. NO uses http.ListenAndServe(addr, mux) a secas: no tiene timeouts y
	//     gosec lo marca (G114). Crea un *http.Server con Addr, Handler y al
	//     menos ReadHeaderTimeout, y llama a su método ListenAndServe().
	//  4. ListenAndServe BLOQUEA hasta que el servidor se detiene y SIEMPRE
	//     devuelve un error distinto de nil. ¿Qué haces con él? (Pista para
	//     M01-T03: hay uno, http.ErrServerClosed, que no es un fallo real.)
	//
	// main debe quedar corto: armar piezas y arrancar, nada de lógica.
}
