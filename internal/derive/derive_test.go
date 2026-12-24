package derive

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, name string, content []byte) (folder string) {
	t.Helper()
	folder = t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, name), content, 0o600); err != nil {
		t.Fatal(err)
	}
	return folder
}

func text[T any](t *testing.T, read func(folders) ([]T, error), from folders) string {
	t.Helper()
	rows, err := listed(read)(from)
	if err != nil {
		t.Fatal(err)
	}
	out, err := written(rows)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestARecordThatEndsInTheMiddleOfALineIsRefused(t *testing.T) {
	whole := timed("a/b", "golangci", 1, "l")
	from := linters(t, whole+whole[:len(whole)/2], timed("a/b", "vxc", 1, "l"))
	if _, err := linted(edited)(from); err == nil || !strings.Contains(err.Error(), "golangci: ") {
		t.Errorf("got %v", err)
	}
}
