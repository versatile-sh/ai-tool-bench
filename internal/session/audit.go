package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Audit holds counts over all sides of a recording together; it never names a side.
type Audit struct {
	Sessions, Requests, ThinkingCalls int
	// Texts and Calls came right after reasoning. Notes for the person have the form of reasoning and are none.
	Texts, Calls Following
	Notes        int
	Phases       Phases
	TotalMS      int64
	// ModelMS is the time with the model as the agent reports it, for the sessions that say it, and AnswerMS what we derive for them.
	ModelMS, AnswerMS int64
	// RecorderThinkingMS is the time of reasoning on the clock of the recorder.
	RecorderThinkingMS int64
	Forecast           Forecast
	Reasons            map[string]int
	// Borrowed counts the sessions whose first request found text of another session.
	Borrowed int
	// Online counts the sessions that asked the internet for something, and Internet their commands by kind.
	Online   int
	Internet map[string]int
	// Problems name a session only by its place in the file.
	Problems []string
}

// AuditFolder reads the streams of a recording and checks what is derived from them; it changes nothing.
func AuditFolder(dir string) (*Audit, error) {
	raw, err := os.ReadFile(filepath.Join(dir, sessionsFile))
	if err != nil {
		return nil, err
	}
	rec := &Recording{}
	if err := json.Unmarshal(raw, rec); err != nil {
		return nil, err
	}
	out := &Audit{Reasons: map[string]int{}, Internet: map[string]int{}}
	for i := range rec.Sessions {
		for _, row := range rec.Sessions[i].parts() {
			if row.Stream == "" {
				continue
			}
			seen, err := follow(filepath.Join(dir, row.Stream), row.StreamSHA256, false)
			if err != nil {
				return nil, fmt.Errorf("session %d: %w", i+1, err)
			}
			out.add(i+1, row, seen)
		}
	}
	return out, nil
}

func (a *Audit) add(place int, row *Row, seen *tracer) {
	bad := func(format string, args ...any) {
		a.Problems = append(a.Problems, fmt.Sprintf("session %d: ", place)+fmt.Sprintf(format, args...))
	}
	if asked := seen.network.finish(); asked != nil {
		if a.Online += min(1, len(asked.Commands)); asked.HiddenChecks {
			bad("a command named the place where the hidden checks are public")
		}
		for kind, times := range asked.Commands {
			a.Internet[kind] += times
		}
	}
	trace := seen.finish(row.WallMS)
	if trace == nil {
		bad("no request in the stream")
		return
	}
	p := trace.Phases(row.WallMS)
	a.Sessions, a.Requests, a.ThinkingCalls, a.TotalMS = a.Sessions+1, a.Requests+len(trace.Requests), a.ThinkingCalls+trace.ThinkingCalls(), a.TotalMS+row.WallMS
	a.RecorderThinkingMS += row.ThinkingMS
	a.Phases = a.Phases.plus(p)
	texts, calls := trace.following("text"), trace.following("tool_use")
	a.Notes += trace.notes()
	a.Texts = Following{a.Texts.All + texts.All, a.Texts.AtOnce + texts.AtOnce}
	a.Calls = Following{a.Calls.All + calls.All, a.Calls.AtOnce + calls.AtOnce}
	if min(p.WaitingMS, p.WorkingMS, p.ToolMS, p.RestMS, p.ThinkingMS) < 0 || p.WaitingMS+p.WorkingMS+p.ToolMS+p.RestMS != row.WallMS || p.ThinkingMS > p.WorkingMS {
		bad("the phases %+v do not add up to %d", p, row.WallMS)
	}
	if seen.reportedMS != nil {
		a.ModelMS += *seen.reportedMS
		a.AnswerMS += p.WaitingMS + p.WorkingMS
	}
	own, helpers, sum := 0, false, Tokens{}
	for _, ask := range trace.Requests {
		helpers = helpers || ask.Helper
		if !ask.Helper {
			own++
		}
		sum = sum.plus(ask.Tokens)
	}
	if seen.ended && seen.answers != own {
		bad("%d requests, the agent reports %d", own, seen.answers)
	}
	if row.Steps != len(trace.Requests) {
		bad("%d requests, the recorder counted %d answers", len(trace.Requests), row.Steps)
	}
	if row.ToolCalls != len(trace.Tools) {
		bad("%d calls of tools, the recorder counted %d", len(trace.Tools), row.ToolCalls)
	}
	said := row.Tokens
	if !seen.ended || seen.brokeOff || helpers {
		sum, said = sum.wrote(Tokens{}), said.wrote(Tokens{})
	}
	if sum != said {
		bad("the requests add up to %+v, the session has %+v", sum, said)
	}
	if first := trace.Requests[0].Tokens.CacheRead; first != row.BorrowedTokens {
		bad("%d tokens were borrowed, the recorder says %d", first, row.BorrowedTokens)
	} else if first > 0 {
		a.Borrowed++
	}
	f := trace.Forecast()
	a.Forecast.Kept, a.Forecast.Broken, a.Forecast.Agreed, a.Forecast.More = a.Forecast.Kept+f.Kept, a.Forecast.Broken+f.Broken, a.Forecast.Agreed+f.Agreed, a.Forecast.More+f.More
	for _, one := range f.Breaks {
		a.Reasons[one.Reason]++
	}
}

// Asked says what the sessions asked the internet for.
func (a *Audit) Asked() string {
	if a.Online == 0 {
		return "no session asked the internet for anything"
	}
	return fmt.Sprintf("%d of %d sessions asked the internet for something: %s", a.Online, a.Sessions, kinds(a.Internet))
}
