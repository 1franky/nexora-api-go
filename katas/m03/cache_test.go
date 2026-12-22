//go:build kata

package m03

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeClock es un reloj que solo avanza cuando la prueba lo pide.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// memLoader es un doble en memoria del origen: un map y un contador de llamadas.
type memLoader struct {
	mu    sync.Mutex
	data  map[string]string
	calls map[string]int
	err   error // si no es nil, Load lo devuelve siempre
}

func newMemLoader(data map[string]string) *memLoader {
	return &memLoader{data: data, calls: map[string]int{}}
}

func (l *memLoader) Load(_ context.Context, key string) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls[key]++
	if l.err != nil {
		return "", l.err
	}
	v, ok := l.data[key]
	if !ok {
		return "", fmt.Errorf("clave %q: %w", key, ErrNotFound)
	}
	return v, nil
}

func (l *memLoader) Calls(key string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.calls[key]
}

func (l *memLoader) Set(key, v string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.data[key] = v
}

// Verificación en compilación: el doble y el adaptador cumplen Loader.
var (
	_ Loader = (*memLoader)(nil)
	_ Loader = LoaderFunc(nil)
)

func mustGet(t *testing.T, c *Cache, key string) string {
	t.Helper()
	v, ok, err := c.Get(t.Context(), key)
	if err != nil || !ok {
		t.Fatalf("Get(%q) = (%q, %v, %v), want (_, true, nil)", key, v, ok, err)
	}
	return v
}

func TestLoaderFunc(t *testing.T) {
	var got string
	var l Loader = LoaderFunc(func(_ context.Context, key string) (string, error) {
		got = key
		return "v-" + key, nil
	})

	v, err := l.Load(t.Context(), "a")
	if err != nil || v != "v-a" || got != "a" {
		t.Fatalf("Load = (%q, %v), clave vista %q; want (\"v-a\", nil), \"a\"", v, err, got)
	}
}

func TestNew_Panics(t *testing.T) {
	loader := newMemLoader(map[string]string{})
	clock := newFakeClock()

	tests := []struct {
		name   string
		loader Loader
		ttl    time.Duration
		now    func() time.Time
	}{
		{"loader nil", nil, time.Minute, clock.Now},
		{"now nil", loader, time.Minute, nil},
		{"ttl cero", loader, 0, clock.Now},
		{"ttl negativo", loader, -time.Second, clock.Now},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("New no hizo panic")
				}
			}()
			New(tt.loader, tt.ttl, tt.now)
		})
	}
}

func TestGet_HitAndMiss(t *testing.T) {
	loader := newMemLoader(map[string]string{"a": "uno"})
	clock := newFakeClock()
	c := New(loader, time.Minute, clock.Now)

	if v := mustGet(t, c, "a"); v != "uno" {
		t.Fatalf("Get(a) = %q, want uno", v)
	}
	loader.Set("a", "cambiado") // el origen cambia; el caché aún no vence
	if v := mustGet(t, c, "a"); v != "uno" {
		t.Errorf("Get(a) en caché = %q, want uno (no debía ir al Loader)", v)
	}
	if n := loader.Calls("a"); n != 1 {
		t.Errorf("Load(a) llamado %d veces, want 1", n)
	}
}

func TestGet_Expiration(t *testing.T) {
	loader := newMemLoader(map[string]string{"a": "uno"})
	clock := newFakeClock()
	c := New(loader, time.Minute, clock.Now)

	mustGet(t, c, "a")
	loader.Set("a", "dos")

	clock.Advance(time.Minute - time.Nanosecond) // 1 ns antes de vencer
	if v := mustGet(t, c, "a"); v != "uno" {
		t.Errorf("antes de vencer: Get(a) = %q, want uno", v)
	}

	clock.Advance(time.Nanosecond) // justo en el vencimiento: ya no sirve
	if v := mustGet(t, c, "a"); v != "dos" {
		t.Errorf("en el vencimiento: Get(a) = %q, want dos (debía recargar)", v)
	}
	if n := loader.Calls("a"); n != 2 {
		t.Errorf("Load(a) llamado %d veces, want 2", n)
	}

	clock.Advance(30 * time.Second) // el vencimiento nuevo cuenta desde la recarga
	if v := mustGet(t, c, "a"); v != "dos" || loader.Calls("a") != 2 {
		t.Errorf("tras recargar: Get(a) = %q, cargas = %d; want dos, 2", v, loader.Calls("a"))
	}
}

func TestGet_NotFound(t *testing.T) {
	loader := newMemLoader(map[string]string{})
	c := New(loader, time.Minute, newFakeClock().Now)

	for range 2 {
		v, ok, err := c.Get(t.Context(), "x")
		if err != nil {
			t.Fatalf("err = %v, want nil (no existe NO es error)", err)
		}
		if ok || v != "" {
			t.Fatalf("Get(x) = (%q, %v), want (\"\", false)", v, ok)
		}
	}
	if n := loader.Calls("x"); n != 2 {
		t.Errorf("Load(x) llamado %d veces, want 2 (lo no encontrado no se guarda)", n)
	}
}

func TestGet_LoaderError(t *testing.T) {
	errDown := errors.New("origen caído")
	loader := newMemLoader(map[string]string{"a": "uno"})
	loader.err = errDown
	c := New(loader, time.Minute, newFakeClock().Now)

	v, ok, err := c.Get(t.Context(), "a")
	if !errors.Is(err, errDown) {
		t.Fatalf("err = %v, want que envuelva errDown", err)
	}
	if errors.Is(err, ErrNotFound) {
		t.Error("un error del origen no debe parecer ErrNotFound")
	}
	if !strings.Contains(err.Error(), `"a"`) && !strings.Contains(err.Error(), " a") {
		t.Errorf("err = %q, debe mencionar la clave", err)
	}
	if ok || v != "" {
		t.Errorf("Get(a) = (%q, %v), want (\"\", false)", v, ok)
	}

	loader.err = nil // el origen se recupera: no quedó nada guardado del fallo
	if v := mustGet(t, c, "a"); v != "uno" {
		t.Errorf("tras recuperarse: Get(a) = %q, want uno", v)
	}
}

func TestPurge(t *testing.T) {
	loader := newMemLoader(map[string]string{"a": "1", "b": "2", "c": "3"})
	clock := newFakeClock()
	c := New(loader, time.Minute, clock.Now)

	if n := c.Purge(); n != 0 {
		t.Fatalf("Purge() en caché vacío = %d, want 0", n)
	}
	mustGet(t, c, "a")
	mustGet(t, c, "b")
	clock.Advance(40 * time.Second)
	mustGet(t, c, "c") // vence 40 s después que las otras

	clock.Advance(20 * time.Second) // a y b vencen justo ahora; c no
	if n := c.Purge(); n != 2 {
		t.Errorf("Purge() = %d, want 2", n)
	}
	if n := c.Purge(); n != 0 {
		t.Errorf("segundo Purge() = %d, want 0", n)
	}
	mustGet(t, c, "c")
	if n := loader.Calls("c"); n != 1 {
		t.Errorf("Purge borró c: Load(c) = %d, want 1", n)
	}
}

func TestGet_Concurrent(t *testing.T) {
	loader := newMemLoader(map[string]string{"a": "1", "b": "2"})
	clock := newFakeClock()
	c := New(loader, time.Minute, clock.Now)

	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			key := "a"
			if i%2 == 0 {
				key = "b"
			}
			if _, _, err := c.Get(t.Context(), key); err != nil {
				t.Errorf("Get(%q) = %v", key, err)
			}
			if i%10 == 0 {
				c.Purge()
			}
		})
	}
	wg.Wait()
}
