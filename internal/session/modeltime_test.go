package session

import (
	"os"
	"path/filepath"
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

func TestAStoppedSessionTakesItsReasoningFromTheStream(t *testing.T) {
	const asked = `{"type":"system","subtype":"status","status":"requesting","written_at":"2026-12-24T10:00:00Z"}`
	const began = `{"type":"stream_event","event":{"type":"message_start","message":{"id":"m1","model":"m","usage":{"input_tokens":5,"output_tokens":1}}}}`
	const wrote = `{"type":"stream_event","api_message_id":"m1","event":{"type":"message_delta","usage":{"input_tokens":5,"output_tokens":9,"output_tokens_details":{"thinking_tokens":6}}}}`
	for name, c := range map[string]struct {
		end  []string
		want int
	}{"stopped": {nil, 6}, "ended": {[]string{`{"type":"result","subtype":"success","written_at":"2026-12-24T10:00:01Z","modelUsage":{"m":{"inputTokens":5,"outputTokens":9,"thinkingTokens":4}}}`}, 4}} {
		s := newStage()
		s.say = func(string, sandbox.Box) ([]string, int) { return append([]string{asked, began, wrote}, c.end...), 0 }
		r := recorder(t, s, 1, 100)
		r.Plan.Adapter = "claude-code"
		rec := record(t, r)
		row := &rec.Sessions[0]
		for model, used := range row.Models {
			if used.Thinking != c.want {
				t.Errorf("%s: recorded with %d tokens of reasoning, not %d", name, used.Thinking, c.want)
			}
			used.Thinking = c.want - 3
			row.Models[model] = used
		}
		row.Tokens.Thinking = c.want - 3
		if err := r.Plan.readStreams(rec, r.Out); err != nil {
			t.Fatal(err)
		}
		want := map[string]int{"stopped": 6, "ended": 1}[name]
		if row.Tokens.Thinking != want || row.Models["m"].Thinking != want {
			t.Errorf("%s: read again, %d tokens of reasoning and not %d: %+v", name, row.Tokens.Thinking, want, row.Models)
		}
	}
}
