package session

import (
	"encoding/json"
	"slices"
	"strconv"
)

// Timeline is where the time of one session went, in milliseconds; tools can run while the model still writes.
type Timeline struct {
	WallMS      int64  `json:"wall_ms"`
	FirstTextMS *int64 `json:"first_text_ms"`
	WaitingMS   int64  `json:"waiting_ms"`
	ThinkingMS  int64  `json:"thinking_ms"`
	WritingMS   int64  `json:"writing_ms"`
	ToolMS      int64  `json:"tool_ms"`
	Steps       int    `json:"steps"`
	ToolCalls   int    `json:"tool_calls"`
	APIRetries  int    `json:"api_retries"`
	// ToolChars is everything the tools answered, ShellChars the part from the shell,
	// and RewrittenChars the part from commands that a hook, such as the one of rtk, had changed.
	ToolChars      int `json:"tool_chars"`
	ShellChars     int `json:"shell_chars"`
	RewrittenChars int `json:"rewritten_chars"`
}

// Summary is everything the events of one session say.
type Summary struct {
	Timeline
	Final  *Final
	Models map[string]Tokens
	Limit  json.RawMessage
	// Answered names the models that answered in the main conversation, in the order they came.
	Answered []string
	// First is the use of tokens of the first answer; what it read from the cache was stored by another session.
	First Tokens
	Setup Setup
	// Skills are the skills that the agent called, in that order.
	Skills []string
	// Lost says that the session ended while no request reached a server.
	Lost bool
}

type opened struct {
	at    int64
	block string
}

// Summarise adds up the events of one session that lasted wall milliseconds.
func Summarise(events []Event, wall int64) Summary {
	out := Summary{Timeline: Timeline{WallMS: wall}, Models: map[string]Tokens{}}
	steps, calls, first := map[string]bool{}, map[string]string{}, ""
	open, running := map[string]opened{}, map[string]bool{}
	usage, models := map[string]Tokens{}, map[string]string{}
	asked, busySince := int64(-1), int64(0)
	for i, e := range events {
		id := e.ID
		if id == "" {
			id = "#" + strconv.Itoa(i)
		}
		switch e.Kind {
		case Request:
			asked = e.At
		case Step:
			steps[id], out.Lost = true, false
		case Open:
			if asked >= 0 {
				out.WaitingMS += e.At - asked
				asked = -1
			}
			if e.Block == "text" && out.FirstTextMS == nil {
				out.FirstTextMS = &e.At
			}
			open[e.ID] = opened{e.At, e.Block}
		case Close:
			if was, ok := open[e.ID]; ok {
				out.spend(was.block, e.At-was.at)
				delete(open, e.ID)
			}
		case Call:
			if _, known := calls[id]; !known {
				calls[id] = e.Tool
				if e.Skill != "" {
					out.Skills = append(out.Skills, e.Skill)
				}
				if len(running) == 0 {
					busySince = e.At
				}
				running[id] = true
			}
		case Result:
			out.heard(calls[id], e)
			if running[id] {
				delete(running, id)
				if len(running) == 0 {
					out.ToolMS += e.At - busySince
				}
			}
		case Retry:
			out.APIRetries++
			out.Lost = e.Lost
		case Usage:
			usage[id] = e.Tokens
			if e.Model != "" {
				models[id] = e.Model
			}
		case Written:
			usage[id] = usage[id].wrote(e.Tokens)
		case Answer:
			if first == "" {
				first = id
			}
			if !slices.Contains(out.Answered, e.Model) {
				out.Answered = append(out.Answered, e.Model)
			}
		case Start:
			if e.Setup != nil {
				out.Setup = *e.Setup
			}
		case Limit:
			out.Limit = e.Limit
		case End:
			out.Final, out.Lost = e.Final, e.Final != nil && e.Final.Lost
		}
	}
	if len(running) > 0 {
		out.ToolMS += wall - busySince
	}
	for _, still := range open {
		out.spend(still.block, wall-still.at)
	}
	out.Steps, out.ToolCalls, out.First = len(steps), len(calls), usage[first]
	for id, t := range usage {
		out.Models[models[id]] = out.Models[models[id]].plus(t)
	}
	if out.Final != nil && len(out.Final.Models) > 0 {
		out.Models = out.Final.Models
	}
	return out
}

func (t *Timeline) heard(tool string, e Event) {
	t.ToolChars += e.Chars
	if tool == "Bash" {
		t.ShellChars += e.Chars
	}
	if e.Rewritten {
		t.RewrittenChars += e.Chars
	}
}

func (t *Timeline) spend(block string, ms int64) {
	if block == "thinking" || block == "redacted_thinking" {
		t.ThinkingMS += ms
		return
	}
	t.WritingMS += ms
}
