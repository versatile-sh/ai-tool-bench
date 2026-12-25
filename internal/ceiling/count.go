package ceiling

import (
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

// File holds the counts, seen from the root of the repository; the streams they come from are not published.
const File = "docs/commands.json"

// Functions are the commands that this benchmark has a test for; everything else is counted as Other.
var Functions = []string{"grep", "ls", "find", "cat", "sed", "git status", "git diff", "git show", "git log", "git branch", "diff", "wc", "jq"}

// Other is every command without a test here.
const Other = "other"

// Recording has the sessions of one side without a tool.
type Recording struct {
	Case     string    `json:"case"`
	Side     string    `json:"side"`
	Sessions []Session `json:"sessions"`
}

// Session is one stream: ReadUSD is the price of all that its tools printed, and PriceUSD the published one of the session.
// GiftUSD is lower, because an earlier session had stored the beginning.
type Session struct {
	Stream    string         `json:"stream_sha256"`
	PriceUSD  float64        `json:"price_usd"`
	GiftUSD   float64        `json:"price_with_gift_usd"`
	ReadUSD   float64        `json:"read_usd"`
	Functions map[string]Use `json:"functions"`
}

// Use is what one function printed. Reached counts the calls that its shorter way would change.
type Use struct {
	Calls      int     `json:"calls"`
	USD        float64 `json:"usd"`
	Reached    int     `json:"reached,omitempty"`
	ReachedUSD float64 `json:"reached_usd,omitempty"`
}

type call struct {
	shell, output string
	bash          bool
}

type request struct {
	read, written int
	hour          bool
	calls         []string
}

type line struct {
	Type   string `json:"type"`
	Parent string `json:"parent_tool_use_id"`
	Event  struct {
		Type    string `json:"type"`
		Message struct {
			Usage struct {
				Input int `json:"input_tokens"`
				Write int `json:"cache_creation_input_tokens"`
				Read  int `json:"cache_read_input_tokens"`
				Split struct {
					Hour int `json:"ephemeral_1h_input_tokens"`
				} `json:"cache_creation"`
			} `json:"usage"`
		} `json:"message"`
		Usage struct {
			Output int `json:"output_tokens"`
		} `json:"usage"`
	} `json:"event"`
	Message struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type block struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Use     string          `json:"tool_use_id"`
	Text    string          `json:"text"`
	Content json.RawMessage `json:"content"`
	Input   struct {
		Command string `json:"command"`
	} `json:"input"`
}

// Count reads one saved stream of a folder, which must have the given SHA-256, and prices what each command printed.
// An output is stored once and read again by each later request; helper agents are left out.
func Count(folder, name, want string, price session.Price) (Session, error) {
	asked, calls, err := stream(folder, name, want)
	if err != nil {
		return Session{}, err
	}
	out := Session{Stream: want, Functions: map[string]Use{}}
	for i := 0; i+1 < len(asked); i++ {
		out.add(asked[i], asked[i+1], len(asked)-i-2, calls, price)
	}
	return out, nil
}

func stream(folder, name, want string) (asked []*request, calls map[string]*call, err error) {
	file, err := os.OpenInRoot(folder, name)
	if err != nil {
		return nil, nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	packed, err := gzip.NewReader(file)
	if err != nil {
		return nil, nil, err
	}
	sum := sha256.New()
	calls = map[string]*call{}
	text := bufio.NewReader(io.TeeReader(packed, sum))
	for {
		raw, readErr := text.ReadBytes('\n')
		asked = read(raw, asked, calls)
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return nil, nil, readErr
		}
	}
	if hex.EncodeToString(sum.Sum(nil)) != want {
		return nil, nil, fmt.Errorf("%s is not the recorded stream", name)
	}
	return asked, calls, nil
}

func read(raw []byte, asked []*request, calls map[string]*call) []*request {
	var is line
	if json.Unmarshal(raw, &is) != nil || is.Parent != "" {
		return asked
	}
	switch usage := is.Event.Message.Usage; {
	case is.Type == "stream_event" && is.Event.Type == "message_start":
		return append(asked, &request{read: usage.Input + usage.Write + usage.Read, hour: usage.Split.Hour > 0})
	case is.Type == "stream_event" && is.Event.Type == "message_delta" && len(asked) > 0:
		asked[len(asked)-1].written = is.Event.Usage.Output
	case is.Type == "assistant" && len(asked) > 0:
		for _, one := range blocksOf(is.Message.Content) {
			if one.Type == "tool_use" && calls[one.ID] == nil {
				calls[one.ID] = &call{shell: one.Input.Command, bash: one.Name == "Bash"}
				asked[len(asked)-1].calls = append(asked[len(asked)-1].calls, one.ID)
			}
		}
	case is.Type == "user":
		for _, one := range blocksOf(is.Message.Content) {
			if called := calls[one.Use]; called != nil && one.Type == "tool_result" {
				called.output = one.words()
			}
		}
	}
	return asked
}

func blocksOf(content json.RawMessage) []block {
	list := []block{}
	if json.Unmarshal(content, &list) != nil {
		return nil
	}
	return list
}

func (b block) words() string {
	text := ""
	if json.Unmarshal(b.Content, &text) == nil {
		return text
	}
	for _, part := range blocksOf(b.Content) {
		text += part.Text
	}
	return text
}

func (s *Session) add(now, next *request, later int, calls map[string]*call, price session.Price) {
	chars := 0
	for _, id := range now.calls {
		chars += len(calls[id].output)
	}
	tokens, stored := float64(max(0, next.read-now.read-now.written)), price.CacheWrite5m
	if next.hour {
		stored = price.CacheWrite1h
	}
	for _, id := range now.calls {
		is := calls[id]
		usd := tokens * float64(len(is.output)) / float64(max(1, chars)) * (stored + price.CacheRead*float64(later)) / 1e6
		s.ReadUSD += usd
		if is.bash {
			s.share(is, usd)
		}
	}
}

func (s *Session) share(is *call, usd float64) {
	changed := map[string]bool{}
	for _, part := range Parts(is.shell) {
		changed[named(part.Function)] = changed[named(part.Function)] || part.Reached
	}
	for function, part := range sharesOf(steps(is.shell), is.output) {
		use := s.Functions[function]
		use.Calls, use.USD = use.Calls+1, use.USD+usd*part
		if changed[function] {
			use.Reached, use.ReachedUSD = use.Reached+1, use.ReachedUSD+usd*part
		}
		s.Functions[function] = use
	}
}

func named(function string) string {
	if slices.Contains(Functions, function) {
		return function
	}
	return Other
}

func sharesOf(steps []step, output string) map[string]float64 {
	own, all := map[string]float64{}, 0.0
	for _, one := range steps {
		function := named(one.function)
		if _, seen := own[function]; seen {
			continue
		}
		own[function] = Own(function, output, len(steps) == 1)
		if known(function) {
			all += own[function]
		}
	}
	for function, part := range own {
		if known(function) {
			own[function] = part / max(1, all)
		} else {
			own[function] = max(0, part-all)
		}
	}
	return own
}
