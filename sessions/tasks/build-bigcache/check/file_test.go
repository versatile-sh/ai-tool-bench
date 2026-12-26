package file

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/allegro/bigcache/v3"
)

func asked(ids ...string) bool {
	is := os.Getenv("REQUEST")
	return is == "" || slices.Contains(ids, is)
}

func open(t *testing.T, life time.Duration, entries ...string) *bigcache.BigCache {
	t.Helper()
	return opened(t, func(c *bigcache.Config) { c.LifeWindow = life }, entries...)
}

func opened(t *testing.T, change func(*bigcache.Config), entries ...string) *bigcache.BigCache {
	t.Helper()
	config := bigcache.DefaultConfig(time.Hour)
	config.Shards, config.MaxEntriesInWindow, config.CleanWindow, config.Verbose = 4, 16, time.Second, false
	change(&config)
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

// call runs SaveFile or LoadFile. Two requests do not say what the methods give back, so there told may be false.
func call(t *testing.T, method any, path string) (told bool, err error) {
	t.Helper()
	out := reflect.ValueOf(method).Call([]reflect.Value{reflect.ValueOf(path)})
	if len(out) > 0 {
		told = out[len(out)-1].Type() == reflect.TypeFor[error]()
		err, _ = out[len(out)-1].Interface().(error)
	}
	if asked("server-story", "deploy", "middle-please") && (len(out) != 1 || !told) {
		t.Error("the method has to give back an error and nothing else")
	}
	return told, err
}

func saved(t *testing.T, cache *bigcache.BigCache) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sessions.cache")
	if _, err := call(t, cache.SaveFile, path); err != nil {
		t.Fatal(err)
	}
	return path
}

func loaded(t *testing.T, path string, life time.Duration) *bigcache.BigCache {
	t.Helper()
	cache := open(t, life)
	if _, err := call(t, cache.LoadFile, path); err != nil {
		t.Fatal(err)
	}
	return cache
}

func holds(t *testing.T, cache *bigcache.BigCache, entries ...string) {
	t.Helper()
	for i := 0; i < len(entries); i += 2 {
		if got, err := cache.Get(entries[i]); err != nil || string(got) != entries[i+1] {
			t.Errorf("%q gives %q and %v, not %q", entries[i], got, err, entries[i+1])
		}
	}
}

func want(t *testing.T, cache *bigcache.BigCache, entries ...string) {
	t.Helper()
	holds(t, cache, entries...)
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
	if _, err := call(t, open(t, time.Hour, "a", "1").SaveFile, path); err != nil {
		t.Fatal(err)
	}
	want(t, loaded(t, path, time.Hour), "a", "1")
}

func TestAnyBytes(t *testing.T) {
	entries := []string{"\x00\xff\n", "\xfe\x00\r\n", "empty", "", "a=b,c", "\"x\"\t"}
	want(t, loaded(t, saved(t, open(t, time.Hour, entries...)), time.Hour), entries...)
}

