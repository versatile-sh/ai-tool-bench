package session

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestTheSavedStreamHoldsNoTextOfSerena(t *testing.T) {
	lines := [][]byte{
		[]byte(`{"type":"system","subtype":"hook_response","output":"PROSE-hook","stdout":"PROSE-hook"}` + "\n"),
		[]byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"a","name":"mcp__serena__initial_instructions","input":{}},{"type":"tool_use","id":"b","name":"mcp__serena__serena_repl","input":{"code":"s.info('x')"}},{"type":"tool_use","id":"c","name":"mcp__serena__serena_repl","input":{"code":"s.lsp.find_symbol('y')"}}]}}`),
		[]byte(`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"a","content":[{"type":"text","text":"{\"result\":\"PROSE-manual\"}"}]}]},"tool_use_result":{"result":"PROSE-manual"}}`),
		[]byte(`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"b","content":"PROSE-info"},{"type":"tool_result","tool_use_id":"c","content":"KEPT-code"},{"type":"tool_result","tool_use_id":"d","is_error":true,"content":"Too many consecutive grep calls PROSE-denial"}]}}`),
	}
	got := withoutGPL(true, lines)
	all := bytes.Join(got, nil)
	if bytes.Contains(all, []byte("PROSE")) || !bytes.Contains(all, []byte("KEPT-code")) || !bytes.Contains(all, []byte("[withheld: 10 characters, SHA-256 ")) {
		t.Errorf("the saved stream is %s", all)
	}
	for _, line := range got {
		if !json.Valid(line) {
			t.Errorf("not JSON: %s", line)
		}
	}
	if other := withoutGPL(false, lines); !bytes.Equal(bytes.Join(other, nil), bytes.Join(lines, nil)) {
		t.Errorf("another side changed: %s", other)
	}
}
