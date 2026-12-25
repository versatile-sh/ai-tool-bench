package session

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func at(ms int) string {
	return fmt.Sprintf(`"2026-12-24T00:%02d:%02d.%03dZ"`, ms/60000, ms/1000%60, ms%1000)
}

func asks(ms int) string {
	return `{"type":"system","subtype":"status","status":"requesting","written_at":` + at(ms) + `}`
}

func starts(first, read, stored int) string {
	return fmt.Sprintf(`{"type":"stream_event","ttft_ms":%d,"event":{"type":"message_start","message":{"id":"m","model":"m","usage":{"input_tokens":2,"cache_read_input_tokens":%d,"cache_creation_input_tokens":%d,"cache_creation":{"ephemeral_1h_input_tokens":%d}}}}}`, first, read, stored, stored)
}

func thinks(ms, took int) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":%s,"thinking_duration_ms":%d,"message":{"id":"m","model":"m","content":[{"type":"thinking"}]}}`, at(ms), took)
}

func notes(ms int) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":%s,"narration_block_indexes":[0],"message":{"id":"m","model":"m","content":[{"type":"thinking","thinking":"Reading the parser."}]}}`, at(ms))
}

func writes(ms int) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":%s,"message":{"id":"m","model":"m","content":[{"type":"text","text":"a"}]}}`, at(ms))
}

func calls(ms int, id string) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":%s,"message":{"id":"m","model":"m","content":[{"type":"tool_use","id":%q,"name":"Bash"}]}}`, at(ms), id)
}

func returns(ms int, id string) string {
	return fmt.Sprintf(`{"type":"user","timestamp":%s,"message":{"content":[{"type":"tool_result","tool_use_id":%q,"content":"ok"}]}}`, at(ms), id)
}

func ends(ms int) string {
	return fmt.Sprintf(`{"type":"result","written_at":%s,"duration_api_ms":1,"begun_message_ids":["m"]}`, at(ms))
}

func traced(wall int64, lines ...string) *Trace {
	t := newTracer(false)
	for _, line := range lines {
		t.read([]byte(line))
	}
	return t.finish(wall)
}

