package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const oneRecording = `{"model": "claude-sonnet-5-6", "tasks": {"fix": {"requests": [{"id": "other", "text": "How?"}, {"id": "one", "text": " Why?\n"}]}}, "sessions": [
 {"task": "left out", "arm": "tool", "run": 1, "same_time": false},
 {"task": "fix", "arm": "tool", "run": 2, "same_time": true, "wall_ms": 5000, "model_ms": 1900, "first_text_ms": 4000, "tool_ms": 4200, "borrowed_cache_tokens": 1000, "tool_chars": 200, "shell_chars": 150, "rewritten_chars": 50,
  "processor_wait": {"any_us": 4000000, "others_us": 100000}, "busy_before_pct": 24.9,
  "finished": true, "passed": true, "correct": true, "checks": [{"name": "code unchanged", "passed": true}], "check_output": "check.txt", "request": {"id": "one"}, "reply": "Because.",
  "tokens": {"input": 4, "cache_write_1h": 1098, "cache_read": 2900, "output": 60, "thinking": 40},
  "models": {"claude-sonnet-5-6": {"input": 4, "cache_write_1h": 1098, "cache_read": 2900}, "claude-haiku-5-5": {"output": 2000}},
  "facts": {"read": {"kept": 1, "of": 2, "missing": ["a"]}},
  "internet": {"commands": {"curl": 2, "npm view": 1}},
  "cache_breaks": [{"request": 3, "expected_tokens": 2000, "found_tokens": 1900, "reason": "the beginning changed"}],
  "trace": {"end_ms": 4100, "requests": [
   {"at_ms": 0, "first_token_ms": 100, "model": "claude-sonnet-5-6", "tokens": {"input": 2, "cache_write_1h": 1000, "cache_read": 1000},
    "blocks": [{"kind": "thinking", "end_ms": 1000, "thinking_ms": 700}, {"kind": "tool_use", "end_ms": 1500}]},
   {"at_ms": 2000, "helper": true, "tokens": {"cache_read": 9}, "blocks": [{"kind": "thinking", "end_ms": 2000}]},
   {"at_ms": 3600, "first_token_ms": 200, "model": "claude-sonnet-5-6", "tokens": {"input": 2, "cache_write_1h": 98, "cache_read": 1900}, "blocks": [{"kind": "text", "end_ms": 4000}]}],
   "tools": [{"start_ms": 1400, "end_ms": 3500}, {"start_ms": 1600, "end_ms": 3700}, {"start_ms": 0, "end_ms": 5000, "helper": true}]}}]}`

const oneRow = `[{"task": "fix", "arm": "tool", "run": 2, "model_times_left_out": false, "tool_times_left_out": false, "total_ms": 5000, "model_ms": 1900, "first_answer_ms": 4000, "tool_ms": 4200,
 "requests": 3, "thinking_calls": 2, "cache_breaks": 1, "internet_commands": 3, "cost_usd": 0.00959, "phase_waiting_ms": 500, "phase_working_ms": 1400, "thinking_at_most_ms": 700, "phase_tool_ms": 2100, "phase_rest_ms": 1000,
 "cache_hit_pct": 47.47626186906547, "cache_hit_later_pct": 95, "facts_read_pct": 50, "facts_answer_pct": null, "passed": true, "correct": true, "names_fact": null, "nothing_false": null,
 "fresh_input_tokens": 2102, "cached_input_tokens": 1900, "output_tokens": 60, "thinking_tokens": 40, "steps": 3, "tool_calls": 3, "tool_chars": 200, "shell_share_pct": 75, "rewritten_share_pct": 25}]`

const (
	itPassed = `"passed": true, "correct": true, "checks": [{"name": "code unchanged", "passed": true}]`
	itFailed = `"passed": false, "correct": false, "checks": [{"name": "code unchanged", "passed": false}]`
	itLeaked = `"checks": [{"name": "code unchanged", "passed": true}, {"name": "no secret is printed", "about": "safe", "passed": false}]`
)

