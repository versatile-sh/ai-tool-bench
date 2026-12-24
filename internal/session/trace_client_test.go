package session

import (
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
)

func TestTheRealClientGivesTheSameWorkWhetherATextComesAtOnceOrNot(t *testing.T) {
	const tolerated = 250
	p := sessionPlan(t, "plan.toml")
	smaller(p, "fix-chi", "no-tool")
	usage := fakemodel.Usage{Input: 1, Output: 40}
	reasoning := func(ms int) fakemodel.Block {
		return fakemodel.Block{Type: "thinking", Text: "one two three four five six", MS: ms}
	}
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{WaitMS: 300, Usage: usage, Blocks: []fakemodel.Block{reasoning(1500), {Type: "text", Text: "it was all there at once"}, bash("true")}},
		{WaitMS: 300, Usage: usage, Blocks: []fakemodel.Block{reasoning(300), {Type: "text", Text: "it came word by word", MS: 1200}, bash("true")}},
		{WaitMS: 300, Usage: usage, Blocks: []fakemodel.Block{{Type: "note", Text: "Now the tests.", MS: 400}, bash("true")}},
		{WaitMS: 300, Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: "done", MS: 100}}},
	}}, nil)
	rec, err := o.Record(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := o.Plan.readStreams(rec, o.Out); err != nil {
		t.Fatal(err)
	}
	row := rec.Sessions[0]
	sent := o.main(row)
	if len(row.Trace.Requests) != 4 || len(sent) != 4 {
		t.Fatalf("%d requests in the stream, %d at the server", len(row.Trace.Requests), len(sent))
	}
	parts := make([]Phases, len(sent))
	for i, ask := range row.Trace.Requests {
		parts[i] = (&Trace{EndMS: row.Trace.EndMS, Requests: []Ask{ask}}).Phases(row.Trace.EndMS)
		server := sent[i].Sent[len(sent[i].Sent)-1].To - sent[i].Sent[0].From
		if moved := parts[i].WorkingMS - server; moved < -tolerated || moved > tolerated {
			t.Errorf("request %d: %d ms at work, and the server wrote for %d ms", i+1, parts[i].WorkingMS, server)
		}
	}
	if parts[0].ThinkingMS < 1500-tolerated || parts[1].ThinkingMS > 300+tolerated || parts[2].ThinkingMS != 0 {
		t.Errorf("at most this much reasoning: %d, %d and %d ms", parts[0].ThinkingMS, parts[1].ThinkingMS, parts[2].ThinkingMS)
	}
	if text := row.Trace.following("text"); text != (Following{All: 2, AtOnce: 1}) || row.Trace.notes() != 1 || row.Trace.ThinkingCalls() != 2 {
		t.Errorf("texts after reasoning %+v, %d notes, %d requests with reasoning", text, row.Trace.notes(), row.Trace.ThinkingCalls())
	}
}

func TestTheRealClientShowsHelpersParallelToolsAndRepeatedTries(t *testing.T) {
	p := sessionPlan(t, "plan.toml")
	smaller(p, "fix-chi", "no-tool")
	helper := fakemodel.Block{Type: "tool_use", Name: "Task", MS: 100, Input: map[string]any{"description": "count", "prompt": fakemodel.HelperMark + ": count the files", "subagent_type": "general-purpose"}}
	o := realClient(t, p, fakemodel.Script{
		Turns: []fakemodel.Turn{
			{WaitMS: 200, Usage: fakemodel.Usage{Input: 2, CacheWrite1h: 9000, Output: 50}, Blocks: []fakemodel.Block{{Type: "thinking", Text: "two at once", MS: 400}, bash("ls; sleep 2"), bash("ls /; sleep 1")}},
			{Status: 529, Tries: 2, Usage: fakemodel.Usage{Input: 2, CacheWrite1h: 300, CacheRead: 9000, Output: 50}, Blocks: []fakemodel.Block{helper}},
			{Usage: fakemodel.Usage{Input: 2, CacheWrite1h: 300, CacheRead: 5000, Output: 50}, Blocks: []fakemodel.Block{{Type: "text", Text: "done", MS: 100}}},
			{Usage: fakemodel.Usage{Input: 2, CacheWrite1h: 40, CacheRead: 5300, Output: 50}, Blocks: []fakemodel.Block{{Type: "text", Text: "the helper found seven", MS: 100}}},
		},
		Helper: []fakemodel.Turn{
			{Usage: fakemodel.Usage{Input: 1, CacheWrite1h: 700, Output: 9}, Blocks: []fakemodel.Block{{Type: "thinking", Text: "count", MS: 300}, bash("sleep 1")}},
			{Usage: fakemodel.Usage{Input: 1, CacheRead: 700, Output: 9}, Blocks: []fakemodel.Block{{Type: "text", Text: "seven", MS: 100}}},
		},
	}, nil)
	rec, err := o.Record(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := o.Plan.readStreams(rec, o.Out); err != nil {
		t.Fatal(err)
	}
	row := rec.Sessions[0]
	m, spent := rec.Measures()[0], row.Trace.Phases(row.WallMS)
	if *m.Requests != 6 || *m.ThinkingCalls != 2 || *m.CacheBreaks != 1 || row.Breaks[0].Reason != StartChanged || row.Breaks[0].Found != 5000 {
		t.Errorf("%d requests, %d with reasoning, breaks %+v", *m.Requests, *m.ThinkingCalls, row.Breaks)
	}
	if row.Trace.Requests[1].Retries != 2 || spent.WaitingMS < 500 {
		t.Errorf("the repeated request is %+v, %d ms of waiting", row.Trace.Requests[1], spent.WaitingMS)
	}
	if tools := spent.ToolMS; tools < 3200 || tools > 5500 {
		t.Errorf("two seconds of commands at once and a helper of more than one second took %d ms", tools)
	}
	if spent.ThinkingMS < 350 || spent.ThinkingMS > 700 {
		t.Errorf("%d ms of reasoning", spent.ThinkingMS)
	}
	a, err := AuditFolder(o.Out)
	if err != nil || len(a.Problems) > 0 || a.Requests != 6 || a.Forecast.Kept != 3 || a.Forecast.Agreed != 2 {
		t.Errorf("%+v, %v", a, err)
	}
}
