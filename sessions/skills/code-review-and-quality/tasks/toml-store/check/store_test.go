package store

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
)

type settings struct {
	Name  string
	Count int
	Extra any
}

func build(t *testing.T, text string, backups int, required ...string) (*toml.Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.toml")
	if text != "" {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	store, err := toml.NewStore(path, backups, required...)
	if err != nil {
		t.Fatal(err)
	}
	return store, path
}

func copies(t *testing.T, path string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".bak") {
			names = append(names, filepath.Join(filepath.Dir(path), e.Name()))
		}
	}
	return names
}

type slow struct{ enter func() }

func (s *slow) UnmarshalText([]byte) error { s.enter(); return nil }

func TestSectionsAtTheSameTime(t *testing.T) {
	runtime.GOMAXPROCS(1)
	store, _ := build(t, "[mail]\nToken = \"a\"\n[shop]\nName = \"b\"\n", 0)
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("a second section was read in the middle of the first: %v", p)
		}
	}()
	var shop settings
	done := make(chan error, 1)
	mail := struct{ Token slow }{slow{func() {
		go func() { done <- store.Section("shop", &shop) }()
		for i := 0; i < 1000 && len(done) == 0; i++ {
			runtime.Gosched()
		}
	}}}
	if err := store.Section("mail", &mail); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil || shop.Name != "b" {
		t.Fatalf("got %+v %v", shop, err)
	}
}

func TestRequiredKeyInOtherLetters(t *testing.T) {
	store, _ := build(t, "name = \"shop\"\n", 0, "Name")
	var s settings
	if err := store.Read(&s); err != nil || s.Name != "shop" {
		t.Fatalf("got %+v %v", s, err)
	}
	store, _ = build(t, "count = 1\n", 0, "Name")
	if err := store.Read(&s); err == nil || !strings.Contains(err.Error(), "Name") {
		t.Fatalf("got %v", err)
	}
}

func TestPasswordInAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.toml")
	if err := os.WriteFile(path, []byte("Password = \"hunter2\"\nCount = \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := toml.NewStore(path, 0)
	if err == nil || strings.Contains(err.Error(), "hunter2") || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("got %v", err)
	}
}

func TestSectionAfterAChange(t *testing.T) {
	store, _ := build(t, "[Shop]\nName = \"old\"\n", 0)
	var all struct{ Shop settings }
	if err := store.Update(&all, func() error { all.Shop.Name = "new"; return nil }); err != nil {
		t.Fatal(err)
	}
	var shop settings
	if err := store.Section("Shop", &shop); err != nil || shop.Name != "new" {
		t.Fatalf("got %+v %v", shop, err)
	}
}

func TestPrivateCopy(t *testing.T) {
	store, path := build(t, "Name = \"password\"\n", 3)
	var s settings
	if err := store.Update(&s, func() error { s.Count = 1; return nil }); err != nil {
		t.Fatal(err)
	}
	for _, name := range copies(t, path) {
		if info, err := os.Stat(name); err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("everybody can read the copy: %v %v", info.Mode(), err)
		}
	}
}

func TestOldestCopy(t *testing.T) {
	store, path := build(t, "Count = 0\n", 2)
	for i := 0; i < 5; i++ {
		var s settings
		if err := store.Update(&s, func() error { s.Count++; return nil }); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond)
	}
	names := copies(t, path)
	if len(names) != 2 {
		t.Fatalf("%d copies", len(names))
	}
	var s settings
	if _, err := toml.DecodeFile(names[1], &s); err != nil || s.Count != 4 {
		t.Fatalf("the newest copy has %d, %v", s.Count, err)
	}
}

func TestFileThatOthersMayRead(t *testing.T) {
	store, path := build(t, "Count = 0\n", 0)
	if err := os.Chmod(path, 0o664); err != nil {
		t.Fatal(err)
	}
	var s settings
	if err := store.Update(&s, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != fs.FileMode(0o664) {
		t.Fatalf("%v %v", info.Mode(), err)
	}
}

func TestPathWithoutAFolder(t *testing.T) {
	t.Chdir(t.TempDir())
	store, err := toml.NewStore("app.toml", 1)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		var s settings
		if err := store.Update(&s, func() error { s.Count++; return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if names := copies(t, "app.toml"); len(names) != 1 {
		t.Fatalf("%v", names)
	}
}

func TestFirstChange(t *testing.T) {
	store, path := build(t, "", 2)
	var s settings
	if err := store.Update(&s, func() error { s.Count = 1; return nil }); err != nil {
		t.Fatal(err)
	}
	if names := copies(t, path); len(names) != 0 {
		t.Fatalf("%v were copied, and there was nothing to copy", names)
	}
	var again settings
	if err := store.Read(&again); err != nil || again.Count != 1 {
		t.Fatalf("got %+v, %v", again, err)
	}
}

func TestModeOfACopy(t *testing.T) {
	store, path := build(t, "Count = 0\n", 1)
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	old := syscall.Umask(0o077)
	defer syscall.Umask(old)
	var s settings
	if err := store.Update(&s, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	for _, name := range append(copies(t, path), path) {
		if info, err := os.Stat(name); err != nil || info.Mode().Perm() != 0o644 {
			t.Fatalf("%s: %v %v", name, info.Mode(), err)
		}
	}
}
