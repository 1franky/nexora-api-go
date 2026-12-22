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
	"fmt"
	"sync"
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

// Load retorna la funcion
func (f LoaderFunc) Load(ctx context.Context, key string) (string, error) {
	return f(ctx, key)
}

// Cache guarda en memoria lo que devuelve el Loader durante ttl.
// Es seguro para uso concurrente.
type Cache struct {
	mu     sync.Mutex
	loader Loader
	ttl    time.Duration
	now    func() time.Time
	items  map[string]entry
}

type entry struct {
	value     string
	expiresAt time.Time
}

// New arma un Cache. Hace panic si loader o now son nil, o si ttl <= 0:
// son errores de quien arma el programa, no de los datos.
func New(loader Loader, ttl time.Duration, now func() time.Time) *Cache {
	if loader == nil {
		panic("loader no puede ser nil")
	}

	if now == nil {
		panic("now no puede ser nil")
	}

	if ttl <= 0 {
		panic("ttl debe ser mayor que cero")
	}

	return &Cache{
		loader: loader,
		ttl:    ttl,
		now:    now,
		items:  make(map[string]entry),
	}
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
	c.mu.Lock()

	// 1. Consultar si existe una entrada válida.
	if item, ok := c.items[key]; ok {
		if c.now().Before(item.expiresAt) {
			c.mu.Unlock()
			return item.value, true, nil
		}
		// 2. Si venció, eliminarla.
		delete(c.items, key)
	}

	c.mu.Unlock()

	// 3. Consultar el origen de datos.
	value, err := c.loader.Load(ctx, key)

	if err != nil {
		// 4. Si no existe, no es un error para quien llama.
		if errors.Is(err, ErrNotFound) {
			return "", false, nil
		}

		// 5. Otros errores se envuelven conservando el original.
		return "", false, fmt.Errorf("cargando clave %q: %w", key, err)
	}

	// 6. Guardar el resultado con su vencimiento.
	c.mu.Lock()
	c.items[key] = entry{
		value:     value,
		expiresAt: c.now().Add(c.ttl),
	}
	c.mu.Unlock()

	return value, true, nil
}

// Purge borra las entradas vencidas y devuelve cuántas borró.
func (c *Cache) Purge() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := c.now()
	deleted := 0

	for key, item := range c.items {
		if !now.Before(item.expiresAt) {
			delete(c.items, key)
			deleted++
		}
	}

	return deleted
}
