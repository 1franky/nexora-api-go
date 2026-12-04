package config

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

const testSecret = "test-secret-0123456789-0123456789-0123456789"

// setEnv deja el entorno en un estado CONOCIDO para una prueba.
//
// [Ejemplo] Problema: el Makefile carga tu .env, así que al correr `make test`
// variables como SERVER_PORT o APP_ENV ya existen en el proceso. Si una
// prueba quiere "variable ausente" no basta con no definirla: hay que
// vaciarla. Como Load usa os.Getenv (que trata "" igual que "no existe"),
// poner "" equivale a quitarla.
//
// t.Setenv además RESTAURA el valor original al terminar la prueba, así que
// una prueba nunca contamina a la siguiente.
//
// t.Helper() hace que, si algo falla aquí dentro, el error se reporte en la
// línea de la prueba que llamó a setEnv (más útil para depurar).
func setEnv(t *testing.T, vars map[string]string) {
	t.Helper()
	all := []string{
		"SERVER_PORT", "DATABASE_URL", "JWT_SECRET",
		"JWT_ACCESS_TOKEN_TTL_MINUTES", "JWT_REFRESH_TOKEN_TTL_DAYS",
		"CORS_ALLOWED_ORIGINS", "APP_ENV",
	}
	for _, name := range all {
		t.Setenv(name, "")
	}
	for name, value := range vars {
		t.Setenv(name, value)
	}
}

// ---------------------------------------------------------------------------
// Ejemplo 1: prueba "simple" (sin tabla). Útil cuando hay UN solo escenario
// con muchas comprobaciones.
// ---------------------------------------------------------------------------

func TestLoad_Defaults(t *testing.T) {
	// Arrange: solo las obligatorias; todo lo demás debe tomar su default.
	setEnv(t, map[string]string{
		"DATABASE_URL": "postgres://localhost/nexora",
		"JWT_SECRET":   testSecret,
	})

	// Act
	cfg, err := Load()
	// Assert
	// t.Fatalf detiene la prueba: si Load falló, cfg no tiene sentido y
	// revisar sus campos solo generaría errores en cascada.
	if err != nil {
		t.Fatalf("Load() error inesperado: %v", err)
	}

	// t.Errorf reporta y SIGUE: así ves todos los campos mal de una vez.
	// Convención de Go para los mensajes: "got X, want Y".
	if cfg.ServerPort != 3015 {
		t.Errorf("ServerPort = %d, want 3015", cfg.ServerPort)
	}
	if cfg.JWTAccessTokenTTLMinutes != 15 {
		t.Errorf("JWTAccessTokenTTLMinutes = %d, want 15", cfg.JWTAccessTokenTTLMinutes)
	}
	if cfg.JWTRefreshTokenTTLDays != 30 {
		t.Errorf("JWTRefreshTokenTTLDays = %d, want 30", cfg.JWTRefreshTokenTTLDays)
	}
	if cfg.AppEnv != "dev" {
		t.Errorf("AppEnv = %q, want %q", cfg.AppEnv, "dev")
	}
	if want := []string{"http://localhost:3006"}; !slices.Equal(cfg.CORSAllowedOrigins, want) {
		t.Errorf("CORSAllowedOrigins = %q, want %q", cfg.CORSAllowedOrigins, want)
	}
}

// ---------------------------------------------------------------------------
// Ejemplo 2: prueba EN TABLA para errores. Mismo código de prueba, muchos
// datos de entrada. Agregar un caso = agregar una fila.
// ---------------------------------------------------------------------------

