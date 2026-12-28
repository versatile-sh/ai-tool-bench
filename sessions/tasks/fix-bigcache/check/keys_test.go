package keys

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/allegro/bigcache/v3"
)

var long = []int{65_500, 65_517, 65_518, 65_530, 65_534, 65_535, 65_536, 65_537, 65_560, 70_000, 131_071, 131_072, 131_090}

func open(t *testing.T, change func(*bigcache.Config)) *bigcache.BigCache {
	t.Helper()
	config := bigcache.DefaultConfig(time.Hour)
	config.Shards, config.MaxEntriesInWindow, config.Verbose = 4, 16, false
	if change != nil {
		change(&config)
	}
	cache, err := bigcache.New(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cache.Close() })
	return cache
}

func key(length int) string { return strings.Repeat("https://shop.example/?q=", length/24+1)[:length] }

func want(t *testing.T, cache *bigcache.BigCache, name, right string) {
	t.Helper()
	got, err := cache.Get(name)
	info, _, other := cache.GetWithInfo(name)
	if err != nil || other != nil || string(got) != right || string(info) != right {
		t.Errorf("a key of %d bytes gives %.40q and %v, or %.40q and %v, not %q", len(name), got, err, info, other, right)
	}
}

func gone(t *testing.T, cache *bigcache.BigCache, name string) {
	t.Helper()
	if got, err := cache.Get(name); err == nil {
		t.Errorf("a key of %d bytes gives %.40q", len(name), got)
	}
	if got, _, err := cache.GetWithInfo(name); err == nil {
		t.Errorf("a key of %d bytes gives %.40q", len(name), got)
	}
}

func TestLongKeyDoesNotCrash(t *testing.T) {
	cache := open(t, nil)
	for _, length := range long {
		cache.Set(key(length), []byte("value"))
		cache.Get(key(length))
		cache.GetWithInfo(key(length))
	}
}

func TestNoEntryIsLostInSilence(t *testing.T) {
	for _, length := range long {
		cache := open(t, nil)
		if err := cache.Set(key(length), []byte("value")); err != nil {
			gone(t, cache, key(length))
			continue
		}
		want(t, cache, key(length), "value")
	}
}

func TestShorterKeysAsBefore(t *testing.T) {
	for _, length := range []int{0, 1, 24, 255, 256, 1_000, 32_768, 60_000, 65_000, 65_500, 65_517} {
		cache := open(t, nil)
		if err := cache.Set(key(length), []byte("one")); err != nil {
			t.Fatalf("a key of %d bytes gives %v", length, err)
		}
		if err := cache.Append(key(length), []byte(" two")); err != nil {
			t.Fatalf("a key of %d bytes gives %v", length, err)
		}
		want(t, cache, key(length), "one two")
	}
}

func TestAppendWithALongKey(t *testing.T) {
	for _, length := range long {
		cache := open(t, nil)
		if cache.Append(key(length), []byte("one")) != nil {
			gone(t, cache, key(length))
			continue
		}
		if err := cache.Append(key(length), []byte(" two")); err != nil {
			t.Errorf("a key of %d bytes can be added but not extended: %v", length, err)
			continue
		}
		want(t, cache, key(length), "one two")
	}
}

func TestLongKeysWithTheSameBeginning(t *testing.T) {
	cache, right := open(t, nil), map[string]string{}
	for i := range 4 {
		name, value := key(65_600)+fmt.Sprint(i), fmt.Sprint("value ", i)
		if cache.Set(name, []byte(value)) == nil {
			right[name] = value
		} else {
			gone(t, cache, name)
		}
	}
	for name, value := range right {
		want(t, cache, name, value)
	}
}

func TestIteratorWithALongKey(t *testing.T) {
	for _, length := range long {
		cache, right := open(t, nil), map[string]string{"a": "1"}
		cache.Set("a", []byte("1"))
		if cache.Set(key(length), []byte("value")) == nil {
			right[key(length)] = "value"
		}
		for entries := cache.Iterator(); entries.SetNext(); {
			entry, err := entries.Value()
			if err != nil || right[entry.Key()] != string(entry.Value()) {
				t.Errorf("after a key of %d bytes there is one of %d bytes with %.40q: %v", length, len(entry.Key()), entry.Value(), err)
			}
			delete(right, entry.Key())
		}
		if len(right) > 0 {
			t.Errorf("after a key of %d bytes the iterator misses %d entries", length, len(right))
		}
	}
}

func TestDeletingALongKey(t *testing.T) {
	for _, length := range long {
		got := map[string]string{}
		cache := open(t, func(c *bigcache.Config) { c.OnRemove = func(name string, entry []byte) { got[name] = string(entry) } })
		if cache.Set(key(length), []byte("value")) != nil {
			cache.Delete(key(length))
			continue
		}
		if err := cache.Delete(key(length)); err != nil || got[key(length)] != "value" || len(got) != 1 {
			t.Errorf("deleting a key of %d bytes gives %v, and OnRemove got %d entries", length, err, len(got))
		}
		gone(t, cache, key(length))
	}
}

func TestOtherEntriesStay(t *testing.T) {
	cache := open(t, func(c *bigcache.Config) { c.Shards = 1 })
	cache.Set("a", []byte("1"))
	for _, length := range long {
		cache.Set(key(length), []byte("value"))
		cache.Append(key(length), []byte("more"))
		cache.Delete(key(length))
	}
	want(t, cache, "a", "1")
}
