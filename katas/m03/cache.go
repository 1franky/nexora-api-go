// Package m03 es la kata de cierre del módulo M03: interfaces declaradas por
// quien las consume, adaptadores de función (como http.HandlerFunc), valores
// cero (map, func), "comma ok" contra centinelas, reloj inyectable y dobles
// en memoria. Sin base de datos: un caché con expiración delante de un Loader.
//
// Tiempo objetivo: 25–30 min. Sin documentación externa más allá de `go doc`
// (ej. `go doc errors.Is`, `go doc sync.Mutex`, `go doc time.Time.After`).
//
// Correr las pruebas (tienen build tag para no romper `make check` mientras
// la kata está sin resolver):
//
//	go test -tags kata -race -v ./katas/m03
//
// Las pruebas ya están escritas: NO las modifiques. Solo completa este archivo.
package m03

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound lo devuelve un Loader cuando la clave no existe en el origen.
// El Cache lo traduce: "no existe" NO es un error para quien llama a Get.
var ErrNotFound = errors.New("no encontrado")

// Loader es lo ÚNICO que el Cache necesita del origen de datos (una BD, un
// servicio HTTP…). La declara el Cache, que es quien la consume.
type Loader interface {
	Load(ctx context.Context, key string) (string, error)
}

// LoaderFunc adapta una función común a Loader, igual que http.HandlerFunc
// adapta una función a http.Handler.
type LoaderFunc func(ctx context.Context, key string) (string, error)

// TODO(tú) 1 · Haz que LoaderFunc cumpla Loader (un método de una línea).

// Cache guarda en memoria lo que devuelve el Loader durante ttl.
// Es seguro para uso concurrente.
type Cache struct {
	// TODO(tú) 2 · Campos: el loader, el ttl, el reloj (func() time.Time),
	// las entradas (valor + cuándo vence) y lo necesario para que varias
	// goroutines puedan llamar a Get a la vez sin data race.
}

// New arma un Cache. Hace panic si loader o now son nil, o si ttl <= 0:
// son errores de quien arma el programa, no de los datos.
func New(loader Loader, ttl time.Duration, now func() time.Time) *Cache {
	// TODO(tú) 3 · Valida, inicializa TODO lo que lo necesite y devuelve.
	_, _, _ = loader, ttl, now // bórralo al implementar (solo calla al linter)
	panic("TODO")
}

// Get devuelve el valor de key:
//   - si está en caché y no ha vencido → (valor, true, nil) sin llamar al Loader;
//   - si no está o ya venció → llama al Loader:
//   - éxito → lo guarda con vencimiento now()+ttl y devuelve (valor, true, nil);
//   - ErrNotFound (aunque venga envuelto) → ("", false, nil) y NO guarda nada;
//   - otro error → ("", false, err envuelto con la clave, conservando el
//     original para errors.Is) y NO guarda nada.
//
// Una entrada vence cuando now() >= vencimiento (en el instante exacto del
// vencimiento ya NO sirve).
func (c *Cache) Get(ctx context.Context, key string) (string, bool, error) {
	// TODO(tú) 4
	_, _ = ctx, key // bórralo al implementar (solo calla al linter)
	panic("TODO")
}

// Purge borra las entradas vencidas y devuelve cuántas borró.
func (c *Cache) Purge() int {
	// TODO(tú) 5
	panic("TODO")
}