func TestLoad_Errors(t *testing.T) {
	// valid devuelve un entorno válido; cada caso le cambia UNA cosa.
	// Así cada fila muestra solo lo que la hace distinta.
	valid := func() map[string]string {
		return map[string]string{
			"DATABASE_URL": "postgres://localhost/nexora",
			"JWT_SECRET":   testSecret,
		}
	}

	tests := []struct {
		name    string
		change  map[string]string // variables que se sobrescriben sobre valid()
		wantErr string            // fragmento que DEBE aparecer en el error
	}{
		{
			name:    "puerto no numérico",
			change:  map[string]string{"SERVER_PORT": "abc"},
			wantErr: `SERVER_PORT "abc" no es un número`,
		},
		{
			name:    "secreto corto",
			change:  map[string]string{"JWT_SECRET": "corto"},
			wantErr: "JWT_SECRET debe tener al menos 32 bytes",
		},
		{
			name:    "falta DATABASE_URL",
			change:  map[string]string{"DATABASE_URL": ""},
			wantErr: "DATABASE_URL es requerida",
		},
		{
			name:    "puerto < 1",
			change:  map[string]string{"SERVER_PORT": "0"},
			wantErr: `SERVER_PORT "0" inválido: debe estar entre 1 y 65535`,
		},
		{
			name:    "puerto > 65536",
			change:  map[string]string{"SERVER_PORT": "65536"},
			wantErr: `SERVER_PORT "65536" inválido: debe estar entre 1 y 65535`,
		},
		{
			name:    "falta twt secret",
			change:  map[string]string{"JWT_SECRET": ""},
			wantErr: "JWT_SECRET es requerido",
		},
		{
			name:    "jwt access minutes no es un numero",
			change:  map[string]string{"JWT_ACCESS_TOKEN_TTL_MINUTES": "a"},
			wantErr: `JWT_ACCESS_TOKEN_TTL_MINUTES "a" no es un número: strconv.Atoi: parsing "a": invalid syntax`,
		},
		{
			name:    "jwt access minutes es negativo",
			change:  map[string]string{"JWT_ACCESS_TOKEN_TTL_MINUTES": "-5"},
			wantErr: "JWT_ACCESS_TOKEN_TTL_MINUTES \"-5\" inválido: debe ser mayor a 0",
		},
		{
			name:    "jwt refresh days no es un numero",
			change:  map[string]string{"JWT_REFRESH_TOKEN_TTL_DAYS": "a"},
			wantErr: `JWT_REFRESH_TOKEN_TTL_DAYS "a" no es un número: strconv.Atoi: parsing "a": invalid syntax`,
		},
		{
			name:    "jwt refresh days es negativo",
			change:  map[string]string{"JWT_REFRESH_TOKEN_TTL_DAYS": "-5"},
			wantErr: "JWT_REFRESH_TOKEN_TTL_DAYS \"-5\" inválido: debe ser mayor a 0",
		},
		{
			name:    "app env no es valido",
			change:  map[string]string{"APP_ENV": "test"},
			wantErr: "APP_ENV \"test\" inválido: solo se permite dev o prod",
		},
	}

	for _, tt := range tests {
		// t.Run crea una SUBPRUEBA con nombre: en la salida verás
		// TestLoad_Errors/puerto_no_numérico, y puedes correr solo una con
		//   go test ./internal/platform/config -run 'TestLoad_Errors/secreto'
		t.Run(tt.name, func(t *testing.T) {
			env := valid()
			for k, v := range tt.change {
				env[k] = v
			}
			setEnv(t, env)

			_, err := Load()

			if err == nil {
				t.Fatalf("Load() no devolvió error; quería uno que contenga %q", tt.wantErr)
			}
			// Comparamos un FRAGMENTO, no el mensaje completo: así la prueba
			// no se rompe si con errors.Join aparecen otros errores juntos.
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %q\nwant que contenga %q", err, tt.wantErr)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Ejemplo 3: prueba en tabla que compara SLICES.
// ---------------------------------------------------------------------------

func TestLoad_CORSOrigins(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []string
	}{
		{name: "uno solo", raw: "http://localhost:3006", want: []string{"http://localhost:3006"}},
		{name: "varios", raw: "https://a.com,https://b.com", want: []string{"https://a.com", "https://b.com"}},
		{name: "espacios y vacíos", raw: " a , ,b ", want: []string{"a", "b"}},
		// TODO(tú): el caso " , ," — depende de lo que decidas (¿error o
		// default?). Si decides "error", va en TestLoad_Errors, no aquí.
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, map[string]string{
				"DATABASE_URL":         "postgres://localhost/nexora",
				"JWT_SECRET":           testSecret,
				"CORS_ALLOWED_ORIGINS": tt.raw,
			})

			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load() error inesperado: %v", err)
			}
			// Los slices NO se pueden comparar con == en Go (no compila).
			// slices.Equal compara longitud y elemento por elemento.
			// %q muestra cada elemento entre comillas: se notan los espacios.
			if !slices.Equal(cfg.CORSAllowedOrigins, tt.want) {
				t.Errorf("CORSAllowedOrigins = %q, want %q", cfg.CORSAllowedOrigins, tt.want)
			}
		})
	}
}

