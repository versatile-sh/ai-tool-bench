package session

import "slices"

// Measures is one comparable session with those that followed it, as a flat row. CostUSD is the price without a gift of
// another session, and Passed and Correct are null when the hidden check did not finish, has not run yet or was unclear.
type Measures struct {
	Task         string `json:"task"`
	Library      string `json:"library"`
	Group        string `json:"group"`
	Arm          string `json:"arm"`
	Run          int    `json:"run"`
	Request      string `json:"request,omitempty"`
	RequestStyle string `json:"request_style,omitempty"`
	Passed       *bool  `json:"passed"`
	Correct      *bool  `json:"correct"`
	Safe         *bool  `json:"safe"`
	// NamesFact is what the check said about a free answer, once readers decide whether it is right. NothingFalse is null
	// without readers; it means that they found no other false statement beside the answer.
	NamesFact    *bool `json:"names_fact"`
	NothingFalse *bool `json:"nothing_false"`
	// PassesCheck is what the check alone said about a change, once Passed and Correct also need the word of the readers.
	PassesCheck *bool `json:"passes_check,omitempty"`
	// PassedAnyVersion is Passed without the rule about the version of the language that the library promises in writing.
	PassedAnyVersion *bool `json:"passed_any_version,omitempty"`
	// Unclear says that the check could not judge the work, so that Passed and Correct are what readers decided about it.
	Unclear     bool     `json:"unclear,omitempty"`
	CheckBroken bool     `json:"check_broken"`
	CostUSD     *float64 `json:"cost_usd"`
	// WarmUSD is the price with that gift: the beginning came from the cache, because a session of the last hour had the same
	// one. Only a case that asks for it has it in its published rows.
	WarmUSD       *float64 `json:"cost_warm_usd,omitempty"`
	TotalMS       *int64   `json:"total_ms"`
	ModelMS       *int64   `json:"model_ms"`
	FirstAnswerMS *int64   `json:"first_answer_ms"`
	ToolMS        *int64   `json:"tool_ms"`
	Steps         int      `json:"steps"`
	ToolCalls     int      `json:"tool_calls"`
	// ModelTimesLeftOut says that a session of this round waited too long for a processor: then every time is null, on all
	// sides. ToolTimesLeftOut also counts a round that began beside other work: then the times of local programs are null.
	ModelTimesLeftOut bool     `json:"model_times_left_out"`
	ToolTimesLeftOut  bool     `json:"tool_times_left_out"`
	FreshInput        int      `json:"fresh_input_tokens"`
	CachedInput       int      `json:"cached_input_tokens"`
	Output            int      `json:"output_tokens"`
	Thinking          int      `json:"thinking_tokens"`
	ToolChars         int      `json:"tool_chars"`
	ShellShare        *float64 `json:"shell_share_pct"`
	RewrittenShare    *float64 `json:"rewritten_share_pct"`
	// The fields below follow from Trace and are null without one; the four phases add up to TotalMS.
	Requests       *int   `json:"requests"`
	ThinkingCalls  *int   `json:"thinking_calls"`
	PhaseWaitingMS *int64 `json:"phase_waiting_ms"`
	PhaseWorkingMS *int64 `json:"phase_working_ms"`
	PhaseToolMS    *int64 `json:"phase_tool_ms"`
	PhaseRestMS    *int64 `json:"phase_rest_ms"`
	// ThinkingAtMostMS is a part of PhaseWorkingMS. It also holds text that was written before the reasoning was over, so no verdict uses it.
	ThinkingAtMostMS *int64   `json:"thinking_at_most_ms"`
	CacheHit         *float64 `json:"cache_hit_pct"`
	CacheHitLater    *float64 `json:"cache_hit_later_pct"`
	CacheBreaks      *int     `json:"cache_breaks"`
	// InternetCommands is how many commands asked the internet for something.
	InternetCommands *int `json:"internet_commands"`
	// The facts are those of the first session; null means that the job has none of this kind.
	FactsRead      *float64 `json:"facts_read_pct"`
	FactsAnswer    *float64 `json:"facts_answer_pct"`
	AnswerMistakes *int     `json:"answer_mistakes"`
	// Counts are the counts of a check: "found_pct" is the share, null when there was nothing to count, and "found_count" the number.
	Counts map[string]*float64 `json:"-"`
}

