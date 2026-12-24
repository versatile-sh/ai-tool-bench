package ceiling

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

func TestTheCommandsOfOneLineOfShell(t *testing.T) {
	for shell, want := range map[string][]Part{
		"git status":                                    {{"git status", true}},
		"git -C /work --no-pager status -sb":            {{"git status", false}},
		"cd /work && git diff | head -50; ls -la":       {{"git diff", true}, {"ls", false}},
		"git diff --stat":                               {{"git diff", true}},
		"git diff --name-only":                          {{"git diff", false}},
		"git show HEAD:lib/a.js":                        {{"git show", false}},
		"git show abc123":                               {{"git show", true}},
		"git log --oneline -5 || git log -3":            {{"git log", false}, {"git log", true}},
		"grep -rn 'a; b | c' src":                       {{"grep", true}},
		"grep -n word one.go":                           {{"grep", false}},
		"grep -n word one.go two.go":                    {{"grep", true}},
		"grep -rl word .":                               {{"grep", false}},
		"cat a.go | grep -rn word":                      {{"cat", false}},
		"X=1 sed -n 1,9p a.go 2>&1; tail -5 b.go":       {{"sed", false}, {"sed", false}},
		"cat > a.py <<'EOF'\ngrep -rn it\nEOF\nls -R b": {{"cat", false}, {"ls", true}},
		"wc -l a.go":                                    {{"wc", true}},
		"wc -l":                                         {{"wc", false}},
		"find . -name '*.go'":                           {{"find", true}},
		"jq -c . a.json; jq . a.json":                   {{"jq", false}, {"jq", true}},
		"# git status":                                  {},
	} {
		if got := Parts(shell); !slices.Equal(got, want) {
			t.Errorf("%q: %v, not %v", shell, got, want)
		}
	}
}

func saved(t *testing.T, events ...any) (path, sum string) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "stream.jsonl.gz")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	hash, packed := sha256.New(), gzip.NewWriter(file)
	for _, event := range events {
		raw, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		raw = append(raw, '\n')
		hash.Write(raw)
		if _, err := packed.Write(raw); err != nil {
			t.Fatal(err)
		}
	}
	if err := packed.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return path, hex.EncodeToString(hash.Sum(nil))
}

type is = map[string]any

func asks(cached, stored, written int) []any {
	return []any{
		is{"type": "stream_event", "event": is{"type": "message_start", "message": is{"usage": is{"cache_read_input_tokens": cached, "cache_creation_input_tokens": stored, "cache_creation": is{"ephemeral_1h_input_tokens": stored}}}}},
		is{"type": "stream_event", "event": is{"type": "message_delta", "usage": is{"output_tokens": written}}},
	}
}

func calls(id, tool, shell, output, parent string) []any {
	return []any{
		is{"type": "assistant", "parent_tool_use_id": parent, "message": is{"content": []any{is{"type": "tool_use", "id": id, "name": tool, "input": is{"command": shell}}}}},
		is{"type": "user", "parent_tool_use_id": parent, "message": is{"content": []any{is{"type": "tool_result", "tool_use_id": id, "content": output}}}},
	}
}

func TestAnOutputIsStoredOnceAndReadAgainByEachLaterRequest(t *testing.T) {
	path, sum := saved(t, slices.Concat(
		asks(0, 1000, 50), calls("a", "Bash", "git status", strings.Repeat("s", 40), ""), calls("h", "Bash", "git log", "not of this agent", "a"),
		asks(1000, 150, 10), calls("b", "Bash", "cat a.go; grep -rn w .", "plain text\na.go:12:text\n", ""), calls("c", "Read", "", strings.Repeat("r", 24), ""),
		asks(1150, 210, 10),
		asks(1360, 10, 10),
	)...)
	price := session.Price{CacheWrite1h: 4e6, CacheRead: 1e5}
	got, err := Count(filepath.Dir(path), filepath.Base(path), sum, price)
	if err != nil {
		t.Fatal(err)
	}
	near := func(what string, got, want float64) {
		if math.Abs(got-want) > 1e-6 {
			t.Errorf("%s: %f, not %f", what, got, want)
		}
	}
	status, second := 100*(4+0.1*2), 200*(4+0.1)
	near("everything read", got.ReadUSD, status+second)
	near("git status", got.Functions["git status"].ReachedUSD, status)
	near("grep", got.Functions["grep"].USD, second/2*13/24)
	near("cat", got.Functions["cat"].USD, second/2*11/24)
	if len(got.Functions) != 3 || got.Functions["cat"].Reached != 0 || got.Functions["grep"].Reached != 1 {
		t.Errorf("the functions are %+v", got.Functions)
	}
	if _, err := Count(filepath.Dir(path), filepath.Base(path), "another", price); err == nil {
		t.Error("a stream that is not the recorded one was counted")
	}
}
