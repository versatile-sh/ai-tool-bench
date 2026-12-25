package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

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
	session("js-throw-error", "comby", 1, true, "comby -help")
	session("js-throw-error", "comby", 2, false, "comby 'a' 'b' .ts")
	store()
	var said bytes.Buffer
	if err := calls(dir, &said); err != nil {
		t.Fatal(err)
	}
	const want = `go-any: called in 1 of 2 sessions, in 1 for more than its help, 2 calls
js-throw-error: called in 1 of 1 sessions, in 0 for more than its help, 1 calls
all jobs: called in 2 of 3 sessions, in 1 for more than its help, 3 calls
`
	if said.String() != want {
		t.Errorf("got\n%swant\n%s", said.String(), want)
	}
}
