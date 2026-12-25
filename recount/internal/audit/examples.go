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
	examplesFile = "sessions.json"
	bareAgent    = "no-tool"
)

type keptRecording struct {
	sessions []recordedSession
	asked    askedTexts
	rows     []map[string]any
}

type shownCall struct {
	Tool string `json:"tool"`
	Call string `json:"call"`
}

type shownSession struct {
	Calls    []shownCall    `json:"calls"`
	Answer   string         `json:"answer"`
	Diff     string         `json:"diff"`
	Withheld string         `json:"work_withheld"`
	Tokens   recordedTokens `json:"tokens"`
	Price    float64        `json:"price_usd"`
	Passed   bool           `json:"passed"`
	Correct  bool           `json:"correct"`
}

type shownPair struct {
	As      []string     `json:"chosen_as"`
	Job     string       `json:"job"`
	Change  float64      `json:"change_pct"`
	Run     int          `json:"run"`
	Request string       `json:"request"`
	Without shownSession `json:"without"`
	With    shownSession `json:"with"`
}

type shownTool struct {
	Tool    string      `json:"tool"`
	Against string      `json:"against"`
	Total   float64     `json:"total_change_pct"`
	Pairs   []shownPair `json:"pairs"`
}

type jobPrice struct {
	id     string
	change float64
	run    int
}

type choiceOfJob struct {
	jobPrice

	as []string
}

