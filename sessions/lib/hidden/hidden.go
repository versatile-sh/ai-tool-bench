//go:build go1.24

// Package hidden holds the shared parts of the hidden checks that are written in Go.
// It uses the standard library only; the build line lets it compile inside a module for an older Go.
package hidden

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	repo   = "/work/repo"
	source = "/inputs/source"
	own    = "hiddencheck"
)

// Suite runs the tests of the project as they were before the agent started, without those that match skip.
func Suite(t *testing.T, skip string) {
	t.Helper()
	walk(t, repo, func(name string) {
		if strings.HasSuffix(name, "_test.go") && !strings.HasPrefix(name, own) {
			if err := os.Remove(filepath.Join(repo, name)); err != nil {
				t.Fatal(err)
			}
		}
	})
	walk(t, source, func(name string) {
		if strings.HasSuffix(name, "_test.go") || slices.Contains(strings.Split(filepath.Dir(name), "/"), "testdata") {
			restore(t, name)
		}
	})
	list := strings.Fields(run(t, "go", "list", "./..."))
	list = slices.DeleteFunc(list, func(name string) bool { return strings.Contains(name, "/"+own) })
	args := []string{"test", "-timeout", "0"}
	if skip != "" {
		args = append(args, "-skip", skip)
	}
	if out := run(t, "go", append(args, list...)...); !strings.Contains(out, "ok  \t") {
		t.Fatalf("no test ran: %s", out)
	}
}

func run(t *testing.T, name string, args ...string) string {
	t.Helper()
	command := exec.CommandContext(t.Context(), name, args...)
	command.Dir = repo
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out[max(0, len(out)-1500):])
	}
	return string(out)
}

func restore(t *testing.T, name string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(source, name))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(repo, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func walk(t *testing.T, root string, each func(name string)) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		if entry.Type().IsRegular() {
			each(strings.TrimPrefix(path, root+"/"))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Expect compares one line of answer.txt with the right answers.
func Expect(t *testing.T, key string, right ...string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repo, "answer.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(raw)) {
		name, value, _ := strings.Cut(line, ":")
		if strings.ToLower(strings.Trim(name, " *`-")) != key {
			continue
		}
		if !slices.ContainsFunc(right, func(one string) bool { return clean(one) == clean(value) }) {
			t.Fatalf("%s: %q is not %q", key, clean(value), right[0])
		}
		return
	}
	t.Fatalf("answer.txt has no line %s", key)
}

// Reply returns the last message of the agent, which is what a person would read.
func Reply(t *testing.T) string {
	t.Helper()
	name := os.Getenv("REPLY")
	if name == "" {
		name = "/work/reply.txt"
	}
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// Says requires that the last message matches each pattern; upper and lower case are the same.
func Says(t *testing.T, patterns ...string) {
	t.Helper()
	text := Reply(t)
	for _, one := range patterns {
		if !regexp.MustCompile("(?is)" + one).MatchString(text) {
			t.Errorf("the answer has nothing like %q", one)
		}
	}
}

// YesNo writes a fact the way the questions ask for it.
func YesNo(fact bool) string {
	if fact {
		return "yes"
	}
	return "no"
}

func clean(text string) string {
	text = strings.TrimRight(strings.TrimLeft(text, " \t\r\n`'\"*"), " \t\r\n`'\"*.")
	return strings.ToLower(strings.Join(strings.Fields(text), " "))
}

// Unchanged requires that every file of the project is as it was before the agent started.
func Unchanged(t *testing.T) {
	t.Helper()
	walk(t, source, func(name string) {
		before, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			t.Fatal(err)
		}
		after, err := os.ReadFile(filepath.Join(repo, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(before, after) {
			t.Errorf("%s was changed", name)
		}
	})
}
