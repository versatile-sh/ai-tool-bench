package session

import (
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/usage"
)

// Trace is what one session did and when, without any text; every derived time and share follows from it.
type Trace struct {
	// EndMS is the last moment. All times count from the first line of the stream that has one.
	EndMS    int64 `json:"end_ms"`
	Requests []Ask `json:"requests"`
	Tools    []Use `json:"tools"`
}

// Ask is one request to the model. A try whose answer had begun and then broke off is a request of its own: what it read
// and stored counts, and Output is 0, because nobody says how much of it was written.
type Ask struct {
	AtMS int64 `json:"at_ms"`
	// RetryMS is when the last try began, when the agent had to ask again.
	RetryMS      int64   `json:"retry_ms,omitempty"`
	Retries      int     `json:"retries,omitempty"`
	FirstTokenMS *int64  `json:"first_token_ms,omitempty"`
	Blocks       []Piece `json:"blocks"`
	Tokens       Tokens  `json:"tokens"`
	Model        string  `json:"model,omitempty"`
	// Helper marks a request of a helper agent. AtMS is then its first block, and Output only what was known at its start.
	Helper bool `json:"helper,omitempty"`
	// Compacted says that the agent had shortened the talk before.
	Compacted bool `json:"compacted,omitempty"`
}

// Piece is one block of an answer; ThinkingMS is what the agent says about a block of reasoning. A note is a line about
// the progress for the person: it comes in the form of reasoning, but its tokens are those of a text.
type Piece struct {
	Kind       string `json:"kind"`
	EndMS      int64  `json:"end_ms"`
	ThinkingMS *int64 `json:"thinking_ms,omitempty"`
}

// Use is one call of a tool, from the end of the block that asked for it to its result, or to the end of what it left running.
type Use struct {
	Name    string `json:"name"`
	StartMS int64  `json:"start_ms"`
	EndMS   int64  `json:"end_ms"`
	Helper  bool   `json:"helper,omitempty"`
}

const thinking, note = "thinking", "note"

type tracer struct {
	out        Trace
	zero       time.Time
	ended      bool
	brokeOff   bool
	current    int
	helpers    map[string]int
	calls      map[string]int
	tools      map[string]int
	begun      string
	compacted  bool
	reportedMS *int64
	answers    int
	handed     strings.Builder
	commands   []string
	network    *network
}

type stamped struct {
	claudeLine
	WrittenAt  time.Time `json:"written_at"`
	Timestamp  time.Time `json:"timestamp"`
	FirstToken *int64    `json:"ttft_ms"`
	ThinkingMS *int64    `json:"thinking_duration_ms"`
	Notes      []int     `json:"narration_block_indexes"`
	RetryDelay float64   `json:"retry_delay_ms"`
	ModelMS    *int64    `json:"duration_api_ms"`
	Answers    []string  `json:"begun_message_ids"`
	Call       string    `json:"tool_use_id"`
	Event      struct {
		Type    string        `json:"type"`
		Message claudeMessage `json:"message"`
		Block   struct {
			Type string `json:"type"`
		} `json:"content_block"`
		Usage claudeUsage `json:"usage"`
	} `json:"event"`
}

func newTracer(noGo bool) *tracer {
	return &tracer{out: Trace{Requests: []Ask{}, Tools: []Use{}}, current: -1, helpers: map[string]int{}, calls: map[string]int{}, tools: map[string]int{}, network: newNetwork(noGo)}
}

func (t *tracer) read(raw []byte) {
	var line stamped
	if json.Unmarshal(raw, &line) != nil {
		return
	}
	moment := line.WrittenAt
	if moment.IsZero() {
		moment = line.Timestamp
	}
	if t.zero.IsZero() {
		t.zero = moment
	}
	at := int64(0)
	if !moment.IsZero() {
		at = max(0, moment.Sub(t.zero).Milliseconds())
	}
	switch line.Type {
	case "system":
		t.system(&line, at)
	case "stream_event":
		if line.Parent == "" {
			t.partial(&line)
		}
	case "assistant":
		if line.Message.Model != "<synthetic>" {
			t.answer(&line, at)
		}
	case "user":
		for _, b := range blocks(line.Message.Content, "tool_result") {
			t.handed.WriteString(b.words() + "\n")
			t.network.answered(b.Use, b.words())
			if i, ok := t.tools[b.Use]; ok {
				t.out.Tools[i].EndMS = at
				delete(t.tools, b.Use)
			}
		}
	case "result":
		t.answers += len(line.Answers)
		if t.reportedMS = line.ModelMS; !moment.IsZero() {
			t.out.EndMS, t.ended = at, true
		}
	}
}