func (a *auditor) examples() error {
	path := filepath.Join(a.root, "results", "evidence", a.report.Case, examplesFile)
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	a.named[examplesFile] = true
	var shown struct {
		Case  string      `json:"case"`
		Tools []shownTool `json:"tools"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&shown); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	a.report.verify(shown.Case == a.report.Case, examplesFile+": case", shown.Case, a.report.Case)
	for _, tool := range shown.Tools {
		if err := a.exampleOf(tool); err != nil {
			return err
		}
	}
	return nil
}

func (a *auditor) exampleOf(tool shownTool) error {
	where := examplesFile + ", " + tool.Tool
	a.report.verify(tool.Against == bareAgent, where+": against", tool.Against, bareAgent)
	var total *float64
	for _, entry := range a.result.at("comparisons").list() {
		if entry.at("arm").text() == tool.Tool && entry.at("against").text() == bareAgent {
			total = entry.at("metrics", priceOfJob, "total_change_pct").number()
		}
	}
	if total == nil {
		a.report.differ("%s: the case compares no price of this side with %s", where, bareAgent)
		return nil
	}
	a.report.verify(sameValue(tool.Total, *total), where+": total_change_pct", plain(tool.Total), plain(*total))
	wanted := chosenByPrice(a.pricesOfJobs(tool.Tool), *total)
	name := func(as []string, job string) string { return strings.Join(as, " and ") + " is " + job }
	var said, right []string
	for _, pair := range tool.Pairs {
		said = append(said, name(pair.As, pair.Job))
	}
	for _, one := range wanted {
		right = append(right, name(one.as, one.id))
	}
	same := slices.Equal(said, right)
	if a.report.verify(same, where+": the jobs", strings.Join(said, ", "), strings.Join(right, ", ")); !same {
		return nil
	}
	withChange := slices.ContainsFunc(tool.Pairs, func(pair shownPair) bool { return pair.Without.Diff+pair.With.Diff != "" })
	for i, pair := range tool.Pairs {
		at := where + ", " + pair.Job
		change := asPublished(pair.Change, wanted[i].change, 2)
		a.report.verify(sameValue(pair.Change, change), at+": change_pct", plain(pair.Change), plain(change))
		a.report.verify(pair.Run == wanted[i].run, at+": run", fmt.Sprint(pair.Run), fmt.Sprint(wanted[i].run))
		for arm, side := range map[string]shownSession{bareAgent: pair.Without, tool.Tool: pair.With} {
			if err := a.exampleSide(at+", "+arm, arm, pair, side, withChange); err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *auditor) pricesOfJobs(arm string) (out []jobPrice) {
	for _, entry := range a.result.at("items").list() {
		without, with := entry.at("metrics", priceOfJob, bareAgent).number(), entry.at("metrics", priceOfJob, arm).number()
		job := entry.at("id").text()
		runs := []int{}
		for _, row := range a.kept.rows {
			run, _ := row["run"].(float64)
			if row["task"] == job && row["arm"] == arm && decided(row) && decided(a.kept.row(job, bareAgent, int(run))) {
				runs = append(runs, int(run))
			}
		}
		if without == nil || with == nil || *without == 0 || len(runs) == 0 {
			continue
		}
		out = append(out, jobPrice{job, 100 * (*with - *without) / *without, slices.Min(runs)})
	}
	return out
}

func decided(row map[string]any) bool {
	return row["cost_usd"] != nil && row["passed"] != nil && row["correct"] != nil
}

func (k keptRecording) row(job, arm string, run int) map[string]any {
	for _, row := range k.rows {
		if row["task"] == job && row["arm"] == arm && row["run"] == float64(run) {
			return row
		}
	}
	return nil
}

func chosenByPrice(jobs []jobPrice, total float64) (out []choiceOfJob) {
	for _, rule := range []struct {
		name   string
		counts func(change float64) bool
		rank   func(change float64) float64
	}{
		{"typical", func(float64) bool { return true }, func(change float64) float64 { return math.Abs(change - total) }},
		{"largest saving", func(change float64) bool { return change < 0 }, func(change float64) float64 { return change }},
		{"largest loss", func(change float64) bool { return change > 0 }, func(change float64) float64 { return -change }},
	} {
		best := -1
		for i, job := range jobs {
			if rule.counts(job.change) && (best < 0 || rule.rank(job.change) < rule.rank(jobs[best].change)) {
				best = i
			}
		}
		if best < 0 {
			continue
		}
		at := slices.IndexFunc(out, func(one choiceOfJob) bool { return one.id == jobs[best].id })
		if at < 0 {
			at, out = len(out), append(out, choiceOfJob{jobPrice: jobs[best]})
		}
		out[at].as = append(out[at].as, rule.name)
	}
	return out
}

func (a *auditor) exampleSide(where, arm string, pair shownPair, side shownSession, withChange bool) error {
	at := slices.IndexFunc(a.kept.sessions, func(s recordedSession) bool {
		return s.SameTime && s.Task == pair.Job && s.Arm == arm && s.Run == pair.Run
	})
	row := a.kept.row(pair.Job, arm, pair.Run)
	if at < 0 || row == nil {
		a.report.differ("%s: recording.json has no such session", where)
		return nil
	}
	session := a.kept.sessions[at]
	change := ""
	if withChange {
		text, err := os.ReadFile(filepath.Join(a.root, "cases", a.report.Case, "proof", session.Task, session.Arm, fmt.Sprintf("%d.%d", session.Run, session.Attempt), "changes.diff"))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		change = string(text)
	}
	for field, both := range map[string][2]any{
		"request": {pair.Request, session.askedFor(a.kept.asked)}, "answer": {side.Answer, session.Reply}, "diff": {side.Diff, change}, "work_withheld": {side.Withheld, session.Withheld},
		"tokens": {side.Tokens, session.Tokens}, "price_usd": {side.Price, row["cost_usd"]}, "passed": {side.Passed, row["passed"]}, "correct": {side.Correct, row["correct"]},
		"number of calls": {float64(len(side.Calls)), row["tool_calls"]},
	} {
		a.report.verify(both[0] == both[1], where+": "+field, fmt.Sprint(both[0]), fmt.Sprint(both[1]))
	}
	texts := []string{pair.Request, side.Answer, side.Diff}
	for _, call := range side.Calls {
		texts = append(texts, call.Tool+" "+call.Call)
	}
	if slices.ContainsFunc(texts, namesAPerson) {
		a.report.differ("%s: a text %s", where, holdsAnAddress)
	}
	a.report.unchecked("the calls of a shown session come from its stream, which is not published")
	return nil
}

func (s recordedSession) askedFor(asked askedTexts) string {
	for _, one := range asked[s.Task].Requests {
		if one.ID == s.Request.ID {
			return one.Text
		}
	}
	return asked[s.Task].Prompt
}
