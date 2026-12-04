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
}
