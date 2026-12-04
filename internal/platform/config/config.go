// Package config lee la configuración del API desde variables de entorno.
// paquete de configuracion, lee las variables de entorno.
//
// [Revisión] La primera línea del comentario de paquete debe empezar con
// "Package config ..." (convención de go doc; revive lo exige). Tu línea
// original quedó debajo.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config es la configuración del API, ya validada.
//
// [Revisión] Renombré los campos: en Go se usa MixedCaps, no SNAKE_CASE
// (eso es solo para los NOMBRES de las variables de entorno). Las siglas
// van completas en mayúsculas: URL, JWT, CORS. Empiezan con mayúscula para
// que sean exportados (visibles desde main y otros paquetes).
// Antes: SERVER_PORT, DATABASE_URL, JWT_SECRET, JWT_ACCESS_TOKEN_TTL_MINUTES,
// JWT_REFRESH_TOKEN_TTL_DAYS, CORS_ALLOWED_ORIGINS, APP_ENV.
type Config struct {
	ServerPort               int
	DatabaseURL              string
	JWTSecret                string
	JWTAccessTokenTTLMinutes int
	JWTRefreshTokenTTLDays   int
	CORSAllowedOrigins       []string
	AppEnv                   string
}

// Load lee y valida las variables de entorno. Si hay problemas, los
// devuelve TODOS juntos en un solo error.
//
// [Revisión] La firma pasa de ([]error) a (error), como pide la tarea:
// así quien llama escribe el idiomático `if err != nil`. Por dentro sigues
// acumulando en errs exactamente igual; solo cambia el return (errors.Join).
func Load() (Config, error) {
	// [Revisión] Variables locales en camelCase (no snake_case). Corregí
	// también el typo "accest" → "access".
	serverPort := os.Getenv("SERVER_PORT")
	databaseURL := os.Getenv("DATABASE_URL")
	jwtSecret := os.Getenv("JWT_SECRET")
	jwtAccessMinutes := os.Getenv("JWT_ACCESS_TOKEN_TTL_MINUTES")
	jwtRefreshDays := os.Getenv("JWT_REFRESH_TOKEN_TTL_DAYS")
	cors := os.Getenv("CORS_ALLOWED_ORIGINS")
	appEnv := os.Getenv("APP_ENV")

	var errs []error
	var cfg Config

	if serverPort == "" {
		serverPort = "3015"
	}

	n, err := strconv.Atoi(serverPort)

	// [Revisión] 🟡 gocritic (ifElseChain): con 3 o más ramas, Go prefiere un
	// `switch` sin expresión en lugar de if / else if / else. Cada `case` es
	// una condición; se evalúan en orden y solo entra al primero que sea
	// true (no hace falta `break`: en Go los case NO "caen" al siguiente).
	switch {
	case err != nil:
		errs = append(errs, fmt.Errorf("SERVER_PORT %q no es un número: %w", serverPort, err))
	case n < 1 || n > 65535:
		errs = append(errs, fmt.Errorf("SERVER_PORT %q inválido: debe estar entre 1 y 65535", serverPort))
	default:
		cfg.ServerPort = n
	}

	if databaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL es requerida"))
	} else {
		cfg.DatabaseURL = databaseURL
	}

	switch {
	case jwtSecret == "":
		errs = append(errs, errors.New("JWT_SECRET es requerido"))
	case len(jwtSecret) < 32:
		// [Revisión] 🟢 Bien: el mensaje NO incluye el valor del secreto.
		errs = append(errs, errors.New("JWT_SECRET debe tener al menos 32 bytes"))
	default:
		cfg.JWTSecret = jwtSecret
	}

	if jwtAccessMinutes == "" {
		jwtAccessMinutes = "15"
	}

	n, err = strconv.Atoi(jwtAccessMinutes)

	switch {
	case err != nil:
		errs = append(errs, fmt.Errorf("JWT_ACCESS_TOKEN_TTL_MINUTES %q no es un número: %w", jwtAccessMinutes, err))
	case n < 1:
		errs = append(errs, fmt.Errorf("JWT_ACCESS_TOKEN_TTL_MINUTES %q inválido: debe ser mayor a 0", jwtAccessMinutes))
	default:
		cfg.JWTAccessTokenTTLMinutes = n
	}

	if jwtRefreshDays == "" {
		jwtRefreshDays = "30"
	}

	n, err = strconv.Atoi(jwtRefreshDays)

	switch {
	case err != nil:
		errs = append(errs, fmt.Errorf("JWT_REFRESH_TOKEN_TTL_DAYS %q no es un número: %w", jwtRefreshDays, err))
	case n < 1:
		errs = append(errs, fmt.Errorf("JWT_REFRESH_TOKEN_TTL_DAYS %q inválido: debe ser mayor a 0", jwtRefreshDays))
	default:
		cfg.JWTRefreshTokenTTLDays = n
	}

	if cors == "" {
		cfg.CORSAllowedOrigins = []string{"http://localhost:3006"}
	} else {
		var origins []string
		for parte := range strings.SplitSeq(cors, ",") {
			parte = strings.TrimSpace(parte)
			if parte == "" {
				continue
			}
			origins = append(origins, parte)
		}
		cfg.CORSAllowedOrigins = origins
	}

	switch appEnv {
	case "":
		cfg.AppEnv = "dev"
	case "dev", "prod":
		cfg.AppEnv = appEnv
	default:
		errs = append(errs, fmt.Errorf("APP_ENV %q inválido: solo se permite dev o prod", appEnv))
	}

	return cfg, errors.Join(errs...)

}
