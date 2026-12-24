// Package fakemodel is a scripted stand-in for a streaming model API, so a real agent can work without a real model.
package fakemodel

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/clock"
)

// Script is what the model says, one turn per request of the main conversation.
type Script struct {
	Turns []Turn `json:"turns"`
	// Helper is what the model says to a helper agent, whose first message holds HelperMark.
	Helper []Turn `json:"helper,omitempty"`
}

// HelperMark tells the talk of a helper agent from the main one.
const HelperMark = "HELPER JOB"

var narrated = base64.StdEncoding.EncodeToString([]byte("\x08\x04\x12\x19\n\x11\x08$\x18\x028\x01B\tnarration\x12\x04fake\x18\x01"))

// Turn is one reply; a Status other than zero sends that HTTP error instead, and Stall never answers.
type Turn struct {
	Status int `json:"status,omitempty"`
	// Tries sends the Status only to that many requests and then the answer; zero means always.
	Tries int  `json:"tries,omitempty"`
	Stall bool `json:"stall,omitempty"`
	// Headers are added to the answer, for example the limits of an account.
	Headers map[string]string `json:"headers,omitempty"`
	WaitMS  int               `json:"wait_ms,omitempty"`
	Blocks  []Block           `json:"blocks,omitempty"`
	Usage   Usage             `json:"usage"`
	// Model answers under another name than the one asked for, and Stop replaces the reason of the end.
	Model string `json:"model,omitempty"`
	Stop  string `json:"stop,omitempty"`
}

// Block is one piece of a reply: thinking, note, text or tool_use, streamed over MS milliseconds. A note is a line about
// the progress, which a real model sends as a block of reasoning with a mark in its signature.
type Block struct {
	Type  string         `json:"type"`
	Text  string         `json:"text,omitempty"`
	Name  string         `json:"name,omitempty"`
	Input map[string]any `json:"input,omitempty"`
	MS    int            `json:"ms,omitempty"`
}

// Usage is the token count the server claims for one turn.
type Usage struct {
	Input        int `json:"input"`
	CacheWrite5m int `json:"cache_write_5m"`
	CacheWrite1h int `json:"cache_write_1h"`
	CacheRead    int `json:"cache_read"`
	Output       int `json:"output"`
}

// Seen is one request as the server received it, without the value of any credential.
type Seen struct {
	At       int64           `json:"at_ms"`
	Path     string          `json:"path"`
	Main     bool            `json:"main"`
	Turn     int             `json:"turn"`
	SignIn   string          `json:"sign_in"`
	Body     json.RawMessage `json:"body,omitempty"`
	Sent     []Span          `json:"sent,omitempty"`
	Finished int64           `json:"finished_ms"`
}

// Span is the time one block took on the clock of the server.
type Span struct {
	Type string `json:"type"`
	From int64  `json:"from_ms"`
	To   int64  `json:"to_ms"`
}

// Server answers the streaming Messages API from a script and logs every request as one JSON line.
type Server struct {
	script Script
	log    io.Writer
	clock  func() time.Duration
	mu     sync.Mutex
	failed map[int]int
}

// New returns a server whose clock starts now.
func New(script Script, log io.Writer) *Server {
	return &Server{script: script, log: log, clock: clock.Start(), failed: map[int]int{}}
}

type request struct {
	Model    string            `json:"model"`
	Stream   bool              `json:"stream"`
	Tools    []json.RawMessage `json:"tools"`
	Messages []struct {
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
	} `json:"messages"`
}

func (s *Server) now() int64 { return s.clock().Milliseconds() }

// ServeHTTP answers one request of the client.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	seen := Seen{At: s.now(), Path: r.URL.Path, Turn: -1, SignIn: signIn(r.Header)}
	defer func() {
		seen.Finished = s.now()
		s.record(seen)
	}()
	body, err := io.ReadAll(r.Body)
	if err != nil || r.Method != http.MethodPost || r.URL.Path != "/v1/messages" {
		fail(w, http.StatusNotFound)
		return
	}
	var req request
	if err := json.Unmarshal(body, &req); err != nil {
		fail(w, http.StatusBadRequest)
		return
	}
	seen.Body = body
	seen.Main = len(req.Tools) > 0
	turn := Turn{Blocks: []Block{{Type: "text", Text: "ok"}}, Usage: Usage{Input: 1, Output: 1}}
	if seen.Main {
		seen.Turn, turn = s.next(req)
	}
	if turn.Model != "" {
		req.Model = turn.Model
	}
	for name, value := range turn.Headers {
		w.Header().Set(name, value)
	}
	switch {
	case turn.Status != 0 && s.refuses(seen.Turn, turn.Tries):
		fail(w, turn.Status)
	case turn.Stall:
		<-r.Context().Done()
	default:
		time.Sleep(time.Duration(turn.WaitMS) * time.Millisecond)
		if req.Stream {
			seen.Sent = s.stream(w, req.Model, turn, fmt.Sprint(seen.At))
			return
		}
		whole(w, req.Model, turn)
	}
}

func (s *Server) refuses(turn, tries int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failed[turn]++
	return tries == 0 || s.failed[turn] <= tries
}

func signIn(h http.Header) string {
	kinds := []string{}
	if h.Get("X-Api-Key") != "" {
		kinds = append(kinds, "key")
	}
	if strings.HasPrefix(h.Get("Authorization"), "Bearer ") {
		kinds = append(kinds, "token")
	}
	return strings.Join(kinds, "+")
}

