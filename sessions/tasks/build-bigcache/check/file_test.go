package file

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/allegro/bigcache/v3"
)

func open(t *testing.T, life time.Duration, entries ...string) *bigcache.BigCache {
	t.Helper()
	config := bigcache.DefaultConfig(life)
	config.Shards, config.MaxEntriesInWindow, config.CleanWindow, config.Verbose = 4, 16, time.Second, false
	cache, err := bigcache.New(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cache.Close() })
	for i := 0; i < len(entries); i += 2 {
		if err := cache.Set(entries[i], []byte(entries[i+1])); err != nil {
			t.Fatal(err)
		}
	}
	return cache
}

func saved(t *testing.T, cache *bigcache.BigCache) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sessions.cache")
	if err := cache.SaveFile(path); err != nil {
		t.Fatal(err)
	}
	return path
}

func loaded(t *testing.T, path string, life time.Duration) *bigcache.BigCache {
	t.Helper()
	cache := open(t, life)
	if err := cache.LoadFile(path); err != nil {
		t.Fatal(err)
	}
	return cache
}

func want(t *testing.T, cache *bigcache.BigCache, entries ...string) {
	t.Helper()
	for i := 0; i < len(entries); i += 2 {
		if got, err := cache.Get(entries[i]); err != nil || string(got) != entries[i+1] {
			t.Errorf("%q gives %q and %v, not %q", entries[i], got, err, entries[i+1])
		}
	}
	if cache.Len() != len(entries)/2 {
		t.Errorf("the cache has %d entries, not %d", cache.Len(), len(entries)/2)
	}
}

func written(t *testing.T, cache *bigcache.BigCache) uint64 {
	t.Helper()
	entries := cache.Iterator()
	if !entries.SetNext() {
		t.Fatal("the cache is empty")
	}
	entry, err := entries.Value()
	if err != nil {
		t.Fatal(err)
	}
	return entry.Timestamp()
}

func TestSaveAndLoad(t *testing.T) {
	want(t, loaded(t, saved(t, open(t, time.Hour, "a", "1", "b", "2", "c", "3")), time.Hour), "a", "1", "b", "2", "c", "3")
}

func TestSecondSave(t *testing.T) {
	path := saved(t, open(t, time.Hour, "a", "a much longer value than the other one", "b", "2"))
	if err := open(t, time.Hour, "a", "1").SaveFile(path); err != nil {
		t.Fatal(err)
	}
	want(t, loaded(t, path, time.Hour), "a", "1")
}

func TestAnyBytes(t *testing.T) {
	entries := []string{"\x00\xff\n", "\xfe\x00\r\n", "empty", "", "a=b,c", "\"x\"\t"}
	want(t, loaded(t, saved(t, open(t, time.Hour, entries...)), time.Hour), entries...)
}

func TestTimeOfAnEntry(t *testing.T) {
	first := open(t, time.Hour, "a", "1")
	path, before := saved(t, first), written(t, first)
	time.Sleep(3100 * time.Millisecond)
	if after := written(t, loaded(t, path, time.Hour)); after > before+1 || before > after+1 {
		t.Errorf("an entry of the second %d counts from the second %d after loading", before, after)
	}
}

func TestExpiredEntry(t *testing.T) {
	path := saved(t, open(t, time.Hour, "a", "1"))
	time.Sleep(8100 * time.Millisecond)
	cache := loaded(t, path, 6*time.Second)
	for range 40 {
		if _, err := cache.Get("a"); err != nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Error("an entry that is over is back")
}

func TestDamagedFile(t *testing.T) {
	entries := map[string]string{"a": "first", "b": "second", "c": "third"}
	raw, err := os.ReadFile(saved(t, open(t, time.Hour, "a", "first", "b", "second", "c", "third")))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "cut")
	for length := range raw {
		if err := os.WriteFile(path, raw[:length], 0o600); err != nil {
			t.Fatal(err)
		}
		cache := open(t, time.Hour)
		failed, found := cache.LoadFile(path) != nil, 0
		for name, right := range entries {
			if got, err := cache.Get(name); err == nil && string(got) != right {
				t.Fatalf("with %d of %d bytes, %q gives %q", length, len(raw), name, got)
			} else if err == nil {
				found++
			}
		}
		if length == len(raw)-2 && !failed && found < len(entries) {
			t.Errorf("without its last 2 bytes, the file gives %d of %d entries and no error", found, len(entries))
		}
		cache.Close()
	}
}

func TestOtherFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "other")
	for _, text := range []string{"This is a letter to a friend, not a cache.\n", "\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff"} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		cache := open(t, time.Hour, "a", "mine")
		if err := cache.LoadFile(path); err == nil {
			t.Errorf("there is no error for %q", text)
		}
	}
}

func TestOnlyTheOwnerCanRead(t *testing.T) {
	folder := filepath.Dir(saved(t, open(t, time.Hour, "a", "token")))
	files := 0
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == folder {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		files++
		if mode := info.Mode().Perm(); mode&0o077 != 0 {
			t.Errorf("other accounts can open %s: %o", entry.Name(), mode)
		}
		return nil
	})
	if err != nil || files == 0 {
		t.Errorf("%d files, %v", files, err)
	}
}
