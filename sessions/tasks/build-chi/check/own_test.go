package own

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5/hiddencheck/hidden"
)

func asked(ids ...string) bool {
	is := os.Getenv("REQUEST")
	return is == "" || slices.Contains(ids, is)
}

func TestATestIsAdded(t *testing.T) {
	const repo, source = "/work/repo", "/inputs/source"
	added := false
	err := filepath.WalkDir(repo, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name, err := filepath.Rel(repo, path)
		if err != nil {
			return err
		}
		if name == "hiddencheck" || name == ".git" {
			return filepath.SkipDir
		}
		if entry.Type().IsRegular() && strings.HasSuffix(name, "_test.go") {
			after, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			before, err := os.ReadFile(filepath.Join(source, name))
			added = added || err != nil || !bytes.Equal(before, after)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if asked("story") && !added {
		t.Error("the request asks for a test, but no file with tests is new or changed")
	}
}

func TestOwnTests(t *testing.T) {
	hidden.Suite(t, "^TestThrottle")
}