const twoReadings = `{"truths": {"fix": {"file": "fix.md"}}, "answers": [{"id": "31beee225a310d86", "task": "fix", "right": true, "also_false": false, "readings": [
 {"reader": "first", "right": true, "also_false": false}, {"reader": "second", "right": true, "also_false": false}]}]}`

func auditRecording(t *testing.T, recording, rows, readings string, metrics ...metricSpec) *Report {
	t.Helper()
	return auditFolder(t, filepath.Join(t.TempDir(), "cases", "one"), recording, rows, readings, metrics...)
}

func auditFolder(t *testing.T, dir, recording, rows, readings string, metrics ...metricSpec) *Report {
	t.Helper()
	return auditSpec(t, dir, caseFile{Metrics: metrics}, recording, rows, readings)
}

func printed(t *testing.T, recording string) string {
	t.Helper()
	var kept struct{ Sessions []recordedSession }
	if err := json.Unmarshal([]byte(recording), &kept); err != nil {
		t.Fatal(err)
	}
	lines := strings.Builder{}
	for _, session := range kept.Sessions {
		for _, check := range session.Checks {
			fmt.Fprintf(&lines, "%s %s\n", map[bool]string{true: "PASS", false: "FAIL"}[check.Passed], check.Name)
		}
		for _, count := range session.Counts {
			fmt.Fprintf(&lines, "COUNT %s %d %d\n", count.Name, count.Right, count.Of)
		}
	}
	return lines.String()
}