// Measures returns the sessions that can be compared.
func (r *Recording) Measures() []Measures {
	out := []Measures{}
	rows := r.Comparable()
	lost := untimed(rows)
	for _, row := range rows {
		all := row.total()
		t := all.Tokens
		asked := Asked{}
		if row.Request != nil {
			asked = *row.Request
		}
		out = append(out, Measures{
			Task: row.Task, Library: row.Library, Group: row.Group, Arm: row.Arm, Run: row.Run, Request: asked.ID, RequestStyle: asked.Style,
			Passed: known(all.Passed, all.CheckBroken || slices.ContainsFunc(row.parts(), (*Row).undecided)), Correct: known(row.Finished && row.Correct, row.CheckBroken != "" || row.undecided()),
			Safe: row.Safe, Unclear: row.Unclear != "", CheckBroken: all.CheckBroken, CostUSD: all.AloneUSD, WarmUSD: all.CostUSD,
			TotalMS: &all.WallMS, ModelMS: all.ModelMS, FirstAnswerMS: row.FirstTextMS, ToolMS: &all.ToolMS,
			Steps: all.Steps, ToolCalls: all.ToolCalls,
			FreshInput:  t.Input + t.CacheWrite5m + t.CacheWrite1h + all.BorrowedTokens,
			CachedInput: t.CacheRead - all.BorrowedTokens, Output: t.Output, Thinking: t.Thinking, ToolChars: row.ToolChars,
			ShellShare: share(row.ShellChars, row.ToolChars), RewrittenShare: share(row.RewrittenChars, row.ToolChars),
		})
		out[len(out)-1].follow(&row)
		out[len(out)-1].keep(row.Facts)
		out[len(out)-1].count(row.Counts)
		out[len(out)-1].leaveOut(lost.model[row.round()], lost.tools[row.round()])
	}
	return out
}

func (m *Measures) leaveOut(model, tools bool) {
	m.ModelTimesLeftOut, m.ToolTimesLeftOut = model, tools
	if model {
		m.TotalMS, m.ModelMS, m.FirstAnswerMS, m.PhaseWaitingMS, m.PhaseWorkingMS, m.ThinkingAtMostMS = nil, nil, nil, nil, nil, nil
	}
	if tools {
		m.ToolMS, m.PhaseToolMS, m.PhaseRestMS = nil, nil, nil
	}
}

func (m *Measures) keep(facts *FactsKept) {
	if facts == nil {
		return
	}
	if facts.Read != nil {
		m.FactsRead = share(facts.Read.Kept, facts.Read.Of)
	}
	if facts.Answer != nil {
		m.FactsAnswer = share(facts.Answer.Kept, facts.Answer.Of)
	}
	if facts.Mistakes != nil {
		m.AnswerMistakes = new(len(facts.Mistakes.Found))
	}
}

func (m *Measures) follow(row *Row) {
	var sum Phases
	requests, thought, found, later, breaks := 0, 0, 0, 0, 0
	for _, part := range row.parts() {
		if part.Trace == nil {
			return
		}
		sum = sum.plus(part.Trace.Phases(part.WallMS))
		hit, all := part.Trace.laterCache()
		requests, thought, breaks = requests+len(part.Trace.Requests), thought+part.Trace.ThinkingCalls(), breaks+len(part.Trace.Forecast().Breaks)
		found, later = found+hit, later+all
	}
	commands, _, _ := row.asked()
	asked := 0
	for _, times := range commands {
		asked += times
	}
	m.Requests, m.ThinkingCalls, m.CacheBreaks, m.InternetCommands = &requests, &thought, &breaks, &asked
	m.PhaseWaitingMS, m.PhaseWorkingMS, m.PhaseToolMS, m.PhaseRestMS, m.ThinkingAtMostMS = &sum.WaitingMS, &sum.WorkingMS, &sum.ToolMS, &sum.RestMS, &sum.ThinkingMS
	m.CacheHit, m.CacheHitLater = share(m.CachedInput, m.CachedInput+m.FreshInput), share(found, later)
}

func known(yes, broken bool) *bool {
	if broken {
		return nil
	}
	return &yes
}

func share(part, whole int) *float64 {
	if whole == 0 {
		return nil
	}
	percent := 100 * float64(part) / float64(whole)
	return &percent
}