func (t *tracer) ask(at int64) *Ask {
	t.current, t.begun = len(t.out.Requests), ""
	t.out.Requests = append(t.out.Requests, Ask{AtMS: at, Blocks: []Piece{}, Compacted: t.compacted})
	t.compacted = false
	return &t.out.Requests[t.current]
}

func (t *tracer) asking() *Ask {
	if t.current < 0 {
		return nil
	}
	return &t.out.Requests[t.current]
}

func (t *tracer) system(line *stamped, at int64) {
	switch {
	case line.Subtype == "status" && line.Status == "requesting":
		if now := t.asking(); now != nil && now.FirstTokenMS == nil && len(now.Blocks) == 0 && now.Retries > 0 {
			now.RetryMS = at
			return
		}
		t.ask(at)
	case line.Subtype == "api_retry":
		if now := t.asking(); now != nil {
			if now.Model != "" {
				now.Tokens = now.Tokens.wrote(Tokens{})
				now, t.brokeOff = t.ask(at), true
			}
			now.Retries++
			now.RetryMS = at + int64(line.RetryDelay)
		}
	case line.Subtype == "task_notification":
		if i, ok := t.calls[line.Call]; ok && t.out.Tools[i].EndMS >= 0 {
			t.out.Tools[i].EndMS = max(t.out.Tools[i].EndMS, at)
		}
	case line.Subtype == "compact_boundary":
		t.compacted = true
	}
}

func (t *tracer) partial(line *stamped) {
	now := t.asking()
	if now == nil {
		return
	}
	switch line.Event.Type {
	case "message_start":
		now.FirstTokenMS, now.Model, now.Tokens = line.FirstToken, line.Event.Message.Model, line.Event.Message.Usage.tokens()
	case "content_block_start":
		t.begun = kindOf(line.Event.Block.Type)
	case "content_block_stop":
		t.begun = ""
	case "message_delta":
		now.Tokens = now.Tokens.wrote(line.Event.Usage.tokens())
	}
}

func kindOf(block string) string {
	return strings.TrimPrefix(block, "redacted_")
}

func (t *tracer) answer(line *stamped, at int64) {
	helper := line.Parent != ""
	now := t.asking()
	if helper {
		i, known := t.helpers[line.Message.ID]
		if !known {
			i = len(t.out.Requests)
			t.helpers[line.Message.ID] = i
			t.out.Requests = append(t.out.Requests, Ask{AtMS: at, Blocks: []Piece{}, Helper: true, Model: line.Message.Model, Tokens: line.Message.Usage.tokens()})
		}
		now = &t.out.Requests[i]
	}
	if now == nil {
		return
	}
	if !helper {
		t.begun = ""
	}
	for i, b := range blocks(line.Message.Content, "") {
		piece := Piece{Kind: kindOf(b.Type), EndMS: at, ThinkingMS: line.ThinkingMS}
		if slices.Contains(line.Notes, i) {
			piece = Piece{Kind: note, EndMS: at}
		}
		now.Blocks = append(now.Blocks, piece)
		if b.Type == "tool_use" {
			t.tools[b.ID], t.calls[b.ID] = len(t.out.Tools), len(t.out.Tools)
			t.out.Tools = append(t.out.Tools, Use{Name: b.Name, StartMS: at, EndMS: -1, Helper: helper})
			if command, ok := usage.Line(map[string]any{"command": b.Input.Command}); ok {
				t.commands, t.network.open[b.ID] = append(t.commands, command), command
			}
		}
	}
}

func (t *Trace) models() map[string]Tokens {
	out := map[string]Tokens{}
	for _, ask := range t.Requests {
		if ask.Model != "" {
			out[ask.Model] = out[ask.Model].plus(ask.Tokens)
		}
	}
	return out
}

func (t *tracer) finish(wall int64) *Trace {
	if len(t.out.Requests) == 0 {
		return nil
	}
	if !t.ended {
		t.out.EndMS = wall
	}
	if now := t.asking(); now != nil && !t.ended && t.begun != "" {
		now.Blocks = append(now.Blocks, Piece{Kind: t.begun, EndMS: t.out.EndMS})
	}
	for i := range t.out.Tools {
		if t.out.Tools[i].EndMS < 0 {
			t.out.Tools[i].EndMS = t.out.EndMS
		}
	}
	return &t.out
}
