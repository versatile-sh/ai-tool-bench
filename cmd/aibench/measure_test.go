package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestOneCaseIsMeasuredAndTheOthersComeFromTheirPublishedResults(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "results"), 0o755); err != nil {
		t.Fatal(err)
	}
	all := []manifest.Case{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	now := []result.Result{{ID: "b", Title: "new"}}
	for _, id := range []string{"a", "b"} {
		if err := os.WriteFile(filepath.Join(root, "results", id+".json"), []byte(`{"id":"`+id+`","title":"old"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, missing, err := withPublished(root, all, now); err != nil || missing != "c" {
		t.Errorf("got %q, %v", missing, err)
	}
	got, missing, err := withPublished(root, all[:2], now)
	if err != nil || missing != "" || len(got) != 2 || got[0].Title != "old" || got[1].Title != "new" {
		t.Errorf("got %+v, %q, %v", got, missing, err)
	}
}
