package audit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	idle byte = iota
	inTools
	waiting
	reasoning
	writing
)

var ownShares = []string{"cache_hit_pct", "cache_hit_later_pct", "facts_read_pct", "facts_answer_pct", "shell_share_pct", "rewritten_share_pct"}

const (
	mostWaited = 2.0
	mostBefore = 25.0
)

type recordedTokens struct {
	Input  int `json:"input"`
	Short  int `json:"cache_write_5m"`
	Long   int `json:"cache_write_1h"`
	Cached int `json:"cache_read"`
	Output int `json:"output"`
	Reason int `json:"thinking"`
}

func (t recordedTokens) read() int { return t.Input + t.Short + t.Long + t.Cached }

func (t *recordedTokens) add(o recordedTokens) {
	t.Input, t.Short, t.Long = t.Input+o.Input, t.Short+o.Short, t.Long+o.Long
	t.Cached, t.Output, t.Reason = t.Cached+o.Cached, t.Output+o.Output, t.Reason+o.Reason
}

type recordedSession struct {
	Task     string `json:"task"`
	Arm      string `json:"arm"`
	Run      int    `json:"run"`
	SameTime bool   `json:"same_time"`
	WallMS   int    `json:"wall_ms"`
	ModelMS  *int   `json:"model_ms"`
	FirstMS  *int   `json:"first_text_ms"`
	ToolMS   int    `json:"tool_ms"`
	Steps    int    `json:"steps"`
	Calls    int    `json:"tool_calls"`
	Chars    int    `json:"tool_chars"`
	Shell    int    `json:"shell_chars"`
	Changed  int    `json:"rewritten_chars"`
	Started  bool   `json:"started"`
	Program  struct {
		All  int `json:"all"`
		Used int `json:"used"`
	} `json:"program_calls"`
	Attempt int `json:"attempt"`
	Wait    *struct {
		OthersUS int `json:"others_us"`
	} `json:"processor_wait"`
	Before   *float64        `json:"busy_before_pct"`
	Finished bool            `json:"finished"`
	Passed   *bool           `json:"passed"`
	Correct  *bool           `json:"correct"`
	Safe     *bool           `json:"safe"`
	Unclear  string          `json:"unclear"`
	Twofold  bool            `json:"not_judged"`
	ReadAs   string          `json:"read_as"`
	Same     bool            `json:"changed_nothing"`
	Withheld string          `json:"work_withheld"`
	Broken   string          `json:"check_broken"`
	Checks   []recordedCheck `json:"checks"`
	Output   string          `json:"check_output"`
	Reply    string          `json:"reply"`
	Request  struct {
		ID string `json:"id"`
	} `json:"request"`
	Borrowed int                       `json:"borrowed_cache_tokens"`
	Tokens   recordedTokens            `json:"tokens"`
	Models   map[string]recordedTokens `json:"models"`
	Trace    *recordedTrace            `json:"trace"`
	Breaks   []recordedBreak           `json:"cache_breaks"`
	Internet struct {
		Commands map[string]int `json:"commands"`
		Library  bool           `json:"library"`
	} `json:"internet"`
	Counts []recordedCount   `json:"counts"`
	Facts  map[string]any    `json:"facts"`
	Second []recordedSession `json:"second"`
}

type recordedTrace struct {
	EndMS    int               `json:"end_ms"`
	Requests []recordedRequest `json:"requests"`
	Tools    []struct {
		StartMS int  `json:"start_ms"`
		EndMS   int  `json:"end_ms"`
		Helper  bool `json:"helper"`
	} `json:"tools"`
}

type recordedRequest struct {
	AtMS       int            `json:"at_ms"`
	RetryMS    int            `json:"retry_ms"`
	Retries    int            `json:"retries"`
	FirstToken *int           `json:"first_token_ms"`
	Helper     bool           `json:"helper"`
	Model      string         `json:"model"`
	Tokens     recordedTokens `json:"tokens"`
	Blocks     []struct {
		Kind       string `json:"kind"`
		EndMS      int    `json:"end_ms"`
		ThinkingMS *int   `json:"thinking_ms"`
	} `json:"blocks"`
}

type recordedBreak struct {
	Request  int    `json:"request"`
	Expected int    `json:"expected_tokens"`
	Found    int    `json:"found_tokens"`
	Reason   string `json:"reason"`
}

