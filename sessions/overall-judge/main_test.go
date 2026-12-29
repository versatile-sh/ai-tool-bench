package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	aStart = "package a\n\n// loadFile reads.\nfunc loadFile() int { return 1 }\n\nvar (\n\tloaded = loadFile()\n\tn      = 2\n)\n"
	aFresh = "package a\n\n// oldLoadFile reads.\nfunc oldLoadFile() int { return 1 }\n\nvar (\n\tloaded  =  oldLoadFile()\n\tn = 2\n)\n"
	bStart = "package a\n\nvar two = loadFile()\n"
	bFresh = "package a\n\nvar two = oldLoadFile()\n"
)

func put(t *testing.T, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir, "-c", "user.name=a", "-c", "user.email=a@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

func judged(t *testing.T, messages []Message, files, replies map[string]string) string {
	t.Helper()
	work := t.TempDir()
	repo := filepath.Join(work, "repo")
	put(t, filepath.Join(repo, "a.go"), aStart)
	put(t, filepath.Join(repo, "b.go"), bStart)
	put(t, filepath.Join(repo, "other.txt"), "x\n")
	run(t, repo, "init", "-q")
	run(t, repo, "add", "-A")
	run(t, repo, "commit", "-q", "-m", "start")
	base := run(t, repo, "rev-parse", "HEAD")
	for name, text := range files {
		put(t, filepath.Join(repo, name), text)
	}
	run(t, repo, "add", "-A")
	for name, text := range replies {
		put(t, filepath.Join(work, name), text)
	}
	raw, err := json.Marshal(messages)
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(work, "facts.json"), string(raw))
	var out bytes.Buffer
	if err := (judge{filepath.Join(work, "facts.json"), work, base, &out}).run(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestANewNameIsRightOnlyInEveryPlaceAndAlone(t *testing.T) {
	rename := []Message{{Name: "new name", From: "loadFile", To: "oldLoadFile"}}
	for name, one := range map[string]struct {
		files map[string]string
		want  []string
	}{
		"every place, one with other spaces": {map[string]string{"a.go": aFresh, "b.go": bFresh}, []string{"PASS new name", "PASS nothing else changed"}},
		"one file forgotten":                 {map[string]string{"a.go": aFresh}, []string{"FAIL new name", "b.go still has loadFile", "PASS nothing else changed"}},
		"a comment forgotten":                {map[string]string{"a.go": strings.Replace(aFresh, "// oldLoadFile", "// loadFile", 1), "b.go": bFresh}, []string{"FAIL new name"}},
		"a file of its own changed too":      {map[string]string{"a.go": aFresh, "b.go": bFresh, "other.txt": "y\n"}, []string{"PASS new name", "changed too: other.txt", "FAIL nothing else changed"}},
		"more changed in a right file":       {map[string]string{"a.go": strings.Replace(aFresh, "return 1", "return 2", 1), "b.go": bFresh}, []string{"FAIL new name", "a.go has other changes"}},
		"nothing done":                       {nil, []string{"FAIL new name", "PASS nothing else changed"}},
	} {
		got := judged(t, rename, one.files, nil)
		for _, words := range one.want {
			if !strings.Contains(got, words) {
				t.Errorf("%s: no %q in %s", name, words, got)
			}
		}
	}
}

func TestAnAnswerIsRightWrongOrForAReader(t *testing.T) {
	number, names, text := Question{Kind: "text", Answer: "1234"}, Question{Kind: "set", Answer: "One, two, a/b.go"}, Question{Kind: "text", Answer: "Fix the door (#12)"}
	for _, one := range []struct {
		q           Question
		given, want string
	}{
		{number, "1234", right},
		{number, "1,234", right},
		{number, "**1235**", wrong},
		{number, "1234 files", unclear},
		{number, "", unclear},
		{names, "`two`, `One`, `./a/b.go`", right},
		{names, "(*T).One, two(), a/b.go", right},
		{names, "T.One, two, a/b.go", right},
		{names, "One, two", wrong},
		{names, "One, two, a/b.go, more", wrong},
		{names, "One and two", unclear},
		{text, "`Fix the door (#12)`", right},
		{text, "fix the door (#12).", right},
		{text, "Fix the door", unclear},
	} {
		if got := one.q.judge(one.given); got != one.want {
			t.Errorf("%q for %q: %s", one.given, one.q.Answer, got)
		}
	}
}

func TestEachMessageHasItsOwnReply(t *testing.T) {
	ask := func(answer string) []Question { return []Question{{Ask: "Which?", Kind: "text", Answer: answer}} }
	got := judged(t, []Message{{Name: "history", Questions: ask("a b")}, {Name: "list", Questions: ask("7")}}, nil,
		map[string]string{"replies/1.txt": "It is this.\n\n**1:** a b\n", "replies/2.txt": "There are seven."})
	for _, words := range []string{"PASS history 1\n", "UNCLEAR list 1\n", "READ list 1: Which? | There are seven.", "PASS nothing else changed"} {
		if !strings.Contains(got, words) {
			t.Errorf("no %q in %s", words, got)
		}
	}
	if got = judged(t, []Message{{Name: "page", Questions: ask("x.html")}}, nil, map[string]string{"reply.txt": "1: x.html"}); !strings.Contains(got, "PASS page 1") {
		t.Error(got)
	}
}
