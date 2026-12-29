package main

import (
	"bytes"
	"encoding/json"
	"go/scanner"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const commentsOfTheJudge = `package main

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
)

func main() {
	names, out := bufio.NewScanner(os.Stdin), json.NewEncoder(os.Stdout)
	for names.Scan() {
		raw, err := os.ReadFile(names.Text())
		if err != nil {
			panic(err)
		}
		_, notes := scan(names.Text(), string(raw))
		var text strings.Builder
		for i, t := range notes {
			if i > 0 && notes[i-1].end() != t.at {
				text.WriteByte(' ')
			}
			text.WriteString(t.text)
		}
		if err := out.Encode(text.String()); err != nil {
			panic(err)
		}
	}
}
`

func TestTheJudgeSeesTheCommentsThatTheParserSees(t *testing.T) {
	root, plan := rewritePlan(t)
	raw, err := os.ReadFile(filepath.Join(root, "sessions", "rewrite", "lib", "judge", "scan.go"))
	if err != nil {
		t.Fatal(err)
	}
	program := t.TempDir()
	for name, text := range map[string][]byte{"scan.go": raw, "main.go": []byte(commentsOfTheJudge)} {
		if err := os.WriteFile(filepath.Join(program, name), text, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	comments := filepath.Join(program, "comments")
	if text, err := exec.CommandContext(t.Context(), "go", "build", "-o", comments, filepath.Join(program, "scan.go"), filepath.Join(program, "main.go")).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, text)
	}
	again := againPlan(t, root)
	for i, task := range slices.Concat(plan.Queue, again.Queue) {
		of := plan
		if i >= len(plan.Queue) {
			of = again
		}
		t.Run(task.ID, func(t *testing.T) {
			in, err := mounts(t.Context(), of, []string{task.Repo, "typescript"})
			if err != nil {
				t.Fatal(err)
			}
			want := commentsOfGo(t, in[task.Repo])
			if !strings.HasPrefix(task.ID, "go-") {
				want = commentsOfScripts(t, root, in, in[task.Repo])
			}
			names := slices.Sorted(maps.Keys(want))
			cmd := exec.CommandContext(t.Context(), comments)
			cmd.Stdin = strings.NewReader(strings.Join(names, "\n"))
			said, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			lines, seen := json.NewDecoder(bytes.NewReader(said)), 0
			for _, name := range names {
				var got string
				if err := lines.Decode(&got); err != nil {
					t.Fatal(err)
				}
				if open := strings.LastIndex(got, "/*"); open >= 0 && !strings.Contains(got[open:], "*/") && !strings.Contains(want[name], got[open:]) {
					got = strings.TrimSpace(got[:open])
				}
				if seen += len(got); got != want[name] {
					t.Errorf("%s: %s", name, firstDifference(got, want[name]))
				}
			}
			if seen == 0 {
				t.Error("no file has a comment")
			}
			t.Logf("%d files, %d characters of comments", len(names), seen)
		})
	}
}

func firstDifference(got, want string) string {
	at := 0
	for at < len(got) && at < len(want) && got[at] == want[at] {
		at++
	}
	part := func(text string) string { return text[max(0, at-30):min(len(text), at+60)] }
	return "the judge sees " + part(got) + "\nand the parser " + part(want)
}

func commentsOfGo(t *testing.T, folder string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(folder, func(path string, _ fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".go" {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files := token.NewFileSet()
		var s scanner.Scanner
		s.Init(files.AddFile(path, -1, len(raw)), raw, nil, scanner.ScanComments)
		found := []string{}
		for {
			_, kind, text := s.Scan()
			if kind == token.EOF {
				break
			}
			if kind == token.COMMENT && !strings.HasPrefix(text, "//go:") {
				found = append(found, strings.Fields(text)...)
			}
		}
		out[path] = strings.Join(found, " ")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func commentsOfScripts(t *testing.T, root string, in map[string]string, source string) map[string]string {
	t.Helper()
	out := map[string]string{}
	box := sandbox.Box{Inputs: map[string]string{"right": filepath.Join(root, "sessions", "rewrite", "right"), "source": source, "typescript": in["typescript"]}}
	_, err := session.Containers(t.Context(), box, "node /inputs/right/right.mjs comments /inputs/source /inputs/typescript/package/lib/typescript.js", func(_ time.Duration, line []byte) {
		var one struct{ File, Old string }
		if err := json.Unmarshal(line, &one); err != nil {
			t.Errorf("%s: %v", line, err)
			return
		}
		out[filepath.Join(source, one.File)] = one.Old
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
