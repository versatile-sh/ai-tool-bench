package session

import (
	"reflect"
	"testing"
)

type timedLine struct {
	at   int64
	text string
}

func eventsOf(read Adapter, lines []timedLine) []Event {
	out := []Event{}
	for _, l := range lines {
		for _, e := range read([]byte(l.text)) {
			e.At = l.at
			out = append(out, e)
		}
	}
	return out
}

func stream(event string) string { return `{"type":"stream_event","event":` + event + `}` }

func TestEveryPartOfAClaudeSessionByHand(t *testing.T) {
	first := int64(4000)
	lines := []timedLine{
		{50, `{"type":"system","subtype":"status","status":"requesting"}`},
		{100, stream(`{"type":"message_start","message":{"id":"m1","model":"a","usage":{"input_tokens":5,"output_tokens":1}}}`)},
		{200, stream(`{"type":"content_block_start","index":0,"content_block":{"type":"thinking"}}`)},
		{1200, stream(`{"type":"content_block_stop","index":0}`)},
		{1300, stream(`{"type":"content_block_start","index":1,"content_block":{"type":"tool_use"}}`)},
		{1500, stream(`{"type":"content_block_stop","index":1}`)},
		{1500, `{"type":"assistant","message":{"id":"m1","content":[{"type":"thinking"}]}}`},
		{1500, `{"type":"assistant","message":{"id":"m1","content":[{"type":"tool_use","id":"t1","name":"Bash"}]}}`},
		{1600, `{"type":"assistant","message":{"id":"m1","content":[{"type":"tool_use","id":"t2","name":"Read"}]}}`},
		{2500, `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"não"}]},"tool_result_meta":[{"id":"t1","input_changed":true}]}`},
		{3500, `{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t2","content":[{"type":"text","text":"12345"},{"type":"text","text":"67"}]}]}}`},
		{3500, `{"type":"system","subtype":"status","status":"requesting"}`},
		{3550, `{"type":"system","subtype":"api_retry"}`},
		{3600, stream(`{"type":"message_start","message":{"id":"m2","model":"a","usage":{}}}`)},
		{4000, stream(`{"type":"content_block_start","index":0,"content_block":{"type":"text"}}`)},
		{4100, stream(`{"type":"content_block_stop","index":0}`)},
		{4200, `{"type":"result","subtype":"success","result":"done","total_cost_usd":0.5,"modelUsage":{"a":{"inputTokens":1,"outputTokens":4,"cacheReadInputTokens":3,"cacheCreationInputTokens":9,"cacheCreationEphemeral1hInputTokens":2,"thinkingTokens":3}}}`},
	}
	got := Summarise(eventsOf(ClaudeCode, lines), 4300)
	want := Timeline{
		WallMS: 4300, FirstTextMS: &first, WaitingMS: 650, ThinkingMS: 1000, WritingMS: 300, ToolMS: 2000,
		Steps: 2, ToolCalls: 2, APIRetries: 1, ToolChars: 10, ShellChars: 3, RewrittenChars: 3,
	}
	if !reflect.DeepEqual(got.Timeline, want) {
		t.Errorf("timeline is %+v, want %+v", got.Timeline, want)
	}
	if tokens := (Tokens{Input: 1, CacheWrite5m: 7, CacheWrite1h: 2, CacheRead: 3, Output: 4, Thinking: 3}); got.Models["a"] != tokens {
		t.Errorf("tokens are %+v, want %+v", got.Models["a"], tokens)
	}
	if !got.Final.OK || got.Final.Reply != "done" || *got.Final.CostUSD != 0.5 {
		t.Errorf("final is %+v", got.Final)
	}
}

func TestASessionThatIsCutStillCountsItsTimeAndTokens(t *testing.T) {
	lines := []timedLine{
		{0, stream(`{"type":"message_start","message":{"id":"m1","model":"a","usage":{"input_tokens":5,"output_tokens":1,"cache_read_input_tokens":40,"cache_creation_input_tokens":8,"cache_creation":{"ephemeral_1h_input_tokens":3}}}}`)},
		{100, `{"type":"assistant","message":{"id":"m1","content":[{"type":"tool_use","id":"t1"}]}}`},
		{150, `{"type":"stream_event","api_message_id":"m1","event":{"type":"message_delta","usage":{"input_tokens":5,"output_tokens":9,"cache_read_input_tokens":40,"cache_creation_input_tokens":8,"output_tokens_details":{"thinking_tokens":6}}}}`},
		{200, stream(`{"type":"content_block_start","index":2,"content_block":{"type":"text"}}`)},
	}
	got := Summarise(eventsOf(ClaudeCode, lines), 1000)
	if got.ToolMS != 900 || got.WritingMS != 800 || got.Final != nil {
		t.Errorf("got %+v", got)
	}
	if want := (Tokens{Input: 5, CacheWrite5m: 5, CacheWrite1h: 3, CacheRead: 40, Output: 9, Thinking: 6}); got.Models["a"] != want {
		t.Errorf("tokens are %+v, want %+v", got.Models["a"], want)
	}
}

func TestTheWorkOfAHelperAgentIsNotMixedIntoTheMainOne(t *testing.T) {
	lines := []timedLine{
		{0, stream(`{"type":"content_block_start","index":0,"content_block":{"type":"text"}}`)},
		{10, `{"type":"stream_event","parent_tool_use_id":"t1","event":{"type":"content_block_start","index":0,"content_block":{"type":"thinking"}}}`},
		{50, `{"type":"stream_event","parent_tool_use_id":"t1","event":{"type":"content_block_stop","index":0}}`},
		{100, stream(`{"type":"content_block_stop","index":0}`)},
	}
	got := Summarise(eventsOf(ClaudeCode, lines), 100)
	if got.WritingMS != 100 || got.ThinkingMS != 40 {
		t.Errorf("got %+v", got.Timeline)
	}
}

func TestAnAPIErrorKeepsItsStatus(t *testing.T) {
	events := ClaudeCode([]byte(`{"type":"result","subtype":"success","is_error":true,"api_error_status":429,"result":"slow down"}`))
	if final := events[0].Final; final.OK || final.APIStatus != 429 {
		t.Errorf("final is %+v", final)
	}
}

func TestTheGenericFormatNeedsNoAdapterOfItsOwn(t *testing.T) {
	lines := []timedLine{
		{0, "not an event"},
		{100, `{"event":"step","id":"1"}`},
		{100, `{"event":"open","id":"b","block":"text"}`},
		{300, `{"event":"close","id":"b"}`},
		{400, `{"event":"call","id":"c"}`},
		{900, `{"event":"result","id":"c"}`},
		{950, `{"event":"end","final":{"ok":true,"reply":"hi","cost_usd":0.25,"models":{"m":{"input":7}}}}`},
	}
	got := Summarise(eventsOf(Generic, lines), 1000)
	if got.WritingMS != 200 || got.ToolMS != 500 || got.Steps != 1 || got.Final.Reply != "hi" || got.Models["m"].Input != 7 {
		t.Errorf("got %+v, final %+v", got, got.Final)
	}
}