func TestLoad_CustomValues(t *testing.T) {
	valid := func() map[string]string {
		return map[string]string{
			"SERVER_PORT":                  "1",
			"DATABASE_URL":                 "postgres://localhost/nexora",
			"JWT_SECRET":                   testSecret,
			"JWT_ACCESS_TOKEN_TTL_MINUTES": "5",
			"JWT_REFRESH_TOKEN_TTL_DAYS":   "30",
			"CORS_ALLOWED_ORIGINS":         "localhost, http://nexora.test.com,,",
			"APP_ENV":                      "dev",
		}
	}

	tests := []struct {
		name string
		key  string
		want any
	}{
		{name: "server port", key: "SERVER_PORT", want: 1},
		{name: "database url", key: "DATABASE_URL", want: "postgres://localhost/nexora"},
		{name: "jwt secret", key: "JWT_SECRET", want: testSecret},
		{name: "jwt access minutes", key: "JWT_ACCESS_TOKEN_TTL_MINUTES", want: 5},
		{name: "jwt refresh days", key: "JWT_REFRESH_TOKEN_TTL_DAYS", want: 30},
		{
			name: "cors",
			key:  "CORS_ALLOWED_ORIGINS",
			want: []string{"localhost", "http://nexora.test.com"},
		},
		{name: "app env", key: "APP_ENV", want: "dev"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := valid()
			setEnv(t, env)

			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load() devolvió un error inesperado: %v", err)
			}

			// Sustituye estos campos por los nombres reales de tu estructura Config.
			switch tt.key {
			case "SERVER_PORT":
				if cfg.ServerPort != tt.want {
					t.Errorf("ServerPort = %v, want %v", cfg.ServerPort, tt.want)
				}
			case "DATABASE_URL":
				if cfg.DatabaseURL != tt.want {
					t.Errorf("DatabaseURL = %v, want %v", cfg.DatabaseURL, tt.want)
				}
			case "JWT_SECRET":
				if cfg.JWTSecret != tt.want {
					t.Errorf("JWTSecret no coincide")
				}
			case "JWT_ACCESS_TOKEN_TTL_MINUTES":
				if cfg.JWTAccessTokenTTLMinutes != tt.want {
					t.Errorf("JWTAccessTokenTTLMinutes = %v, want %v", cfg.JWTAccessTokenTTLMinutes, tt.want)
				}
			case "JWT_REFRESH_TOKEN_TTL_DAYS":
				if cfg.JWTRefreshTokenTTLDays != tt.want {
					t.Errorf("JWTRefreshTokenTTLDays = %v, want %v", cfg.JWTRefreshTokenTTLDays, tt.want)
				}
			case "CORS_ALLOWED_ORIGINS":
				if !reflect.DeepEqual(cfg.CORSAllowedOrigins, tt.want) {
					t.Errorf("CORSAllowedOrigins = %v, want %v", cfg.CORSAllowedOrigins, tt.want)
				}
			case "APP_ENV":
				if cfg.AppEnv != tt.want {
					t.Errorf("AppEnv = %v, want %v", cfg.AppEnv, tt.want)
				}
			}
		})
	}
}
