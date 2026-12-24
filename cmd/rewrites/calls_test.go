package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestACallIsAProgramThatAShellStarts(t *testing.T) {
	for command, want := range map[string]int{
		"comby -version": 1,
		"cd src && comby 'a(:[x])' 'b(:[x])' .go":                            1,
		"comby 'a' 'b' .go -in-place; comby 'c' 'd' .go":                     2,
		"for f in $(ls)\ndo\n  comby 'a' 'b' \"$f\"\ndone":                   1,
		"for f in *.go; do comby 'a' 'b' \"$f\"; done":                       1,
		"grep -rl old . | xargs -n 1 comby 'a' 'b'":                          1,
		"grep -rl old . | xargs /work/tool/bin/comby 'a' 'b'":                1,
		"ls *.go | xargs -0 -P 4 -I {} comby 'a' 'b' {}":                     1,
		"timeout 60 comby 'a' 'b' .go":                                       1,
		"if comby 'a' 'b' .go; then echo yes; fi":                            1,
		"n=$(comby 'a' 'b' .go -count)":                                      1,
		"LC_ALL=C comby 'a' 'b' .go":                                         1,
		"comby":                                                              1,
		"which comby":                                                        0,
		"command -v comby":                                                   0,
		"echo comby is here":                                                 0,
		"grep -rn comby .":                                                   0,
		"cat ~/.claude/CLAUDE.md # comby ":                                   0,
		"sed -i 's/a/b/' comby.go":                                           0,
		"combyx 'a' 'b'":                                                     0,
		"git add comby && git commit -m 'use comby for the next big change'": 0,
	} {
		if got := len(callOf("comby").FindAllString(command, -1)); got != want {
			t.Errorf("%q has %d calls, not %d", command, got, want)
		}
	}
}

func TestTheCallsOfAProgramAreCountedInTheSavedStreams(t *testing.T) {
	dir := t.TempDir()
	type row struct {
		Task   string `json:"task"`
		Arm    string `json:"arm"`
		Run    int    `json:"run"`
		Same   bool   `json:"same_time"`
		Stream string `json:"stream"`
	}
	rows := []row{}
	session := func(job, arm string, run int, same bool, commands ...string) {
		var packed bytes.Buffer
		zip := gzip.NewWriter(&packed)
		lines := []any{map[string]any{"type": "system", "subtype": "init"}, map[string]any{"type": "user", "message": map[string]any{"content": "comby 'a' 'b'"}}}
		for _, command := range commands {
			lines = append(lines, map[string]any{"type": "assistant", "message": map[string]any{"content": []any{
				map[string]any{"type": "text", "text": "comby 'a' 'b'"},
				map[string]any{"type": "tool_use", "name": "Bash", "input": map[string]any{"command": command}},
			}}})
		}
		for _, line := range lines {
			if err := json.NewEncoder(zip).Encode(line); err != nil {
				t.Fatal(err)
			}
		}
		if err := zip.Close(); err != nil {
			t.Fatal(err)
		}
		one := row{job, arm, run, same, filepath.Join("proof", job, arm, string(rune('0'+run)), "stream.jsonl.gz")}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, one.Stream)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, one.Stream), packed.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, one)
	}
	store := func() {
		raw, err := json.Marshal(map[string]any{"sessions": rows})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "sessions.json"), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	session("go-any", "no-tool", 1, true, "comby 'a' 'b'")
	store()
	if err := calls(dir, &bytes.Buffer{}); err == nil {
		t.Error("a recording without a session of the program is counted")
	}
	session("go-any", "comby", 1, true, "comby -help", "ls && comby 'a' 'b' .go -in-place")
	session("go-any", "comby", 2, true, "sed -i 's/a/b/' x.go")
	session("js-throw-error", "comby", 1, true, "comby 'a' 'b' .ts")
	session("js-throw-error", "comby", 2, false, "comby 'a' 'b' .ts")
	store()
	var said bytes.Buffer
	if err := calls(dir, &said); err != nil {
		t.Fatal(err)
	}
	const want = "go-any: called in 1 of 2 sessions, 2 calls\njs-throw-error: called in 1 of 1 sessions, 1 calls\nall jobs: called in 2 of 3 sessions, 3 calls\n"
	if said.String() != want {
		t.Errorf("got\n%swant\n%s", said.String(), want)
	}
}