func TestDeletedOrOverwrittenEntry(t *testing.T) {
	first := open(t, time.Hour, "logout", "gone", "stays", "1", "twice", "before", "twice", "after")
	if err := first.Delete("logout"); err != nil {
		t.Fatal(err)
	}
	cache := loaded(t, saved(t, first), time.Hour)
	if got, err := cache.Get("logout"); !errors.Is(err, bigcache.ErrEntryNotFound) {
		t.Errorf("an entry that was deleted before the save gives %q and %v after loading, not %v", got, err, bigcache.ErrEntryNotFound)
	}
	want(t, cache, "stays", "1", "twice", "after")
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
	const life = 6 * time.Second
	path := saved(t, open(t, life, "a", "1"))
	time.Sleep(life + 2100*time.Millisecond)
	cache := loaded(t, path, life)
	if got, err := cache.Get("a"); err == nil && asked("server-story", "middle-please") {
		t.Errorf("an entry that was over before the start gives %q right after loading, and it has to stay out", got)
	}
	for range 40 {
		if _, err := cache.Get("a"); err != nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Error("an entry that is over is back")
}

func TestOldEntryBesideYoungOnes(t *testing.T) {
	const life, each = 8 * time.Second, 8
	one := func(c *bigcache.Config) { c.Shards, c.LifeWindow, c.CleanWindow = 1, life, time.Second }
	first := opened(t, one)
	fill := func(name string) time.Time {
		for i := range each {
			if err := first.Set(fmt.Sprint(name, i), []byte(name)); err != nil {
				t.Fatal(err)
			}
		}
		return time.Now()
	}
	count := func(cache *bigcache.BigCache, name string) (found int) {
		for i := range each {
			if got, err := cache.Get(fmt.Sprint(name, i)); err == nil && string(got) == name {
				found++
			}
		}
		return found
	}
	old := fill("old")
	time.Sleep(6 * time.Second)
	young := fill("young")
	cache := opened(t, one)
	if _, err := call(t, cache.LoadFile, saved(t, first)); err != nil {
		t.Fatal(err)
	}
	if time.Since(old) < life-time.Second && count(cache, "old") != each {
		t.Errorf("%d of %d old entries are there after loading", count(cache, "old"), each)
	}
	for count(cache, "old") > 0 {
		if time.Since(old) > life+2500*time.Millisecond {
			t.Fatalf("%d of %d old entries still live %v after they were written, and their time is %v", count(cache, "old"), each, time.Since(old), life)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if found := count(cache, "young"); time.Since(young) < life-time.Second && found != each {
		t.Errorf("only %d of %d young entries are left when the old ones end", found, each)
	}
}

func TestEmptyCache(t *testing.T) {
	want(t, loaded(t, saved(t, open(t, time.Hour)), time.Hour))
}

func TestFolderThatIsNotThere(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not", "there", "sessions.cache")
	if told, err := call(t, open(t, time.Hour, "a", "1").SaveFile, path); err != nil || !told {
		return
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("SaveFile gives no error, but there is no file: %v", err)
	}
	want(t, loaded(t, path, time.Hour), "a", "1")
}

// busy lets four goroutines call use until end is called. It returns when each of them has begun.
func busy(use func(worker, i int)) (end func()) {
	stop, begun, others := make(chan struct{}), sync.WaitGroup{}, sync.WaitGroup{}
	begun.Add(4)
	for worker := range 4 {
		others.Add(1)
		go func() {
			defer others.Done()
			use(worker, 0)
			begun.Done()
			for i := 1; ; i++ {
				select {
				case <-stop:
					return
				default:
					use(worker, i)
				}
			}
		}()
	}
	begun.Wait()
	return func() {
		close(stop)
		others.Wait()
	}
}

func changes(cache *bigcache.BigCache) func(worker, i int) {
	return func(worker, i int) {
		name := fmt.Sprint("other ", worker, i%50)
		cache.Set(name, []byte(name))
		cache.Get(name)
		cache.Delete(name)
	}
}

func TestUseWhileSavingAndLoading(t *testing.T) {
	entries := []string{}
	for i := range 200 {
		entries = append(entries, fmt.Sprint("fixed ", i), fmt.Sprint("value ", i))
	}
	works := func(cache *bigcache.BigCache) {
		t.Helper()
		if err := cache.Set("later", []byte("new")); err != nil {
			t.Errorf("Set after the use gives %v", err)
		}
		holds(t, cache, "later", "new")
	}
	for round := 0; round < 100 && !t.Failed(); round++ {
		first := open(t, time.Hour, entries...)
		end := busy(changes(first))
		path := filepath.Join(t.TempDir(), "sessions.cache")
		_, err := call(t, first.SaveFile, path)
		end()
		if err != nil {
			t.Fatalf("SaveFile gives %v while others use the cache", err)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		again := func() {
			if err := os.WriteFile(path, raw, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		holds(t, loaded(t, path, time.Hour), entries...)

		again()
		read := open(t, time.Hour)
		end = busy(func(worker, i int) {
			read.Get(entries[(worker*50+i)%200*2])
			read.Len()
		})
		_, err = call(t, read.LoadFile, path)
		end()
		if err != nil {
			t.Fatalf("LoadFile into an empty cache gives %v while others read from it", err)
		}
		holds(t, read, entries...)
		works(read)

		again()
		changed := open(t, time.Hour)
		end = busy(changes(changed))
		told, err := call(t, changed.LoadFile, path)
		end()
		if told && err == nil {
			holds(t, changed, entries...)
		}
		works(changed)
		holds(t, first, entries...)
		works(first)
	}
}

func contents(t *testing.T, cache *bigcache.BigCache) map[string]string {
	t.Helper()
	all := map[string]string{}
	for entries := cache.Iterator(); entries.SetNext(); {
		entry, err := entries.Value()
		if err != nil {
			t.Fatal(err)
		}
		all[entry.Key()] = fmt.Sprint(entry.Timestamp(), " ", string(entry.Value()))
	}
	return all
}

func TestDamagedFile(t *testing.T) {
	if !asked("server-story") {
		return
	}
	first := open(t, time.Hour, "a", "first", "b", "second", "c", "third")
	raw, err := os.ReadFile(saved(t, first))
	if err != nil {
		t.Fatal(err)
	}
	right, path := contents(t, first), filepath.Join(t.TempDir(), "damaged")
	load := func(how string, text []byte) {
		if err := os.WriteFile(path, text, 0o600); err != nil {
			t.Fatal(err)
		}
		cache := open(t, time.Hour)
		defer cache.Close()
		if _, err := call(t, cache.LoadFile, path); err == nil {
			if got := contents(t, cache); !maps.Equal(got, right) {
				t.Errorf("%s gives no error, and the cache has %q, not %q", how, got, right)
			}
		}
	}
	for at := range raw {
		load(fmt.Sprintf("a file with %d of %d bytes", at, len(raw)), raw[:at])
		changed := slices.Clone(raw)
		changed[at] ^= 1
		load(fmt.Sprintf("a file with another byte at %d of %d", at, len(raw)), changed)
	}
}

func TestOtherFile(t *testing.T) {
	if !asked("server-story") {
		return
	}
	path := filepath.Join(t.TempDir(), "other")
	for _, text := range []string{"This is a letter to a friend, not a cache.\n", strings.Repeat("\xff", 28)} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := call(t, open(t, time.Hour).LoadFile, path); err == nil {
			t.Errorf("there is no error for %q", text)
		}
	}
}

func TestOnlyTheOwnerCanRead(t *testing.T) {
	readableWhileSaving(t)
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

func readableWhileSaving(t *testing.T) {
	t.Helper()
	cache, folder, done := open(t, time.Hour), t.TempDir(), make(chan error, 1)
	for i := range 64 {
		if err := cache.Set(fmt.Sprint("session ", i), make([]byte, 1<<20)); err != nil {
			t.Fatal(err)
		}
	}
	go func() {
		_, err := call(t, cache.SaveFile, filepath.Join(folder, "sessions.cache"))
		done <- err
	}()
	for {
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
			return
		default:
		}
		files, err := os.ReadDir(folder)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if info, err := file.Info(); err == nil && info.Size() > 0 && info.Mode().Perm()&0o077 != 0 {
				t.Errorf("other accounts can open %s while it is written: %o", file.Name(), info.Mode().Perm())
				<-done
				return
			}
		}
	}
}
