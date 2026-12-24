package repo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
)

func TestTheExampleOfTheReadmeIsAValidCase(t *testing.T) {
	raw, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(raw), "```toml\n")
	example, _, found := strings.Cut(rest, "```")
	if !found {
		t.Fatal("the README has no example of a case")
	}
	dir := filepath.Join(t.TempDir(), "my-filter")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "case.toml"), []byte(example), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := manifest.Load(dir); err != nil {
		t.Error(err)
	}
}
