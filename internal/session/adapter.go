package session

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Kind names what happened at one moment of a session.
type Kind string

// The moments an adapter can report. Usage has all tokens of an answer, and Written only how much was written by then.
const (
	Request Kind = "request"
	Step    Kind = "step"
	Open    Kind = "open"
	Close   Kind = "close"
	Call    Kind = "call"
	Result  Kind = "result"
	Retry   Kind = "retry"
	Usage   Kind = "usage"
	Written Kind = "written"
	Limit   Kind = "limit"
	Answer  Kind = "answer"
	End     Kind = "end"
	Start   Kind = "start"
	Said    Kind = "said"
)

// Setup is what the agent says about itself when it starts.
type Setup struct {
	Version string   `json:"version,omitempty"`
	Plugins []string `json:"plugins,omitempty"`
	Skills  []string `json:"skills,omitempty"`
	Servers []string `json:"servers,omitempty"`
}

// Event is one moment; At is in milliseconds since the agent started.
type Event struct {
	At     int64
	Kind   Kind
	ID     string
	Block  string
	Tokens Tokens
	Model  string
	Final  *Final
	Limit  json.RawMessage
	// Tool names the tool of a Call. A Result has Chars characters, and Rewritten says that a hook changed its command.
	Tool      string
	Chars     int
	Rewritten bool
	Setup     *Setup
	// Skill is the skill that a Call starts, and Text what the agent Said.
	Skill string
	Text  string
	// Lost says that a Retry follows a request to which no server answered.
	Lost bool
}

// Tokens counts the tokens of each price class.
type Tokens struct {
	Input        int `json:"input"`
	CacheWrite5m int `json:"cache_write_5m"`
	CacheWrite1h int `json:"cache_write_1h"`
	CacheRead    int `json:"cache_read"`
	Output       int `json:"output"`
	Thinking     int `json:"thinking"`
}

func (t Tokens) plus(o Tokens) Tokens {
	return Tokens{
		t.Input + o.Input, t.CacheWrite5m + o.CacheWrite5m, t.CacheWrite1h + o.CacheWrite1h,
		t.CacheRead + o.CacheRead, t.Output + o.Output, t.Thinking + o.Thinking,
	}
}

func (t Tokens) wrote(now Tokens) Tokens {
	t.Output, t.Thinking = now.Output, now.Thinking
	return t
}

// Final is what the agent says about the whole session when it ends.
type Final struct {
	OK        bool   `json:"ok"`
	Reason    string `json:"reason"`
	APIStatus int    `json:"api_status"`
	// Lost says that the last request reached no server.
	Lost     bool              `json:"lost"`
	Reply    string            `json:"reply"`
	Refusals int               `json:"refusals"`
	CostUSD  *float64          `json:"cost_usd"`
	Models   map[string]Tokens `json:"models"`
}

// Adapter turns one line of the output of an agent into events; a line it does not know gives none.
type Adapter func(line []byte) []Event

// Speaker writes one message of a person as a line for the standard input of an agent.
type Speaker func(text string) ([]byte, error)

var speakers = map[string]Speaker{"claude-code": claudeMessageOf, "generic": genericMessageOf}

