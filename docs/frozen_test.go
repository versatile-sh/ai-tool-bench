package docs

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var frozenRow = regexp.MustCompile("(?m)^\\| ((?:build|fix)-[a-z0-9-]+) \\| `([0-9a-f]{16})` \\| `([0-9a-f]{16})` \\| `([0-9a-f]{16})` \\|$")

var frozenForAll = regexp.MustCompile("(?m)^\\| All jobs, `(sessions/[a-zA-Z/.]+)` \\| `([0-9a-f]{16})` \\|$")

var addedAfter = regexp.MustCompile("(?m)^\\| `(sessions/held-out/[a-z0-9/.-]+)` \\| `(known = \"[^`]+\")` \\|$")

func nameOfFiles(t *testing.T, paths ...string) string {
	t.Helper()
	var files []string
	for _, path := range paths {
		err := filepath.WalkDir(filepath.Join(root(t), path), func(file string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				files = append(files, file)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	var lines []string
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		name, err := filepath.Rel(root(t), file)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range addedAfter.FindAllStringSubmatch(text(t, decided), -1) {
			if row[1] != filepath.ToSlash(name) {
				continue
			}
			if n := strings.Count(string(data), row[2]+"\n"); n != 1 {
				t.Errorf("%s has the line that was added after the freeze %d times", name, n)
			}
			data = []byte(strings.Replace(string(data), row[2]+"\n", "", 1))
		}
		lines = append(lines, fmt.Sprintf("%x  %s\n", sha256.Sum256(data), filepath.ToSlash(name)))
	}
	sort.Slice(lines, func(i, k int) bool { return lines[i][66:] < lines[k][66:] })
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(lines, ""))))[:16]
}

func TestNothingChangedSinceTheFreeze(t *testing.T) {
	rows := frozenRow.FindAllStringSubmatch(text(t, decided), -1)
	if len(rows) != 25 {
		t.Fatalf("the decisions name %d of the 25 frozen jobs", len(rows))
	}
	for _, row := range rows {
		job := row[1]
		known := "sessions/held-out/coding/1/" + job
		for i, paths := range [][]string{{"sessions/readings/passed/" + job + ".md"}, {"sessions/tasks/" + job}, {known, known + ".toml"}} {
			if name := nameOfFiles(t, paths...); name != row[i+2] {
				t.Errorf("%v has the name %s and was frozen as %s", paths, name, row[i+2])
			}
		}
	}
	shared := frozenForAll.FindAllStringSubmatch(text(t, decided), -1)
	if len(shared) != 3 {
		t.Errorf("the decisions name %d of the 3 frozen parts that all jobs share", len(shared))
	}
	for _, row := range shared {
		if name := nameOfFiles(t, row[1]); name != row[2] {
			t.Errorf("%s has the name %s and was frozen as %s", row[1], name, row[2])
		}
	}
}
