package session

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

func TestTheTimeWithTheModelComesFromTheSavedStream(t *testing.T) {
	s := newStage()
	s.say = func(arm string, _ sandbox.Box) ([]string, int) {
		if arm == "one" {
			return []string{goodEnd}, 0
		}
		return []string{goodEnd, `{"type":"result","duration_ms":9,"duration_api_ms":7}`}, 0
	}
	r := recorder(t, s, 1, 100)
	rec := record(t, r)
	if err := r.Plan.readStreams(rec, r.Out); err != nil {
		t.Fatal(err)
	}
	for _, m := range rec.Measures() {
		if m.Arm == "one" && m.ModelMS != nil || m.Arm != "one" && (m.ModelMS == nil || *m.ModelMS != 7) {
			t.Errorf("%s waited %v", m.Arm, m.ModelMS)
		}
	}
	other, err := os.ReadFile(filepath.Join(r.Out, rec.Sessions[1].Stream))
	if err != nil {
		t.Fatal(err)
	}
	for i := range rec.Sessions {
		if rec.Sessions[i].StreamSHA256 != rec.Sessions[1].StreamSHA256 {
			if err := os.WriteFile(filepath.Join(r.Out, rec.Sessions[i].Stream), other, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	if r.Plan.readStreams(rec, r.Out) == nil {
		t.Error("a stream of another session was read")
	}
}

func TestAStoppedSessionTakesItsTokensAndItsPriceFromTheStream(t *testing.T) {
	const million = 1_000_000
	lines := []string{
		`{"type":"system","subtype":"status","status":"requesting","written_at":"2026-12-24T10:00:00Z"}`,
		fmt.Sprintf(`{"type":"stream_event","event":{"type":"message_start","message":{"id":"m1","model":"m","usage":{"input_tokens":5,"output_tokens":1,"cache_creation_input_tokens":%[1]d,"cache_creation":{"ephemeral_1h_input_tokens":%[1]d}}}}}`, million),
		fmt.Sprintf(`{"type":"stream_event","api_message_id":"m1","event":{"type":"message_delta","usage":{"input_tokens":5,"output_tokens":9,"cache_creation_input_tokens":%d,"output_tokens_details":{"thinking_tokens":6}}}}`, million),
	}
	said := fmt.Sprintf(`{"type":"result","subtype":"success","written_at":"2026-12-24T10:00:01Z","begun_message_ids":["m1"],"modelUsage":{"m":{"inputTokens":5,"outputTokens":9,"cacheCreationInputTokens":%[1]d,"cacheCreationEphemeral1hInputTokens":%[1]d,"thinkingTokens":6}}}`, million)
	right, old := Tokens{Input: 5, CacheWrite1h: million, Output: 9, Thinking: 6}, Tokens{Input: 5, CacheWrite5m: million, Output: 9}
	for name, c := range map[string]struct {
		end  []string
		read Tokens
		usd  float64
	}{"stopped": {nil, right, 2}, "ended": {[]string{said}, old, 1.25}} {
		s := newStage()
		s.say = func(string, sandbox.Box) ([]string, int) { return append(lines[:3:3], c.end...), 0 }
		r := recorder(t, s, 1, 100)
		r.Plan.Adapter, r.Plan.Prices["m"] = "claude-code", fourPrices
		if first := record(t, r).Sessions[0]; first.Tokens != right || first.Models["m"] != right || math.Abs(*first.AloneUSD-2) > 1e-3 {
			t.Errorf("%s: recorded with %+v, %+v and $%v", name, first.Tokens, first.Models, *first.AloneUSD)
		}
		if a, err := AuditFolder(r.Out); err != nil || strings.Contains(strings.Join(a.Problems, "\n"), "add up to {") {
			t.Errorf("%s: %+v, %v", name, a, err)
		}
		_, rec := saved(t, r)
		for i := range rec.Sessions {
			rec.Sessions[i].Tokens, rec.Sessions[i].Models = old, map[string]Tokens{"m": old}
		}
		if err := rec.save(r.guard, r.file()); err != nil {
			t.Fatal(err)
		}
		if a, err := AuditFolder(r.Out); err != nil || strings.Count(strings.Join(a.Problems, "\n"), "add up to {") != len(rec.Sessions) {
			t.Errorf("%s: %+v, %v", name, a, err)
		}
		rec, err := r.Plan.Read(r.Out)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rec.Sessions {
			if row.Tokens != c.read || row.Models["m"] != c.read || math.Abs(*row.AloneUSD-c.usd) > 1e-3 {
				t.Errorf("%s: read again with %+v, %+v and $%v", name, row.Tokens, row.Models, *row.AloneUSD)
			}
		}
		_, err = rec.Read(nil)
		if refused := err != nil && strings.Contains(err.Error(), "its requests read and stored"); refused != (c.read != right) {
			t.Errorf("%s: a publication says %v", name, err)
		}
		if named := strings.Contains(strings.Join(r.Plan.wrong(&rec.Sessions[0]), "\n"), "its requests read and stored"); named != (c.read != right) {
			t.Errorf("%s: a look names it: %t", name, named)
		}
	}
}