type derived struct {
	requests, thinking, breaks int
	later, laterRead           int
	spent                      [5]int
}

func (a *auditor) recording() error {
	dir := filepath.Join(a.root, "cases", a.report.Case)
	raw, err := os.ReadFile(filepath.Join(dir, "recording.json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var kept struct {
		Model    string            `json:"model"`
		Sessions []recordedSession `json:"sessions"`
		Tasks    askedTexts        `json:"tasks"`
	}
	if err := json.Unmarshal(raw, &kept); err != nil {
		return fmt.Errorf("%s: recording.json: %w", dir, err)
	}
	flat, err := os.ReadFile(filepath.Join(dir, "measures.json"))
	if err != nil {
		return err
	}
	var rows []map[string]any
	decoder := json.NewDecoder(bytes.NewReader(flat))
	if err := decoder.Decode(&rows); err != nil {
		return fmt.Errorf("%s: measures.json: %w", dir, err)
	}
	a.kept = keptRecording{kept.Sessions, kept.Tasks, rows}
	readers, err := a.readReaders(dir)
	if err != nil {
		return err
	}
	if err := a.namesOfChanges(dir, kept.Sessions, readers, kept.Tasks); err != nil {
		return err
	}
	a.outputsOfChecks(dir, kept.Sessions)
	a.totalsOfRequests(kept.Sessions)
	worst, loaded := map[string]load{}, map[string]bool{}
	for _, session := range kept.Sessions {
		if session.SameTime {
			worst[session.round()] = worst[session.round()].with(session)
			loaded[session.round()] = loaded[session.round()] || slices.ContainsFunc(session.parts(), func(one recordedSession) bool { return one.Internet.Library })
		}
	}
	next, usual, compared := 0, storedIn(kept.Sessions, kept.Model), []recordedSession(nil)
	for _, session := range kept.Sessions {
		if !session.SameTime || loaded[session.round()] {
			continue
		}
		if next == len(rows) {
			a.report.differ("measures.json has %d rows and recording.json more sessions", len(rows))
			return nil
		}
		a.sessionMeasures(session, rows[next], worst[session.round()])
		a.sessionCounts(session, rows[next])
		a.sessionTokens(session, rows[next])
		if usd, warm, known := session.dollars(kept.Model, usual); known {
			a.sessionCheck(session, rows[next])("cost_usd", usd)
			if a.spec.reads("cost_warm_usd") {
				a.sessionCheck(session, rows[next])("cost_warm_usd", warm)
			}
		} else {
			a.report.unchecked("a session began with text of the cache, in a recording that stored none, so its price is not known")
		}
		a.sessionResult(session, rows[next], readers, kept.Tasks)
		next, compared = next+1, append(compared, session)
	}
	a.runsWithTool(compared)
	if next < len(rows) {
		a.report.differ("measures.json has %d rows and recording.json %d sessions", len(rows), next)
	}
	return nil
}

type load struct{ waited, before float64 }

func (l load) with(session recordedSession) load {
	for _, one := range session.parts() {
		waited, before := 100.0, 100.0
		if one.Wait != nil {
			waited = float64(one.Wait.OthersUS) / float64(max(1, one.WallMS)) / 10
		}
		if one.Before != nil {
			before = *one.Before
		}
		l.waited, l.before = max(l.waited, waited), max(l.before, before)
	}
	return l
}

func (l load) withoutModel() bool { return l.waited > mostWaited }

func (l load) withoutTools() bool { return l.waited > mostWaited || l.before >= mostBefore }

func (a *auditor) sessionMeasures(session recordedSession, row map[string]any, worst load) {
	check := a.sessionCheck(session, row)
	check("task", session.Task)
	check("arm", session.Arm)
	check("run", float64(session.Run))
	check("model_times_left_out", worst.withoutModel())
	check("tool_times_left_out", worst.withoutTools())
	model := map[string]any{"total_ms": 0.0, "model_ms": 0.0, "first_answer_ms": number(session.FirstMS), "phase_waiting_ms": nil, "phase_working_ms": nil, "thinking_at_most_ms": nil}
	tools := map[string]any{"tool_ms": 0.0, "phase_tool_ms": nil, "phase_rest_ms": nil}
	rest := map[string]any{"requests": nil, "thinking_calls": nil, "cache_breaks": nil, "cache_hit_pct": nil, "cache_hit_later_pct": nil, "internet_commands": nil}
	gift, read, cached, asked := 0, 0, 0, 0
	for _, one := range session.parts() {
		model["total_ms"], model["model_ms"] = plus(model["total_ms"], number(&one.WallMS)), plus(model["model_ms"], number(one.ModelMS))
		tools["tool_ms"] = plus(tools["tool_ms"], number(&one.ToolMS))
		gift, read, cached = gift+one.Borrowed, read+one.Tokens.read(), cached+one.Tokens.Cached
		for _, times := range one.Internet.Commands {
			asked += times
		}
	}
	if all, ok := a.derive(session, session.place()); ok {
		model["phase_waiting_ms"], model["phase_working_ms"], model["thinking_at_most_ms"] = float64(all.spent[waiting]), float64(all.spent[reasoning]+all.spent[writing]), float64(all.spent[reasoning])
		tools["phase_tool_ms"], tools["phase_rest_ms"] = float64(all.spent[inTools]), float64(all.spent[idle])
		rest["requests"], rest["thinking_calls"], rest["cache_breaks"] = float64(all.requests), float64(all.thinking), float64(all.breaks)
		rest["cache_hit_pct"], rest["cache_hit_later_pct"], rest["internet_commands"] = part(cached-gift, read), part(all.later, all.laterRead), float64(asked)
	}
	for _, group := range []struct {
		fields  map[string]any
		leftOut bool
	}{{model, worst.withoutModel()}, {tools, worst.withoutTools()}, {rest, false}} {
		for field, value := range group.fields {
			if group.leftOut {
				value = nil
			}
			check(field, value)
		}
	}
	for field, name := range map[string]string{"facts_read_pct": "read", "facts_answer_pct": "answer"} {
		list, ok := session.Facts[name].(map[string]any)
		if !ok {
			check(field, nil)
			continue
		}
		of, _ := list["of"].(float64)
		missing, _ := list["missing"].([]any)
		check(field, part(int(of)-len(missing), int(of)))
	}
}

func (a *auditor) sessionTokens(session recordedSession, row map[string]any) {
	var all recordedTokens
	gift, steps, calls := 0, 0, 0
	for _, one := range session.parts() {
		used := one.Tokens
		if one.Trace != nil {
			one.Steps, one.Calls = len(one.Trace.Requests), len(one.Trace.Tools)
		}
		if counted := one.requested(); counted != nil {
			used = recordedTokens{}
			for _, tokens := range counted {
				used.add(tokens)
			}
		}
		all.add(used)
		gift, steps, calls = gift+one.Borrowed, steps+one.Steps, calls+one.Calls
	}
	check := a.sessionCheck(session, row)
	for field, value := range map[string]int{
		"fresh_input_tokens": all.read() - all.Cached + gift, "cached_input_tokens": all.Cached - gift, "output_tokens": all.Output, "thinking_tokens": all.Reason,
		"steps": steps, "tool_calls": calls, "tool_chars": session.Chars,
	} {
		check(field, float64(value))
	}
	check("shell_share_pct", part(session.Shell, session.Chars))
	check("rewritten_share_pct", part(session.Changed, session.Chars))
}

func (a *auditor) sessionCounts(session recordedSession, row map[string]any) {
	check := a.sessionCheck(session, row)
	for _, metric := range a.spec.Metrics {
		name, plain := strings.CutSuffix(metric.Field, "_count")
		share, percent := strings.CutSuffix(metric.Field, "_pct")
		if !plain && (!percent || slices.Contains(ownShares, metric.Field)) {
			continue
		}
		if percent {
			name = share
		}
		var value any
		for _, one := range session.Counts {
			switch {
			case one.Name != name:
			case plain:
				value = float64(one.Right)
			default:
				value = part(one.Right, one.Of)
			}
		}
		check(metric.Field, value)
	}
}

func (a *auditor) sessionCheck(session recordedSession, row map[string]any) func(field string, value any) {
	return func(field string, value any) {
		a.report.verify(sameMeasure(row[field], value), "measures.json, "+session.place()+": "+field, fmt.Sprint(row[field]), fmt.Sprint(value))
	}
}

func (s recordedSession) place() string { return fmt.Sprintf("%s %s run %d", s.Task, s.Arm, s.Run) }

func (s recordedSession) round() string { return fmt.Sprint(s.Task, "/", s.Run, "/", s.Attempt) }

func (s recordedSession) parts() []recordedSession { return append([]recordedSession{s}, s.Second...) }

func number(n *int) any {
	if n == nil {
		return nil
	}
	return float64(*n)
}

func plus(a, b any) any {
	one, first := a.(float64)
	two, second := b.(float64)
	if !first || !second {
		return nil
	}
	return one + two
}

func part(some, all int) any {
	if all == 0 {
		return nil
	}
	return float64(some) / float64(all) * 100
}

func sameMeasure(published, recounted any) bool {
	one, first := published.(float64)
	two, second := recounted.(float64)
	if first && second {
		return math.Abs(one-two) <= 1e-9*max(1, math.Abs(two))
	}
	return published == recounted
}

func (a *auditor) derive(session recordedSession, where string) (all derived, ok bool) {
	for _, one := range session.parts() {
		if one.Trace == nil {
			return derived{}, false
		}
		for phase, ms := range one.Trace.paint(one.WallMS) {
			all.spent[phase] += ms
		}
		var before *recordedRequest
		breaks := []recordedBreak{}
		for i := range one.Trace.Requests {
			now := &one.Trace.Requests[i]
			all.requests++
			for _, block := range now.Blocks {
				if block.Kind == "thinking" {
					all.thinking++
					break
				}
			}
			if now.Helper {
				continue
			}
			answered := len(now.Blocks) > 0 || now.FirstToken != nil
			if before != nil {
				if whole := before.Tokens.read() - before.Tokens.Input; answered && now.Tokens.Cached < whole {
					breaks = append(breaks, recordedBreak{Request: i + 1, Expected: whole, Found: now.Tokens.Cached})
				}
			}
			if i > 0 && slices.ContainsFunc(one.Trace.Requests[:i], func(r recordedRequest) bool { return !r.Helper }) {
				all.later += now.Tokens.Cached
				all.laterRead += now.Tokens.read()
			}
			if answered {
				before = now
			}
		}
		published := slices.Clone(one.Breaks)
		for i := range published {
			published[i].Reason = ""
		}
		a.report.verify(slices.Equal(published, breaks), "measures.json, "+where+": cache_breaks", fmt.Sprint(published), fmt.Sprint(breaks))
		all.breaks += len(breaks)
	}
	return all, true
}

func (t *recordedTrace) paint(wall int) [5]int {
	line := make([]byte, max(0, wall))
	last := min(wall, t.EndMS)
	fill := func(from, to int, with byte) {
		for ms := max(0, from); ms < min(to, last); ms++ {
			line[ms] = with
		}
	}
	for _, tool := range t.Tools {
		if !tool.Helper {
			fill(tool.StartMS, tool.EndMS, inTools)
		}
	}
	own := slices.DeleteFunc(slices.Clone(t.Requests), func(r recordedRequest) bool { return r.Helper })
	for i, request := range own {
		if len(request.Blocks) == 0 {
			until := t.EndMS
			if i+1 < len(own) {
				until = own[i+1].AtMS
			}
			fill(request.AtMS, until, waiting)
			continue
		}
		from := request.AtMS
		first := request.Blocks[0]
		fill(request.AtMS, first.EndMS, writing)
		switch {
		case first.Kind == "thinking" && first.ThinkingMS != nil:
			from = max(from, first.EndMS-*first.ThinkingMS)
		case request.FirstToken != nil:
			from = max(from, min(first.EndMS, max(request.AtMS, request.RetryMS)+*request.FirstToken))
		default:
			from = first.EndMS
		}
		fill(request.AtMS, from, waiting)
		for _, block := range request.Blocks {
			fill(from, block.EndMS, writing)
			if block.Kind == "thinking" {
				begin := from
				if block.ThinkingMS != nil {
					begin = max(from, block.EndMS-*block.ThinkingMS)
				}
				fill(begin, block.EndMS, reasoning)
			}
			from = max(from, block.EndMS)
		}
	}
	var out [5]int
	for _, phase := range line {
		out[phase]++
	}
	return out
}