func (s *Server) next(req request) (int, Turn) {
	n := 0
	for _, m := range req.Messages {
		if m.Role == "assistant" {
			n++
		}
	}
	turns := s.script.Turns
	if len(s.script.Helper) > 0 && len(req.Messages) > 0 && bytes.Contains(req.Messages[0].Content, []byte(HelperMark)) {
		turns = s.script.Helper
	}
	if n < len(turns) {
		return n, turns[n]
	}
	return n, Turn{Blocks: []Block{{Type: "text", Text: "The script has no more turns."}}}
}

func (s *Server) record(seen Seen) {
	raw, err := json.Marshal(seen)
	if err != nil {
		raw = fmt.Appendf(nil, `{"path":%q,"turn":-2}`, err.Error())
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Fprintf(s.log, "%s\n", raw)
}

func fail(w http.ResponseWriter, status int) {
	kind := map[int]string{
		http.StatusUnauthorized: "authentication_error", http.StatusTooManyRequests: "rate_limit_error",
		http.StatusNotFound: "not_found_error", http.StatusBadRequest: "invalid_request_error", 529: "overloaded_error",
	}[status]
	if kind == "" {
		kind = "api_error"
	}
	w.Header().Set("Content-Type", "application/json")
	if w.Header().Get("Retry-After") == "" {
		w.Header().Set("Retry-After", "0")
	}
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"type":"error","error":{"type":%q,"message":"scripted error"}}`, kind)
}

func (u Usage) wire(output int) map[string]any {
	return map[string]any{
		"input_tokens": u.Input, "output_tokens": output, "cache_read_input_tokens": u.CacheRead,
		"cache_creation_input_tokens": u.CacheWrite5m + u.CacheWrite1h,
		"cache_creation":              map[string]int{"ephemeral_5m_input_tokens": u.CacheWrite5m, "ephemeral_1h_input_tokens": u.CacheWrite1h},
		"service_tier":                "standard",
	}
}

func (t Turn) stopReason() string {
	if t.Stop != "" {
		return t.Stop
	}
	for _, b := range t.Blocks {
		if b.Type == "tool_use" {
			return "tool_use"
		}
	}
	return "end_turn"
}

func (b Block) wire(id string, i int, text string, input map[string]any) map[string]any {
	switch b.Type {
	case "thinking", "note":
		return map[string]any{"type": "thinking", "thinking": text, "signature": ""}
	case "tool_use":
		return map[string]any{"type": b.Type, "id": fmt.Sprintf("toolu_fake_%s_%d", id, i), "name": b.Name, "input": input}
	}
	return map[string]any{"type": "text", "text": text}
}

func whole(w http.ResponseWriter, model string, t Turn) {
	content := []map[string]any{}
	for i, b := range t.Blocks {
		content = append(content, b.wire("whole", i, b.Text, b.Input))
	}
	raw, err := json.Marshal(map[string]any{
		"id": "msg_fake", "type": "message", "role": "assistant", "model": model, "content": content,
		"stop_reason": t.stopReason(), "stop_sequence": nil, "usage": t.Usage.wire(t.Usage.Output),
	})
	if err != nil {
		fail(w, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, "%s", raw)
}

func (s *Server) stream(w http.ResponseWriter, model string, t Turn, id string) []Span {
	w.Header().Set("Content-Type", "text/event-stream")
	send := func(kind string, fields map[string]any) {
		fields["type"] = kind
		raw, err := json.Marshal(fields)
		if err != nil {
			raw = []byte("{}")
		}
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, raw)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}
	send("message_start", map[string]any{"message": map[string]any{
		"id": "msg_fake_" + id, "type": "message", "role": "assistant", "model": model, "content": []any{},
		"stop_reason": nil, "stop_sequence": nil, "usage": t.Usage.wire(1),
	}})
	spans := []Span{}
	for i, b := range t.Blocks {
		span := Span{Type: b.Type, From: s.now()}
		send("content_block_start", map[string]any{"index": i, "content_block": b.wire(id, i, "", map[string]any{})})
		pieces := b.deltas()
		for _, d := range pieces {
			time.Sleep(time.Duration(b.MS) * time.Millisecond / time.Duration(len(pieces)))
			send("content_block_delta", map[string]any{"index": i, "delta": d})
		}
		send("content_block_stop", map[string]any{"index": i})
		span.To = s.now()
		spans = append(spans, span)
	}
	send("message_delta", map[string]any{
		"delta": map[string]any{"stop_reason": t.stopReason(), "stop_sequence": nil}, "usage": t.Usage.wire(t.Usage.Output),
	})
	send("message_stop", map[string]any{})
	return spans
}

func (b Block) deltas() []map[string]any {
	kind, field, text := "text_delta", "text", b.Text
	switch b.Type {
	case "thinking", "note":
		kind, field = "thinking_delta", "thinking"
	case "tool_use":
		raw, err := json.Marshal(b.Input)
		if err != nil {
			raw = []byte("{}")
		}
		kind, field, text = "input_json_delta", "partial_json", string(raw)
	}
	out := []map[string]any{}
	for _, piece := range strings.SplitAfter(text, " ") {
		out = append(out, map[string]any{"type": kind, field: piece})
	}
	if signature := map[string]string{"thinking": "ZmFrZQ==", "note": narrated}[b.Type]; signature != "" {
		out = append(out, map[string]any{"type": "signature_delta", "signature": signature})
	}
	return out
}