func claudeMessageOf(text string) ([]byte, error) {
	return json.Marshal(map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": text}})
}

func genericMessageOf(text string) ([]byte, error) {
	return json.Marshal(map[string]any{"message": text})
}

var adapters = map[string]Adapter{"claude-code": ClaudeCode, "generic": Generic}

// Generic reads one JSON object per line: {"event": KIND, "id": ..., "block": ..., "model": ..., "tokens": {...}, "final": {...}}.
// A call names its "tool"; a result gives its "chars" and says whether a hook has "rewritten" the command.
func Generic(line []byte) []Event {
	var in struct {
		Event  Kind            `json:"event"`
		ID     string          `json:"id"`
		Block  string          `json:"block"`
		Model  string          `json:"model"`
		Tokens Tokens          `json:"tokens"`
		Final  *Final          `json:"final"`
		Limit  json.RawMessage `json:"limit"`

		Tool      string `json:"tool"`
		Chars     int    `json:"chars"`
		Rewritten bool   `json:"rewritten"`
		Setup     *Setup `json:"setup"`
		Skill     string `json:"skill"`
		Text      string `json:"text"`
		Lost      bool   `json:"lost"`
	}
	if json.Unmarshal(line, &in) != nil || in.Event == "" {
		return nil
	}
	return []Event{{
		Kind: in.Event, ID: in.ID, Block: in.Block, Model: in.Model, Tokens: in.Tokens, Final: in.Final, Limit: in.Limit,
		Tool: in.Tool, Chars: in.Chars, Rewritten: in.Rewritten, Setup: in.Setup, Skill: in.Skill, Text: in.Text, Lost: in.Lost,
	}}
}

type claudeUsage struct {
	Input      int `json:"input_tokens"`
	CacheWrite int `json:"cache_creation_input_tokens"`
	CacheRead  int `json:"cache_read_input_tokens"`
	Output     int `json:"output_tokens"`
	Split      struct {
		Hour int `json:"ephemeral_1h_input_tokens"`
	} `json:"cache_creation"`
	Details struct {
		Thinking int `json:"thinking_tokens"`
	} `json:"output_tokens_details"`
}

func (u claudeUsage) tokens() Tokens {
	return Tokens{
		Input: u.Input, CacheWrite5m: u.CacheWrite - u.Split.Hour, CacheWrite1h: u.Split.Hour,
		CacheRead: u.CacheRead, Output: u.Output, Thinking: u.Details.Thinking,
	}
}

type claudeMessage struct {
	ID      string          `json:"id"`
	Model   string          `json:"model"`
	Usage   claudeUsage     `json:"usage"`
	Content json.RawMessage `json:"content"`
}

type named struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func names(list []named) []string {
	out := []string{}
	for _, n := range list {
		out = append(out, strings.TrimSuffix(n.Name+" "+n.Version, " "))
	}
	return out
}

type claudeLine struct {
	Type    string        `json:"type"`
	Subtype string        `json:"subtype"`
	Version string        `json:"claude_code_version"`
	Plugins []named       `json:"plugins"`
	Skills  []string      `json:"skills"`
	Servers []named       `json:"mcp_servers"`
	Status  string        `json:"status"`
	Parent  string        `json:"parent_tool_use_id"`
	Message claudeMessage `json:"message"`
	APIID   string        `json:"api_message_id"`
	Event   struct {
		Type    string        `json:"type"`
		Index   int           `json:"index"`
		Message claudeMessage `json:"message"`
		Usage   claudeUsage   `json:"usage"`
		Block   struct {
			Type string `json:"type"`
		} `json:"content_block"`
	} `json:"event"`
	Tools []struct {
		ID      string `json:"id"`
		Changed bool   `json:"input_changed"`
	} `json:"tool_result_meta"`
	Limit      json.RawMessage `json:"rate_limit_info"`
	RetryAfter *int            `json:"error_status"`
	APIError   string          `json:"api_error"`
	IsError    bool            `json:"is_error"`
	APIStatus  int             `json:"api_error_status"`
	Reply      string          `json:"result"`
	Refusals   int             `json:"safety_stops"`
	CostUSD    *float64        `json:"total_cost_usd"`
	ModelUsage map[string]struct {
		Input    int `json:"inputTokens"`
		Output   int `json:"outputTokens"`
		Read     int `json:"cacheReadInputTokens"`
		Write    int `json:"cacheCreationInputTokens"`
		Hour     int `json:"cacheCreationEphemeral1hInputTokens"`
		Thinking int `json:"thinkingTokens"`
	} `json:"modelUsage"`
}

// ClaudeCode reads `claude -p --output-format stream-json --verbose --include-partial-messages`.
func ClaudeCode(raw []byte) []Event {
	var line claudeLine
	if json.Unmarshal(raw, &line) != nil {
		return nil
	}
	switch line.Type {
	case "system":
		switch {
		case line.Subtype == "init":
			return []Event{{Kind: Start, Setup: &Setup{line.Version, names(line.Plugins), line.Skills, names(line.Servers)}}}
		case line.Subtype == "status" && line.Status == "requesting":
			return []Event{{Kind: Request}}
		case line.Subtype == "api_retry":
			return []Event{{Kind: Retry, Lost: line.RetryAfter == nil}}
		}
	case "stream_event":
		return line.partial()
	case "assistant":
		if line.Message.Model == "<synthetic>" {
			return nil
		}
		out := []Event{{Kind: Step, ID: line.Message.ID}}
		for _, b := range blocks(line.Message.Content, "tool_use") {
			out = append(out, Event{Kind: Call, ID: b.ID, Tool: b.Name, Skill: b.Input.Skill})
		}
		if line.Parent == "" {
			for _, b := range blocks(line.Message.Content, "text") {
				out = append(out, Event{Kind: Said, ID: line.Message.ID, Text: b.Text})
			}
		}
		if line.Parent != "" {
			out = append(out, Event{Kind: Usage, ID: line.Message.ID, Model: line.Message.Model, Tokens: line.Message.Usage.tokens()})
		}
		return out
	case "user":
		out := []Event{}
		for _, b := range blocks(line.Message.Content, "tool_result") {
			e := Event{Kind: Result, ID: b.Use, Chars: b.chars()}
			for _, tool := range line.Tools {
				e.Rewritten = e.Rewritten || (tool.ID == b.Use && tool.Changed)
			}
			out = append(out, e)
		}
		return out
	case "rate_limit_event":
		return []Event{{Kind: Limit, Limit: line.Limit}}
	case "result":
		return []Event{{Kind: End, Final: line.final()}}
	}
	return nil
}

func (l claudeLine) partial() []Event {
	block := l.Parent + "/" + strconv.Itoa(l.Event.Index)
	switch l.Event.Type {
	case "message_start":
		m := l.Event.Message
		out := []Event{{Kind: Step, ID: m.ID}, {Kind: Usage, ID: m.ID, Model: m.Model, Tokens: m.Usage.tokens()}}
		if l.Parent == "" {
			out = append(out, Event{Kind: Answer, ID: m.ID, Model: m.Model})
		}
		return out
	case "message_delta":
		return []Event{{Kind: Written, ID: l.APIID, Tokens: l.Event.Usage.tokens()}}
	case "content_block_start":
		return []Event{{Kind: Open, ID: block, Block: l.Event.Block.Type}}
	case "content_block_stop":
		return []Event{{Kind: Close, ID: block}}
	}
	return nil
}

func (l claudeLine) lost() bool {
	return l.IsError && l.APIStatus == 0 && l.APIError == "connection_failed"
}

func (l claudeLine) final() *Final {
	f := &Final{OK: l.Subtype == "success" && !l.IsError, Reason: l.Subtype, APIStatus: l.APIStatus, Lost: l.lost(), Reply: l.Reply, Refusals: l.Refusals, CostUSD: l.CostUSD, Models: map[string]Tokens{}}
	for model, u := range l.ModelUsage {
		f.Models[model] = Tokens{
			Input: u.Input, CacheWrite5m: u.Write - u.Hour, CacheWrite1h: u.Hour, CacheRead: u.Read, Output: u.Output, Thinking: u.Thinking,
		}
	}
	return f
}

type claudeBlock struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Use     string          `json:"tool_use_id"`
	Text    string          `json:"text"`
	Content json.RawMessage `json:"content"`
	Input   struct {
		Skill   string `json:"skill"`
		Command any    `json:"command"`
	} `json:"input"`
}

func (b claudeBlock) chars() int {
	var text string
	if json.Unmarshal(b.Content, &text) == nil {
		return utf8.RuneCountInString(text)
	}
	n := 0
	for _, part := range blocks(b.Content, "text") {
		n += utf8.RuneCountInString(part.Text)
	}
	return n
}

func blocks(content json.RawMessage, kind string) []claudeBlock {
	var list []claudeBlock
	if !strings.HasPrefix(string(content), "[") || json.Unmarshal(content, &list) != nil {
		return nil
	}
	return slices.DeleteFunc(list, func(b claudeBlock) bool { return kind != "" && b.Type != kind })
}
