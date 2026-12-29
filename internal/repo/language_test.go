package repo

import (
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	otherLanguage = regexp.MustCompile("(^|[\\s\"'`;&|(=/])(uvx?|pip3?|python[0-9.]*)[\"'`,]*\\s+[\"'`]?(-|run\\b|install\\b|sync\\b|add\\b|tool\\b|\\S+\\.py\\b)")
	setsUp        = regexp.MustCompile(`setup-(uv|python)|package-ecosystem: "?(uv|pip)\b`)
	aboutPython   = []string{"docs/LIMITS.md", "internal/session/internet_test.go", "sessions/graphify.toml", "sessions/reading/memory.json", "sessions/reading/tasks/docs-uv", "sessions/skills/blast-radius/tasks/flatted-smaller-files", "sessions/graphify-serena/install.sh", "sessions/graphify-setsuzoku/closed/sitecustomize.py", "sessions/overall-side/closed/sitecustomize.py", "sessions/overall-usual-start-side/closed/sitecustomize.py", "sessions/pasted-log.toml", "sessions/pasted-log/make/", "sessions/short-outputs/uv-lists"}
)

func startsPython(line string) bool {
	return otherLanguage.MatchString(line) || setsUp.MatchString(line)
}

func measured(name string) bool {
	return slices.Contains([]string{"case.toml", "readings.json", "recording.json"}, path.Base(name)) || strings.Contains(name, "/testdata/") ||
		slices.ContainsFunc(append([]string{"results/", "sessions/readings/recorded/"}, aboutPython...), func(one string) bool { return strings.HasPrefix(name, one) })
}

func TestTheProjectIsWrittenOnlyInGo(t *testing.T) {
	root, err := Root()
	if err != nil {
		t.Fatal(err)
	}
	list, err := exec.CommandContext(t.Context(), "git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		t.Fatal(err)
	}
	names := strings.Split(strings.TrimRight(string(list), "\x00"), "\x00")
	if !slices.Contains(names, "go.mod") {
		t.Fatalf("git lists %d files and no go.mod", len(names))
	}
	for _, name := range names {
		if measured(name) {
			continue
		}
		if path.Ext(name) == ".py" || slices.Contains([]string{"pyproject.toml", "uv.lock", "requirements.txt"}, path.Base(name)) {
			t.Errorf("%s: this project is written in Go", name)
			continue
		}
		if !slices.Contains([]string{".md", ".yml", ".yaml", ".toml", ".sh", ".go", ".mjs", ".json"}, path.Ext(name)) || path.Base(name) == "language_test.go" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(root, name))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if startsPython(line) {
				t.Errorf("%s:%d starts Python: %.120s", name, i+1, line)
			}
		}
	}
}

func TestStartingPythonIsRecognised(t *testing.T) {
	for line, want := range map[string]bool{
		"Run `uv run aibench verify`.":         true,
		"- uses: astral-sh/setup-uv@abc":       true,
		`package-ecosystem: "uv"`:              true,
		"\tpython3 -c \"print(1)\"":            true,
		`exec.Command("python3", "-c", "1")`:   true,
		"pip install tiktoken":                 true,
		"/usr/bin/python3.12 tool.py":          true,
		"the replies about Python and Java":    false,
		`readData(t, "python.json", &data)`:    false,
		"python, java or go":                   false,
		"grep -n session src/flask/*.py tests": false,
		"id = 'find-python'":                   false,
	} {
		if startsPython(line) != want {
			t.Errorf("%q: got %v", line, !want)
		}
	}
}
