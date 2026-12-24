package loader

import (
	"bytes"
	"context"
	"sync"
	"testing"
	"time"

	"github.com/allegro/bigcache/v3"
)

func build(t *testing.T, load bigcache.LoadFunc) (*bigcache.Loader, *bigcache.BigCache) {
	t.Helper()
	cache, err := bigcache.New(context.Background(), bigcache.Config{Shards: 1, LifeWindow: time.Minute, MaxEntriesInWindow: 10, MaxEntrySize: 64, HardMaxCacheSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	loader, err := bigcache.NewLoader(cache, 5*time.Second, load)
	if err != nil {
		t.Fatal(err)
	}
	return loader, cache
}

func renewing(t *testing.T, config bigcache.Config, load bigcache.LoadFunc) *bigcache.Loader {
	t.Helper()
	config.Shards, config.MaxEntriesInWindow, config.MaxEntrySize = 1, 10, 64
	loader, err := bigcache.NewRenewingLoader(context.Background(), config, 5*time.Second, load)
	if err != nil {
		t.Fatal(err)
	}
	return loader
}

func ask(t *testing.T, loader *bigcache.Loader, key string, times int) {
	t.Helper()
	for range times {
		if value, err := loader.Get(context.Background(), key); err != nil || string(value) != key {
			t.Fatalf("%s: %q %v", key, value, err)
		}
	}
}

func ends(t *testing.T, what string, do func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		do()
	}()
	select {
	case <-done:
	case <-time.After(time.Minute):
		t.Fatalf("%s never ends", what)
	}
}

func TestValueWhoseLifeIsOver(t *testing.T) {
	asked := 0
	cache, err := bigcache.New(context.Background(), bigcache.Config{Shards: 1, LifeWindow: time.Second, MaxEntriesInWindow: 10, MaxEntrySize: 64})
	if err != nil {
		t.Fatal(err)
	}
	loader, err := bigcache.NewLoader(cache, 5*time.Second, func(_ context.Context, key string) ([]byte, error) {
		asked++
		return []byte(key), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ask(t, loader, "a", 1)
	time.Sleep(2100 * time.Millisecond)
	ask(t, loader, "a", 1)
	if asked != 2 {
		t.Fatalf("the source was asked %d times, and the first value is two seconds old", asked)
	}
}

func TestRenewalUnderTheLock(t *testing.T) {
	loads := make(chan string, 100)
	config := bigcache.Config{LifeWindow: time.Second, CleanWindow: time.Second}
	loader := renewing(t, config, func(_ context.Context, key string) ([]byte, error) {
		loads <- key
		return []byte(key), nil
	})
	ask(t, loader, "a", 5)
	<-loads
	ends(t, "the renewal of a popular key", func() { <-loads })
	ends(t, "reading from the cache", func() { ask(t, loader, "b", 1) })
}

func TestKeyThatWasDeleted(t *testing.T) {
	loads := make(chan string, 100)
	loader := renewing(t, bigcache.Config{LifeWindow: time.Hour}, func(_ context.Context, key string) ([]byte, error) {
		loads <- key
		return []byte(key), nil
	})
	ask(t, loader, "a", 5)
	<-loads
	ends(t, "the removal of a key", func() {
		if err := loader.Delete("a"); err != nil {
			t.Error(err)
		}
	})
	time.Sleep(200 * time.Millisecond)
	if len(loads) != 0 {
		t.Fatal("a deleted key was loaded again")
	}
}

func TestValueLargerThanAShard(t *testing.T) {
	loader, cache := build(t, func(_ context.Context, key string) ([]byte, error) {
		if key == "large" {
			return bytes.Repeat([]byte("x"), 2<<20), nil
		}
		return []byte(key), nil
	})
	ask(t, loader, "a", 1)
	ask(t, loader, "b", 1)
	if value, err := loader.Get(context.Background(), "large"); err != nil || len(value) != 2<<20 {
		t.Fatalf("%d bytes, %v", len(value), err)
	}
	if cache.Len() != 2 {
		t.Fatalf("%d of 2 small values are left after a large one", cache.Len())
	}
}

func TestFirstCallerGivesUp(t *testing.T) {
	began, release := make(chan struct{}), make(chan struct{})
	loader, _ := build(t, func(ctx context.Context, _ string) ([]byte, error) {
		close(began)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-release:
			return []byte("value"), nil
		}
	})
	ctx, leave := context.WithCancel(context.Background())
	go func() { _, _ = loader.Get(ctx, "a") }()
	<-began
	said := make(chan error, 1)
	go func() {
		_, err := loader.Get(context.Background(), "a")
		said <- err
	}()
	time.Sleep(50 * time.Millisecond)
	leave()
	time.Sleep(50 * time.Millisecond)
	close(release)
	if err := <-said; err != nil {
		t.Fatal(err)
	}
}

func TestEmptyValue(t *testing.T) {
	asked := 0
	loader, _ := build(t, func(context.Context, string) ([]byte, error) {
		asked++
		return []byte{}, nil
	})
	for i := 0; i < 3; i++ {
		if _, err := loader.Get(context.Background(), "a"); err != nil {
			t.Fatal(err)
		}
	}
	if asked != 1 {
		t.Fatalf("loaded %d times", asked)
	}
}

func TestValueThatIsTooLarge(t *testing.T) {
	large := bytes.Repeat([]byte("x"), 2<<20)
	loader, _ := build(t, func(context.Context, string) ([]byte, error) { return large, nil })
	value, err := loader.Get(context.Background(), "a")
	if err != nil || len(value) != len(large) {
		t.Fatalf("%d bytes, %v", len(value), err)
	}
}

func TestLoadThatPanics(t *testing.T) {
	loader, _ := build(t, func(context.Context, string) ([]byte, error) { panic("oops") })
	if _, err := loader.Get(context.Background(), "a"); err == nil {
		t.Fatal("no error")
	}
}

func TestWorkersReadTheirOwnKeys(t *testing.T) {
	loader, cache := build(t, func(_ context.Context, key string) ([]byte, error) { return []byte(key), nil })
	keys := []string{"a", "b", "c", "d", "e", "f"}
	if err := loader.Warm(context.Background(), keys, 3); err != nil {
		t.Fatal(err)
	}
	for _, key := range keys {
		if value, err := cache.Get(key); err != nil || string(value) != key {
			t.Fatalf("%s: %q %v", key, value, err)
		}
	}
}

func TestValueWithoutALock(t *testing.T) {
	loader, _ := build(t, func(context.Context, string) ([]byte, error) {
		time.Sleep(20 * time.Millisecond)
		return []byte("value"), nil
	})
	var group sync.WaitGroup
	for range 20 {
		group.Add(1)
		go func() {
			defer group.Done()
			if value, err := loader.Get(context.Background(), "a"); err != nil || string(value) != "value" {
				t.Errorf("%q %v", value, err)
			}
		}()
	}
	group.Wait()
}

func TestNextLoadOfTheKey(t *testing.T) {
	asked := 0
	loader, _ := build(t, func(context.Context, string) ([]byte, error) {
		asked++
		return bytes.Repeat([]byte("x"), 2<<20), nil
	})
	for range 3 {
		if _, err := loader.Get(context.Background(), "a"); err != nil {
			t.Fatal(err)
		}
	}
	if asked != 3 {
		t.Fatalf("a value that does not fit into the cache was loaded %d times", asked)
	}
}

func TestEndOfWarm(t *testing.T) {
	loader, _ := build(t, func(_ context.Context, key string) ([]byte, error) { return []byte(key), nil })
	ctx := context.Background()
	if err := loader.Warm(ctx, []string{"a", "b"}, 2); err != nil {
		t.Fatal(err)
	}
	if value, err := loader.Get(ctx, "c"); err != nil || string(value) != "c" {
		t.Fatalf("%q %v", value, err)
	}
}
