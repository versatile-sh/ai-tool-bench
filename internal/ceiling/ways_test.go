package ceiling

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func bash(id, command string) map[string]any {
	return map[string]any{"type": "tool_use", "id": id, "name": "Bash", "input": map[string]any{"command": command}}
}

func countOf(t *testing.T, command, output string) Acting {
	t.Helper()
	path, sum := saved(t,
		map[string]any{"type": "stream_event", "event": map[string]any{"type": "message_start"}},
		map[string]any{"type": "assistant", "message": map[string]any{"content": []any{bash("a", command)}}},
		map[string]any{"type": "user", "message": map[string]any{"content": []any{map[string]any{"type": "tool_result", "tool_use_id": "a", "content": output}}}},
	)
	got := NewActing("a case", "a side")
	if err := got.Add(filepath.Dir(path), filepath.Base(path), sum); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestTheWrapperActsOnlyOnACommandThatStandsAlone(t *testing.T) {
	entries := strings.Repeat("{\"a\": [1, 2, 3]},\n", 100)
	list := "[" + entries + "{}]"
	for _, c := range []struct{ command, output, want string }{
		{"wc -l a.go", "12 a.go", "wc alone"},
		{"wc -l a.go b.go", "12 a.go", "wc alone"},
		{"wc -l < a.go", "12", "wc short"},
		{"wc -l a.go | head -1", "12 a.go", "wc joined"},
		{"wc -c a.go", "12 a.go", "wc other"},
		{"git status", "On branch main", "git status alone"},
		{"cd /work && git status", "On branch main", "git status joined"},
		{"git status --short", "", "git status short"},
		{"git status -uno", "On branch main", "git status other"},
		{"git show HEAD:a.go", "package a", "git show other"},
		{"git log --oneline -5", "abc one", "git log short"},
		{"git log -n 5", "commit 0123456789", "git log alone"},
		{"git log -p", "commit 0123456789", "git log other"},
		{"grep -rn 'two words' src", "src/a.go:1:two words", "grep alone"},
		{"grep -rn a b c", "b/a.go:1:a", "grep other"},
		{"grep -rn a $HOME", "b/a.go:1:a", "grep joined"},
		{"find . -name '*.go' -type f", "./a.go", "find alone"},
		{"find . -name '*.go' -exec cat {} +", "x", "find other"},
		{"ls -R src", "src:\na.go", "ls alone"},
		{"ls src", "a.go", "ls other"},
		{"cat a.json", list, "json alone"},
		{"cat a.json", "{\"a\": 1}", "json other"},
		{"cat a.json", entries, "json other"},
		{"cat a.json; pwd", list, "json joined"},
		{"cat a.html", "<html>", "html alone"},
		{"cat a.go", "package a", ""},
		{"git diff -- a.go", "diff --git a b", "git diff alone"},
	} {
		is, got := countOf(t, c.command, c.output), []string{}
		for _, way := range is.Ways {
			for name, n := range map[string][2]int{
				"alone": {way.Alone, way.AloneSessions}, "joined": {way.Joined, way.JoinedSessions}, "short": {way.Short, way.ShortSessions}, "other": {way.Other, way.Other},
			} {
				if n[0] > 0 {
					got = append(got, way.Way+" "+name)
				}
				if n[1] != n[0] {
					t.Errorf("%q: %d calls in %d sessions", c.command, n[0], n[1])
				}
			}
			if (way.AloneChars > 0) != (way.Alone > 0) || way.AloneChars > 0 && way.AloneChars != len(c.output) {
				t.Errorf("%q: %d characters", c.command, way.AloneChars)
			}
		}
		if (len(got) > 0) != (c.want != "") || c.want != "" && !slices.Contains(got, c.want) {
			t.Errorf("%q: %v and not %q", c.command, got, c.want)
		}
		if is.Lines != 1 || is.Sessions != 1 {
			t.Errorf("%q: %+v", c.command, is)
		}
	}
}

func TestACallIsDirectWhenItsOutputGoesToTheAgent(t *testing.T) {
	for command, want := range map[string]string{
		"wc -l a.go":                       "wc",
		"cd src && wc -l a.go; pwd":        "wc",
		"wc -l a.go 2>/dev/null":           "wc",
		"wc -l a.go | head -1":             "",
		"wc -l a.go > sizes":               "",
		"n=$(wc -l a.go)":                  "",
		"cat a.go | wc -l":                 "",
		"cd src; git show; git show | cat": "git show",
		"cd src && grep -rn word .":        "grep",
		"cd src && grep -rnE word .":       "",
		"cat a.json":                       "",
	} {
		got := ""
		for _, way := range countOf(t, command, "").Ways {
			if way.Direct == 1 && way.DirectSessions == 1 {
				got += way.Way
			} else if way.Direct != way.DirectSessions {
				t.Errorf("%q: %+v", command, way)
			}
		}
		if got != want {
			t.Errorf("%q: got %q and not %q", command, got, want)
		}
	}
}

func TestOneSimpleCommandIsReadAsTheWrapperReadsIt(t *testing.T) {
	for shell, want := range map[string][]string{
		`git log -n 5 -- 'a b' "c d"e`: {"git", "log", "-n", "5", "--", "a b", "c de"},
		"cat ''":                       {"cat", ""},
		" wc -l a \n":                  {"wc", "-l", "a"},
	} {
		if got := simple(shell); !slices.Equal(got, want) {
			t.Errorf("%q: %q", shell, got)
		}
	}
	for _, shell := range []string{"a | b", "a && b", "a; b", "a > b", "a < b", "a $B", "a `b`", "a *", "a ?", "a [b]", "A=1 b", "a &", `a \b`, `a "$B"`, "a 'b", "a\nb", "a #b", "~/a", "", " ", "!a", "a\tb", "a (b)", "a é"} {
		if got := simple(shell); got != nil {
			t.Errorf("%q: %q", shell, got)
		}
	}
}

func TestAStreamThatIsNotTheRecordedOneIsNotCounted(t *testing.T) {
	path, _ := saved(t, map[string]any{"type": "assistant"})
	got := NewActing("a case", "a side")
	err := got.Add(filepath.Dir(path), filepath.Base(path), strings.Repeat("0", 64))
	if err == nil || fmt.Sprint(got) != fmt.Sprint(NewActing("a case", "a side")) {
		t.Errorf("%v, %+v", err, got)
	}
}
