package questions

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/textproto"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"sync"
)

const (
	work  = "/work"
	tools = "/tools"
)

type message struct {
	Version string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string           `json:"method,omitempty"`
	Params  json.RawMessage  `json:"params,omitempty"`
	Result  json.RawMessage  `json:"result,omitempty"`
	Error   *problem         `json:"error,omitempty"`
}

type problem struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type refusal string

func (r refusal) Error() string { return string(r) }

type server struct {
	in      io.Writer
	writing sync.Mutex
	mu      sync.Mutex
	next    int
	waiting map[string]chan message
	ready   *regexp.Regexp
	calm    chan struct{}
	quiet   sync.Once
	ended   chan struct{}
	failure error
}

func container(l Language, folder, shared string, network bool, script string) []string {
	args := []string{
		"run", "--rm", "-i", "--cpus", "3", "--cpu-shares", "128", "--memory", "10g", "--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()), "--env", "HOME=" + tools + "/home",
		"--volume", folder + ":" + work, "--volume", shared + ":" + tools, "--workdir", work,
	}
	if !network {
		args = append(args, "--network", "none")
	}
	return append(args, l.Image, "bash", "-c", "set -e; mkdir -p \"$HOME\"; "+script)
}

func install(ctx context.Context, l Language, r Repository, folder, shared string) error {
	cmd := exec.CommandContext(ctx, "docker", container(l, folder, shared, true, l.Install+"\n"+r.Install)...)
	text, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", r.Name, err, text[max(0, len(text)-2000):])
	}
	return nil
}

func started(ctx context.Context, l Language, folder, shared string, log io.Writer) (*server, error) {
	ready, err := regexp.Compile(l.Ready)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "docker", container(l, folder, shared, false, "exec "+l.Start)...)
	cmd.Stderr = log
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	s := newServer(in, ready)
	go func() {
		err := s.listen(out)
		s.failure = errors.Join(err, cmd.Wait())
		close(s.ended)
	}()
	return s, nil
}

func newServer(in io.Writer, ready *regexp.Regexp) *server {
	return &server{in: in, ready: ready, waiting: map[string]chan message{}, calm: make(chan struct{}), ended: make(chan struct{})}
}

func (s *server) listen(from io.Reader) error { return each(from, s.handle) }

func each(from io.Reader, heard func(message) error) error {
	reader := textproto.NewReader(bufio.NewReader(from))
	for {
		header, err := reader.ReadMIMEHeader()
		if errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return err
		}
		size, err := strconv.Atoi(header.Get("Content-Length"))
		if err != nil {
			return err
		}
		body := make([]byte, size)
		if _, err := io.ReadFull(reader.R, body); err != nil {
			return err
		}
		var m message
		if err := json.Unmarshal(body, &m); err != nil {
			return err
		}
		if err := heard(m); err != nil {
			return err
		}
	}
}

func (s *server) handle(m message) error {
	switch {
	case m.Method != "" && m.ID != nil:
		return s.write(message{ID: m.ID, Result: answerTo(m)})
	case m.Method != "":
		if s.ready.Match(m.Params) {
			s.quiet.Do(func() { close(s.calm) })
		}
	case m.ID != nil:
		s.mu.Lock()
		reply, known := s.waiting[string(*m.ID)]
		delete(s.waiting, string(*m.ID))
		s.mu.Unlock()
		if known {
			reply <- m
		}
	}
	return nil
}

func answerTo(m message) json.RawMessage {
	var asked struct {
		Items []json.RawMessage `json:"items"`
	}
	if m.Method != "workspace/configuration" || json.Unmarshal(m.Params, &asked) != nil {
		return json.RawMessage("null")
	}
	settings := make([]*struct{}, len(asked.Items))
	raw, err := json.Marshal(settings)
	if err != nil {
		return json.RawMessage("null")
	}
	return raw
}

func (s *server) write(m message) error {
	m.Version = "2.0"
	body, err := json.Marshal(m)
	if err != nil {
		return err
	}
	s.writing.Lock()
	defer s.writing.Unlock()
	_, err = fmt.Fprintf(s.in, "Content-Length: %d\r\n\r\n%s", len(body), body)
	return err
}

func (s *server) tell(method string, params any) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	return s.write(message{Method: method, Params: raw})
}

func (s *server) ask(ctx context.Context, method string, params, into any) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	reply := make(chan message, 1)
	s.mu.Lock()
	s.next++
	id := json.RawMessage(strconv.Itoa(s.next))
	s.waiting[string(id)] = reply
	s.mu.Unlock()
	if err := s.write(message{ID: &id, Method: method, Params: raw}); err != nil {
		return err
	}
	select {
	case m := <-reply:
		if m.Error != nil {
			return refusal(method + ": " + m.Error.Message)
		}
		if into == nil {
			return nil
		}
		return json.Unmarshal(m.Result, into)
	case <-s.ended:
		return fmt.Errorf("%s: the language server ended: %w", method, s.failure)
	case <-ctx.Done():
		return ctx.Err()
	}
}