func TestEachMomentBelongsToOnePhase(t *testing.T) {
	const helper = `{"type":"assistant","parent_tool_use_id":"a","timestamp":"2026-12-24T00:00:01.000Z","message":{"id":"h","model":"m","content":[{"type":"thinking"},{"type":"tool_use","id":"hb","name":"Read"}]}}`
	for name, c := range map[string]struct {
		lines []string
		want  Phases
	}{
		"reasoning, then a tool": {
			[]string{asks(0), starts(100, 0, 0), thinks(1000, 700), calls(1500, "a"), returns(3500, "a"), asks(3600), starts(200, 0, 0), writes(4000), ends(4100)},
			Phases{WaitingMS: 300 + 200, WorkingMS: 700 + 500 + 200, ToolMS: 2000, RestMS: 1100, ThinkingMS: 700},
		},
		"text before the reasoning": {
			[]string{asks(0), starts(100, 0, 0), writes(400), thinks(1000, 500), ends(1000)},
			Phases{WaitingMS: 100, WorkingMS: 400 + 500, RestMS: 4000, ThinkingMS: 500},
		},
		"a text that was there at once after long reasoning": {
			[]string{asks(0), starts(100, 0, 0), thinks(3100, 3000), writes(3110), ends(3110)},
			Phases{WaitingMS: 100, WorkingMS: 3010, RestMS: 1890, ThinkingMS: 3000},
		},
		"the same answer with a text that took its time": {
			[]string{asks(0), starts(100, 0, 0), thinks(1100, 1000), writes(3110), ends(3110)},
			Phases{WaitingMS: 100, WorkingMS: 3010, RestMS: 1890, ThinkingMS: 1000},
		},
		"a note for the person is no reasoning": {
			[]string{asks(0), starts(100, 0, 0), thinks(1100, 1000), notes(1900), calls(2000, "a"), returns(2500, "a"), ends(2500)},
			Phases{WaitingMS: 100, WorkingMS: 1900, ToolMS: 500, RestMS: 2500, ThinkingMS: 1000},
		},
		"two tools at the same time count once": {
			[]string{asks(0), starts(0, 0, 0), calls(100, "a"), calls(300, "b"), returns(1300, "a"), returns(1100, "b"), ends(1300)},
			Phases{WorkingMS: 300, ToolMS: 1000, RestMS: 3700},
		},
		"a tool that ended while the model still wrote counts nothing": {
			[]string{asks(0), starts(0, 0, 0), calls(100, "a"), returns(200, "a"), writes(900), ends(900)},
			Phases{WorkingMS: 900, RestMS: 4100},
		},
		"another try is still waiting": {
			[]string{asks(0), `{"type":"system","subtype":"api_retry","retry_delay_ms":500,"written_at":` + at(1000) + `}`, starts(100, 0, 0), writes(1700), ends(1700)},
			Phases{WaitingMS: 1600, WorkingMS: 100, RestMS: 3300},
		},
		"no answer until the time is over": {[]string{asks(0)}, Phases{WaitingMS: 5000}},
		"a tool until the time is over":    {[]string{asks(0), starts(0, 0, 0), calls(500, "a")}, Phases{WorkingMS: 500, ToolMS: 4500}},
		"reasoning until the time is over": {[]string{asks(0), starts(200, 0, 0), writes(200), `{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"thinking"}}}`}, Phases{WaitingMS: 200, WorkingMS: 4800, ThinkingMS: 4800}},
		"a helper works inside its tool": {
			[]string{asks(0), starts(0, 0, 0), calls(100, "a"), helper, returns(1400, "hb"), returns(2100, "a"), ends(2100)},
			Phases{WorkingMS: 100, ToolMS: 2000, RestMS: 2900},
		},
		"a helper that goes on in the background": {
			[]string{asks(0), starts(0, 0, 0), calls(100, "a"), returns(110, "a"), asks(120), starts(80, 0, 0), writes(300), `{"type":"system","subtype":"task_notification","tool_use_id":"a","written_at":` + at(2300) + `}`, ends(2300)},
			Phases{WaitingMS: 80, WorkingMS: 200, ToolMS: 20 + 2000, RestMS: 2700},
		},
		"clocks that disagree never go below zero": {
			[]string{asks(1000), starts(9000, 0, 0), thinks(1500, 9000), calls(1400, "a"), returns(1200, "a"), ends(9000)},
			Phases{WorkingMS: 500, RestMS: 4500, ThinkingMS: 500},
		},
	} {
		if got := traced(5000, c.lines...).Phases(5000); got != c.want {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
	if traced(5000, goodEnd) != nil {
		t.Error("a stream without requests has a trace")
	}
}

func TestAnAnswerThatBrokeOffIsARequestOfItsOwn(t *testing.T) {
	const begun = `{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"thinking"}}}`
	again := func(ms int) string {
		return `{"type":"system","subtype":"api_retry","retry_delay_ms":500,"written_at":` + at(ms) + `}`
	}
	const written = `{"type":"stream_event","event":{"type":"message_delta","usage":{"output_tokens":40}}}`
	first := strings.Replace(starts(100, 2000, 300), `"usage":{`, `"usage":{"output_tokens":9,`, 1)
	trace := traced(9000, asks(0), starts(100, 0, 2000), writes(400), written, asks(500), again(600), first, begun, again(2000), again(3000), starts(200, 2300, 10), writes(4000), ends(4000))
	if len(trace.Requests) != 3 || trace.Requests[1].Retries != 1 || trace.Requests[2].Retries != 2 || trace.Requests[2].AtMS != 2000 || trace.Requests[2].RetryMS != 3500 {
		t.Fatalf("%+v", trace.Requests)
	}
	if sum, want := trace.models()["m"], (Tokens{Input: 6, CacheWrite1h: 2310, CacheRead: 4300, Output: 40}); sum != want {
		t.Errorf("the requests used %+v, not %+v", sum, want)
	}
	if got, want := trace.Phases(4000), (Phases{WaitingMS: 100 + 3200, WorkingMS: 300 + 300, RestMS: 100}); got != want {
		t.Errorf("%+v, want %+v", got, want)
	}
	if f := trace.Forecast(); f.Breaks != nil || f.Agreed != 2 {
		t.Errorf("%+v", f)
	}
	if cut := traced(9000, asks(0), starts(100, 0, 2000), begun, again(2000)); len(cut.Requests) != 2 || len(cut.Requests[1].Blocks) != 0 {
		t.Errorf("a block that broke off went on in the next try: %+v", cut.Requests)
	}
	seen, audit := newTracer(false), Audit{Reasons: map[string]int{}}
	for _, line := range []string{asks(0), starts(100, 0, 2000), begun, again(600), starts(100, 2000, 300), writes(4000), strings.Replace(ends(4000), `["m"]`, `["m","n"]`, 1)} {
		seen.read([]byte(line))
	}
	audit.add(1, &Row{Timeline: Timeline{Steps: 2, WallMS: 4000}, Tokens: Tokens{Input: 4, CacheWrite1h: 2300, CacheRead: 2000, Output: 300}}, seen)
	if audit.Problems != nil || audit.Requests != 2 {
		t.Errorf("%+v", audit)
	}
}

func TestTextsThatWereThereAtOnceAreCounted(t *testing.T) {
	trace := traced(9000, asks(0), starts(1, 0, 0), thinks(1000, 900), writes(1050), asks(1100), starts(1, 0, 0), thinks(2000, 800), notes(2010), calls(2051, "a"),
		returns(2060, "a"), asks(2100), starts(1, 0, 0), thinks(3000, 800), calls(3051, "b"), returns(3060, "b"), asks(3100), starts(1, 0, 0), thinks(4000, 1), writes(4051), ends(4051))
	texts, calls := trace.following("text"), trace.following("tool_use")
	if texts != (Following{All: 2, AtOnce: 1}) || calls != (Following{All: 1}) || trace.ThinkingCalls() != 4 || trace.notes() != 1 {
		t.Errorf("texts %+v, calls %+v, %d requests with reasoning, %d notes", texts, calls, trace.ThinkingCalls(), trace.notes())
	}
	if only := traced(100, asks(0), starts(1, 0, 0), notes(50), writes(60), ends(60)); only.ThinkingCalls() != 0 || only.following("text").All != 0 || only.Phases(60).ThinkingMS != 0 {
		t.Errorf("a note alone counts as reasoning: %+v", only.Requests)
	}
}

func TestHelpersAndReasoningAreCounted(t *testing.T) {
	trace := traced(
		9000, asks(0), starts(1, 0, 0), thinks(10, 5), thinks(20, 5), calls(30, "a"),
		`{"type":"assistant","parent_tool_use_id":"a","timestamp":`+at(100)+`,"message":{"id":"h","model":"small","usage":{"cache_read_input_tokens":7},"content":[{"type":"redacted_thinking"}]}}`,
		`{"type":"assistant","parent_tool_use_id":"a","timestamp":`+at(200)+`,"message":{"id":"h","model":"small","content":[{"type":"text","text":"b"}]}}`,
		returns(300, "a"), asks(310), starts(1, 0, 0), writes(400), ends(400),
	)
	if len(trace.Requests) != 3 || trace.ThinkingCalls() != 2 || !trace.Requests[1].Helper || len(trace.Requests[1].Blocks) != 2 || trace.Requests[1].Tokens.CacheRead != 7 {
		t.Errorf("%d requests, %d with reasoning, %+v", len(trace.Requests), trace.ThinkingCalls(), trace.Requests)
	}
}

func TestTheCacheIsForecastFromTheTalkAlone(t *testing.T) {
	other := strings.Replace(starts(1, 0, 9000), `"model":"m"`, `"model":"other"`, 1)
	for name, c := range map[string]struct {
		lines  []string
		want   []Break
		agreed int
		more   int
	}{
		"kept":            {[]string{asks(0), starts(1, 500, 1500), writes(5), asks(10), starts(1, 2000, 30), writes(20)}, nil, 1, 0},
		"changed":         {[]string{asks(0), starts(1, 500, 1500), writes(5), asks(10), starts(1, 500, 1530), writes(20)}, []Break{{2, 2000, 500, StartChanged}}, 0, 0},
		"after an hour":   {[]string{asks(0), starts(1, 0, 2000), writes(5), strings.Replace(asks(1), "T00:", "T01:", 1), starts(1, 0, 2030), writes(20)}, []Break{{2, 2000, 0, Expired}}, 1, 0},
		"six minutes":     {[]string{asks(0), starts(1, 0, 2000), writes(5), asks(360_000), starts(1, 2000, 9), writes(360_010)}, nil, 1, 0},
		"five minutes":    {[]string{asks(0), strings.Replace(starts(1, 0, 2000), `"ephemeral_1h_input_tokens":2000`, "", 1), writes(5), asks(360_000), starts(1, 0, 2009), writes(360_010)}, []Break{{2, 2000, 0, Expired}}, 1, 0},
		"shortened":       {[]string{asks(0), starts(1, 0, 2000), writes(5), `{"type":"system","subtype":"compact_boundary"}`, asks(10), starts(1, 900, 10), writes(20)}, []Break{{2, 2000, 900, Shortened}}, 1, 0},
		"another model":   {[]string{asks(0), starts(1, 0, 2000), writes(5), asks(10), other, writes(20)}, []Break{{2, 2000, 0, OtherAnswers}}, 1, 0},
		"a gift":          {[]string{asks(0), starts(1, 0, 2000), writes(5), asks(10), starts(1, 2500, 10), writes(20)}, nil, 1, 1},
		"false alarm":     {[]string{asks(0), starts(1, 0, 2000), writes(5), `{"type":"system","subtype":"compact_boundary"}`, asks(10), starts(1, 2000, 10), writes(20)}, nil, 0, 0},
		"a single answer": {[]string{asks(0), starts(1, 0, 2000), writes(5)}, nil, 0, 0},
	} {
		got := traced(9000, c.lines...).Forecast()
		if !slices.Equal(got.Breaks, c.want) || got.Agreed != c.agreed || got.More != c.more {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestTheFlatRowSharesTheCacheOfItsOwnSession(t *testing.T) {
	trace := traced(9000, asks(0), starts(1, 1000, 1000), writes(5), asks(10), starts(1, 2000, 98), writes(20), ends(20))
	rec := Recording{Sessions: []Row{{SameTime: true, Wait: &Wait{}, BusyBefore: new(0.0), BorrowedTokens: 1000, Timeline: Timeline{WallMS: 9000}, Trace: trace, Tokens: Tokens{Input: 4, CacheRead: 3000, CacheWrite1h: 1098}}}}
	m := rec.Measures()[0]
	if *m.CacheHitLater != 100*2000.0/2100 || *m.CacheHit != 100*2000.0/4102 || *m.CacheBreaks != 0 {
		t.Errorf("%v%% later, %v%% of all", *m.CacheHitLater, *m.CacheHit)
	}
	rec.Sessions[0].Second = []Row{{Wait: &Wait{}, BusyBefore: new(0.0), Timeline: Timeline{WallMS: 1000}}}
	if m := rec.Measures()[0]; m.Requests != nil || m.PhaseRestMS != nil {
		t.Error("a part without a trace was added up")
	}
	rec.Sessions[0].Second[0].Trace = trace
	m = rec.Measures()[0]
	if *m.Requests != 4 || *m.PhaseWaitingMS+*m.PhaseWorkingMS+*m.PhaseToolMS+*m.PhaseRestMS != *m.TotalMS || *m.TotalMS != 10_000 {
		t.Errorf("%+v", m)
	}
}