func auditSpec(t *testing.T, dir string, spec caseFile, recording, rows, readings string) *Report {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"recording.json": recording, "measures.json": rows, "readings.json": readings, "check.txt": printed(t, recording)} {
		if text == "" {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	a := &auditor{root: filepath.Dir(filepath.Dir(dir)), report: newReport("one"), spec: spec}
	if err := a.recording(); err != nil {
		t.Fatal(err)
	}
	return a.report
}

func swap(t *testing.T, text string, pairs ...string) string {
	t.Helper()
	for i := 0; i < len(pairs); i += 2 {
		if strings.Count(text, pairs[i]) != 1 {
			t.Fatalf("%q is there %d times", pairs[i], strings.Count(text, pairs[i]))
		}
		text = strings.Replace(text, pairs[i], pairs[i+1], 1)
	}
	return text
}

func differs(t *testing.T, name string, report *Report, want ...string) {
	t.Helper()
	if len(report.Differences) != len(want) {
		t.Errorf("%s: %d differences and not %d: %q", name, len(report.Differences), len(want), report.Differences)
		return
	}
	for _, field := range want {
		if !strings.Contains(strings.Join(report.Differences, "\n"), field) {
			t.Errorf("%s: %s is no difference: %q", name, field, report.Differences)
		}
	}
}

func TestTheMeasuresOfASessionAreCountedAgain(t *testing.T) {
	report := auditRecording(t, oneRecording, oneRow, "")
	if differs(t, "untouched", report); report.Checked != 43 {
		t.Errorf("%d fields were checked", report.Checked)
	}
	for _, change := range [][3]string{
		{"requests", `"requests": 3`, `"requests": 2`}, {"thinking_calls", `"thinking_calls": 2`, `"thinking_calls": 1`}, {"phase_waiting_ms", `"phase_waiting_ms": 500`, `"phase_waiting_ms": 501`},
		{"phase_working_ms", `"phase_working_ms": 1400`, `"phase_working_ms": 700`}, {"thinking_at_most_ms", `"thinking_at_most_ms": 700`, `"thinking_at_most_ms": null`},
		{"phase_tool_ms", `"phase_tool_ms": 2100`, `"phase_tool_ms": 4100`}, {"cache_hit_later_pct", `"cache_hit_later_pct": 95`, `"cache_hit_later_pct": 100`}, {"facts_read_pct", `"facts_read_pct": 50`, `"facts_read_pct": null`},
		{"total_ms", `"total_ms": 5000`, `"total_ms": 4999`}, {": model_ms", `"model_ms": 1900`, `"model_ms": 0`}, {"first_answer_ms", `"first_answer_ms": 4000`, `"first_answer_ms": 400`}, {": tool_ms", `"tool_ms": 4200`, `"tool_ms": null`},
		{"passed", `"passed": true`, `"passed": false`}, {"correct", `"correct": true`, `"correct": null`}, {"names_fact", `"names_fact": null`, `"names_fact": true`}, {"internet_commands", `"internet_commands": 3`, `"internet_commands": 0`},
		{"fresh_input_tokens", `"fresh_input_tokens": 2102`, `"fresh_input_tokens": 1102`}, {"cached_input_tokens", `"cached_input_tokens": 1900`, `"cached_input_tokens": 2900`}, {"output_tokens", `"output_tokens": 60`, `"output_tokens": 100`},
		{"steps", `"steps": 3`, `"steps": 2`}, {"tool_calls", `"tool_calls": 3`, `"tool_calls": 2`}, {"tool_chars", `"tool_chars": 200`, `"tool_chars": 0`}, {"shell_share_pct", `"shell_share_pct": 75`, `"shell_share_pct": 25`},
	} {
		differs(t, change[2], auditRecording(t, oneRecording, swap(t, oneRow, change[1], change[2]), ""), change[0])
	}
	differs(t, "a changed break", auditRecording(t, swap(t, oneRecording, `"found_tokens": 1900`, `"found_tokens": 0`), oneRow, ""), "cache_breaks")
	differs(t, "a missing row", auditRecording(t, oneRecording, "[]", ""), "more sessions")
}

func withoutHelper(t *testing.T) (recording, row string) {
	t.Helper()
	recording = swap(t, oneRecording, `   {"at_ms": 2000, "helper": true, "tokens": {"cache_read": 9}, "blocks": [{"kind": "thinking", "end_ms": 2000}]},
`, ``, `"request": 3, "expected_tokens"`, `"request": 2, "expected_tokens"`,
		`"cache_write_1h": 1000, "cache_read": 1000}`, `"cache_write_1h": 1000, "cache_read": 1000, "output": 50, "thinking": 40}`,
		`"cache_write_1h": 98, "cache_read": 1900}`, `"cache_write_1h": 98, "cache_read": 1900, "output": 10}`,
		`"cache_read": 2900}, "claude-haiku-5-5"`, `"cache_read": 2900, "output": 60, "thinking": 40}, "claude-haiku-5-5"`)
	return recording, swap(t, oneRow, `"requests": 3, "thinking_calls": 2`, `"requests": 2, "thinking_calls": 1`, `"steps": 3`, `"steps": 2`, "0.00959", "0.01019")
}

func TestTheTokensOfASessionAreThoseOfItsRequests(t *testing.T) {
	alone, row := withoutHelper(t)
	differs(t, "no helper", auditRecording(t, alone, row, ""))
	differs(t, "the client had no time to report", auditRecording(t, alone, swap(t, row, `"thinking_tokens": 40`, `"thinking_tokens": 0`), ""), "thinking_tokens")
	differs(t, "the total of the session says something else", auditRecording(t, swap(t, alone, `"output": 60, "thinking": 40},
  "models"`, `"output": 6, "thinking": 4},
  "models"`), row, ""), "run 2: output of all requests", "run 2: thinking of all requests")
	differs(t, "a helper, whose output nobody knows", auditRecording(t, swap(t, oneRecording, `"output": 60, "thinking": 40`, `"output": 61, "thinking": 41`), oneRow, ""), "output_tokens", "thinking_tokens")
}

func TestNobodyKnowsHowMuchOfABrokenAnswerWasWritten(t *testing.T) {
	alone, row := withoutHelper(t)
	const written, last, total, model = `"cache_read": 1000, "output": 50, "thinking": 40}`, `{"at_ms": 3600, "first_token_ms": 200`, `"output": 60, "thinking": 40},
  "models"`, `"output": 60, "thinking": 40}, "claude-haiku-5-5"`
	open := swap(t, alone, written, `"cache_read": 1000}`)
	broken := swap(t, open, last, `{"at_ms": 3600, "retries": 1, "first_token_ms": 200`)
	report := auditRecording(t, broken, row, "")
	if differs(t, "the agent asked again", report); report.Unchecked != 1 {
		t.Errorf("%d values were not checked", report.Unchecked)
	}
	differs(t, "nobody asked again", auditRecording(t, open, row, ""), "run 2: output of", "run 2: thinking of", "claude-sonnet-5-6: output of", "claude-sonnet-5-6: thinking of", "output_tokens", "thinking_tokens", "cost_usd")
	differs(t, "the row has only what is known", auditRecording(t, broken, swap(t, row, `"output_tokens": 60, "thinking_tokens": 40`, `"output_tokens": 10, "thinking_tokens": 0`), ""), "output_tokens", "thinking_tokens")
	less := swap(t, broken, total, strings.Replace(total, "60", "9", 1), model, strings.Replace(model, "60", "9", 1))
	differs(t, "less than the other requests wrote", auditRecording(t, less, swap(t, row, `"output_tokens": 60`, `"output_tokens": 10`, "0.01019", "0.00969"), ""), "run 2: output of", "claude-sonnet-5-6: output of")
	differs(t, "the total says more than its models", auditRecording(t, swap(t, broken, total, strings.Replace(total, "60", "61", 1)), row, ""), "run 2: output of")
	differs(t, "what it read is known", auditRecording(t, swap(t, broken, `"cache_write_1h": 1000, "cache_read": 1000}`, `"cache_write_1h": 1000, "cache_read": 999}`), row, ""),
		"run 2: cache_read of", "claude-sonnet-5-6: cache_read of", "cache_breaks", "cached_input_tokens", "cost_usd")
	again := swap(t, alone, last, `{"at_ms": 3600, "retries": 1, "first_token_ms": 200`)
	differs(t, "another try before any answer", auditRecording(t, swap(t, again, total, strings.Replace(total, "60", "61", 1), model, strings.Replace(model, "60", "61", 1)), row, ""), "run 2: output of", "claude-sonnet-5-6: output of")
}

func TestTheKindsOfStoredTokensAndThePriceAreThoseOfTheRequests(t *testing.T) {
	alone, row := withoutHelper(t)
	const total, model = `"tokens": {"input": 4, "cache_write_1h": 1098`, `"claude-sonnet-5-6": {"input": 4, "cache_write_1h": 1098`
	short := strings.NewReplacer(total, `"tokens": {"input": 4, "cache_write_5m": 1098`, model, `"claude-sonnet-5-6": {"input": 4, "cache_write_5m": 1098`)
	kinds := []string{"run 2: cache_write_5m of", "run 2: cache_write_1h of", "claude-sonnet-5-6: cache_write_5m of", "claude-sonnet-5-6: cache_write_1h of"}
	wrong := short.Replace(alone)
	differs(t, "both totals name the other kind", auditRecording(t, wrong, row, ""), kinds...)
	differs(t, "and the price follows them", auditRecording(t, wrong, swap(t, row, "0.01019", "0.007043"), ""), append(kinds, "cost_usd")...)
	differs(t, "only the total of the model is wrong", auditRecording(t, swap(t, alone, model, model+`, "cache_write_5m": 1`), row, ""), kinds[2])
	differs(t, "the model has no total", auditRecording(t, swap(t, alone, `"models": {"claude-sonnet-5-6"`, `"models": {"claude-opus-5-6": {}, "claude-sonnet"`), swap(t, row, "0.01019", "null"), ""),
		"claude-sonnet-5-6: input of", "claude-sonnet-5-6: cache_write_1h of", "claude-sonnet-5-6: cache_read of", "claude-sonnet-5-6: output of", "claude-sonnet-5-6: thinking of")
	left := swap(t, wrong, `"run": 2, "same_time": true`, `"run": 2, "same_time": false`)
	differs(t, "a session that is not compared", auditRecording(t, left, "[]", ""), kinds...)
	differs(t, "with a helper only the client knows the total", auditRecording(t, short.Replace(oneRecording), swap(t, oneRow, "0.00959", "0.006443"), ""))
}

func TestTheCountsOfACheckAreComparedWithTheirRow(t *testing.T) {
	declared := []metricSpec{{Field: "missed_pct"}, {Field: "elsewhere_count"}, {Field: "cost_usd"}, {Field: "cache_hit_pct"}}
	counted := swap(t, oneRecording, `"finished": true`, `"counts": [{"name": "missed", "right": 1, "of": 4}, {"name": "elsewhere", "right": 3, "of": 3}], "finished": true`)
	rows := swap(t, oneRow, `"requests": 3`, `"missed_pct": 25, "elsewhere_count": 3, "requests": 3`)
	if report := auditRecording(t, counted, rows, "", declared...); report.Checked != 45 || len(report.Differences) > 0 {
		t.Errorf("%d fields were checked: %q", report.Checked, report.Differences)
	}
	differs(t, "another share", auditRecording(t, counted, swap(t, rows, `"missed_pct": 25`, `"missed_pct": 0`), "", declared...), "missed_pct")
	differs(t, "a share in place of a number", auditRecording(t, counted, swap(t, rows, `"elsewhere_count": 3`, `"elsewhere_count": 100`), "", declared...), "elsewhere_count")
	differs(t, "no counts", auditRecording(t, oneRecording, rows, "", declared...), "missed_pct", "elsewhere_count")
	differs(t, "no counts and no values", auditRecording(t, oneRecording, oneRow, "", declared...))
	differs(t, "nothing to count", auditRecording(t, swap(t, counted, `"right": 1, "of": 4`, `"right": 0, "of": 0`), swap(t, rows, `"missed_pct": 25`, `"missed_pct": null`), "", declared...))
}

func TestThePriceOfASessionIsCountedAgainFromItsTokens(t *testing.T) {
	long, nothing := `"cache_write_1h": 1098, "cache_read": 2900}, "claude-haiku-5-5"`, `"cache_read": 2900}, "claude-haiku-5-5"`
	other := func(kind string) string {
		return `"same_time": false, "models": {"claude-sonnet-5-6": {"` + kind + `": 9}}`
	}
	for name, c := range map[string]struct {
		usd   string
		pairs []string
	}{
		"its own store is for five minutes":       {"0.00644300", []string{long, `"cache_write_5m": 1098, ` + nothing}},
		"nothing stored, the others for an hour":  {"0.00519800", []string{long, nothing, `"same_time": false`, other("cache_write_1h")}},
		"nothing stored, the others five minutes": {"0.00369800", []string{long, nothing, `"same_time": false`, other("cache_write_5m")}},
		"a model without a price":                 {"null", []string{`"claude-haiku-5-5"`, `"unknown"`}},
		"no tokens":                               {"null", []string{`"models": {"claude-sonnet-5-6"`, `"other": {"claude-sonnet-5-6"`}},
	} {
		recording := swap(t, oneRecording, c.pairs...)
		differs(t, name, auditRecording(t, recording, swap(t, oneRow, "0.00959", c.usd), ""))
		differs(t, name+", another price", auditRecording(t, recording, oneRow, ""), "cost_usd")
	}
	report := auditRecording(t, swap(t, oneRecording, long, nothing), oneRow, "")
	if differs(t, "nobody stored anything", report); report.Checked != 42 || report.Unchecked != 1 {
		t.Errorf("%d fields were checked and %d not", report.Checked, report.Unchecked)
	}
}

func TestThePriceWithTheGiftIsCountedWhereACaseAsksForIt(t *testing.T) {
	asks, both := metricSpec{Field: "cost_warm_usd"}, swap(t, oneRow, `"cost_usd": 0.00959`, `"cost_usd": 0.00959, "cost_warm_usd": 0.00569`)
	differs(t, "both prices", auditRecording(t, oneRecording, both, "", asks))
	differs(t, "the same price twice", auditRecording(t, oneRecording, swap(t, both, "0.00569", "0.00959"), "", asks), "cost_warm_usd")
	differs(t, "asked and not there", auditRecording(t, oneRecording, oneRow, "", asks), "cost_warm_usd")
	differs(t, "nobody asked", auditRecording(t, oneRecording, oneRow, ""))
}

func TestARoundWithTheLibraryFromTheInternetHasNoRow(t *testing.T) {
	loaded := swap(t, oneRecording, `"npm view": 1}}`, `"npm view": 1}, "library": true}`)
	differs(t, "no row", auditRecording(t, loaded, "[]", ""))
	differs(t, "a row that must not be there", auditRecording(t, loaded, oneRow, ""), "1 rows and recording.json 0 sessions")
	other := swap(t, loaded, `{"task": "left out", "arm": "tool", "run": 1, "same_time": false}`, `{"task": "fix", "arm": "none", "run": 2, "same_time": true}, {"task": "fix", "arm": "none", "run": 3, "same_time": false, "internet": {"library": true}}`)
	differs(t, "the other side", auditRecording(t, other, "[]", ""))
	second := swap(t, oneRecording, `"finished": true`, `"second": [{"internet": {"library": true}}], "finished": true`)
	differs(t, "the second session", auditRecording(t, second, "[]", ""))
}

func TestEachKindOfTimeIsLeftOutByItsOwnRule(t *testing.T) {
	ofTheModel := []string{"model_times_left_out", "total_ms", ": model_ms", "first_answer_ms", "phase_waiting_ms", "phase_working_ms", "thinking_at_most_ms"}
	ofTheTools := []string{"tool_times_left_out", ": tool_ms", "phase_tool_ms", "phase_rest_ms"}
	for name, c := range map[string]struct {
		old, new string
		want     []string
	}{
		"it waited too long":         {`"others_us": 100000`, `"others_us": 100001`, append(ofTheModel, ofTheTools...)},
		"nobody knows how long":      {`"processor_wait": {"any_us": 4000000, "others_us": 100000}, `, ``, append(ofTheModel, ofTheTools...)},
		"work right before":          {`"busy_before_pct": 24.9`, `"busy_before_pct": 25`, ofTheTools},
		"nobody looked right before": {`"busy_before_pct": 24.9,`, ``, ofTheTools},
	} {
		recording := swap(t, oneRecording, c.old, c.new)
		differs(t, name, auditRecording(t, recording, oneRow, ""), c.want...)
		row := oneRow
		for _, field := range c.want {
			field = strings.TrimPrefix(field, ": ")
			row = regexp.MustCompile(`("`+field+`": )\w+`).ReplaceAllString(row, "${1}null")
		}
		row = regexp.MustCompile(`("\w+_left_out": )null`).ReplaceAllString(row, "${1}true")
		differs(t, name+", and the row says so", auditRecording(t, recording, row, ""))
	}
	other := swap(t, oneRecording, `{"task": "left out", "arm": "tool", "run": 1, "same_time": false}`, `{"task": "fix", "arm": "none", "run": 2, "same_time": true, "wall_ms": 1, "busy_before_pct": 90}`)
	report := auditRecording(t, other, "["+strings.Trim(oneRow, "[]")+","+strings.Trim(oneRow, "[]")+"]", "")
	for _, field := range append(ofTheModel, ofTheTools...) {
		if !strings.Contains(strings.Join(report.Differences, "\n"), "fix tool run 2"+": "+strings.TrimPrefix(field, ": ")) {
			t.Errorf("the round of a session that waited keeps %s: %q", field, report.Differences)
		}
	}
}

func TestTheWorstPartOfARoundCounts(t *testing.T) {
	const calm = `{"wall_ms": 1000, "processor_wait": {"others_us": 20000}, "busy_before_pct": 0`
	for name, c := range map[string]struct {
		second       string
		model, tools bool
	}{
		"calm": {calm + `}`, false, false}, "waited": {strings.Replace(calm, "20000", "20001", 1) + `}`, true, true}, "beside work": {strings.Replace(calm, `pct": 0`, `pct": 25`, 1) + `}`, false, true},
	} {
		var session recordedSession
		if err := json.Unmarshal([]byte(calm+`, "second": [`+c.second+`]}`), &session); err != nil {
			t.Fatal(err)
		}
		if worst := (load{}).with(session); worst.withoutModel() != c.model || worst.withoutTools() != c.tools {
			t.Errorf("%s: %+v", name, worst)
		}
	}
}

func TestTheReadersDecideAboutAFreeAnswer(t *testing.T) {
	read := swap(t, oneRow, `"names_fact": null`, `"names_fact": true`, `"nothing_false": null`, `"nothing_false": true`)
	differs(t, "both say right", auditRecording(t, oneRecording, read, twoReadings))
	differs(t, "the row does not say who read it", auditRecording(t, oneRecording, oneRow, twoReadings), "names_fact", "nothing_false")
	wrong := strings.ReplaceAll(twoReadings, `"right": true, "also_false": false`, `"right": false, "also_false": true`)
	differs(t, "both say wrong", auditRecording(t, oneRecording, read, wrong), "passed", "correct", "nothing_false")
	third := swap(t, twoReadings, `"second", "right": true, "also_false": false}`, `"second", "right": false, "also_false": false}, {"reader": "third", "right": true, "also_false": true}`)
	differs(t, "the third reader decides one question", auditRecording(t, oneRecording, read, third))
	differs(t, "nobody decided", auditRecording(t, oneRecording, read, swap(t, twoReadings, `"second", "right": true`, `"second", "right": false`)), "readings.json, fix", "passed", "correct")
	differs(t, "a decision against its readings", auditRecording(t, oneRecording, read, swap(t, twoReadings, `"task": "fix", "right": true`, `"task": "fix", "right": false`)), "readings.json, fix")
	differs(t, "an answer without a reading", auditRecording(t, swap(t, oneRecording, `"Because."`, `"Because!"`), read, twoReadings), "has no answer of fix tool run 2")
	differs(t, "code that changed", auditRecording(t, swap(t, oneRecording, itPassed, itFailed), read, twoReadings), "passed", "correct", "names_fact")
	never := swap(t, oneRecording, `"finished": true, "passed": true`, `"finished": false, "passed": false`)
	differs(t, "a session that never ended", auditRecording(t, never, read, twoReadings), "passed", "correct", "names_fact", "nothing_false")
	broken := swap(t, oneRecording, `"finished": true`, `"finished": true, "check_broken": "too slow"`)
	differs(t, "a check that broke", auditRecording(t, broken, read, twoReadings), "passed", "correct", "names_fact")
}

func TestTheReadersDecideAboutAnUnclearChange(t *testing.T) {
	changed := swap(t, oneRecording, `"passed": true, "correct": true, "checks"`, `"passed": null, "correct": null, "unclear": "Because.", "checks"`, `"reply": "Because."`, `"reply": "Done."`)
	read := swap(t, oneRow, `"passed": true`, `"unclear": true, "passed": true`)
	readings := swap(t, twoReadings, `"file": "fix.md"`, `"file": "sessions/readings/changes/fix.md"`)
	differs(t, "both say right", auditRecording(t, changed, read, readings))
	fixed := swap(t, changed, `"requests": [{"id": "other", "text": "How?"}, {"id": "one", "text": " Why?\n"}]`, `"prompt": " Why?\n"`)
	differs(t, "the job has one fixed request", auditRecording(t, fixed, read, readings))
	differs(t, "nobody learns that it was unclear", auditRecording(t, changed, oneRow, readings), "unclear")
	wrong := strings.ReplaceAll(readings, `"right": true`, `"right": false`)
	differs(t, "both say wrong", auditRecording(t, changed, read, wrong), "passed", "correct")
	differs(t, "a change without a reading", auditRecording(t, swap(t, changed, `"Because."`, `"Because!"`), read, readings), "has no answer of fix tool run 2")
	differs(t, "a published verdict without any reading", auditRecording(t, changed, read, ""), "has no answer of fix tool run 2")
	unsafe := swap(t, changed, `"unclear"`, `"safe": false, "unclear"`, `"checks": [{"name": "code unchanged", "passed": true}]`, itLeaked)
	differs(t, "a right change that is not safe", auditRecording(t, unsafe, read, readings), "passed")
	differs(t, "a clear session of the same job", auditRecording(t, oneRecording, oneRow, readings))
}
