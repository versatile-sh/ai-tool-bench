// Package mapdoor lets a session without Docker ask the map of its own project through one socket.
package mapdoor

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

const (
	mostRequest = 64 << 10
	mostOutput  = 1 << 20
	patience    = 10 * time.Second
	refusedCode = 125
)

// Tool is the part of a unit of Setsuzoku that says how its map is made and asked.
type Tool struct {
	Asks        []string   `toml:"asks"`
	Make        [][]string `toml:"make"`
	Run         []string   `toml:"run"`
	Proof       string     `toml:"proof"`
	MakeSeconds int        `toml:"make_seconds"`
	AskSeconds  int        `toml:"ask_seconds"`
}

// ReadTool reads the map table of a unit file.
func ReadTool(file string) (Tool, error) {
	var unit struct {
		Map Tool `toml:"map"`
	}
	if _, err := toml.DecodeFile(file, &unit); err != nil {
		return Tool{}, err
	}
	if t := unit.Map; len(t.Asks) == 0 || len(t.Make) == 0 || len(t.Run) == 0 || t.Proof == "" {
		return Tool{}, fmt.Errorf("%s has no whole map table", file)
	}
	return unit.Map, nil
}

// Request is all a session can say: which step of making the map, or one question and the folder it is asked in.
type Request struct {
	Make  int      `json:"make,omitempty"`
	Here  string   `json:"here,omitempty"`
	Words []string `json:"words,omitempty"`
}

// Reply is what the tool printed, and the proof file of the map after its last step.
type Reply struct {
	Code  int    `json:"code"`
	Out   []byte `json:"out,omitempty"`
	Err   []byte `json:"err,omitempty"`
	Proof []byte `json:"proof,omitempty"`
}

// Door answers for one project. Whoever records the session fills it, and nothing a session sends changes it.
type Door struct {
	Tool            Tool
	Unit, User      string
	Project, Inside string
	Map             string
	// CPUs, when set, are the processors of the container.
	CPUs  string
	name  string
	stdin io.Closer
	wait  func() error
	start func(context.Context, []string, io.Writer, io.Writer) (int, error)
}

// Open starts the one container of this door. Its mounts are taken now, so nothing that happens later to the folders of a
// session can change them. It ends when Close is called, and also when the process that opened it dies.
func (d *Door) Open(ctx context.Context) error {
	flags, _, err := d.template()
	if err != nil {
		return err
	}
	if err := d.sources(flags); err != nil {
		return err
	}
	d.name = "aibench-map-" + strings.ToLower(rand.Text())
	argv := append(d.fill(flags, d.Inside, d.Tool.AskSeconds), "--name", d.name)
	if d.CPUs != "" {
		argv = append(argv, "--cpuset-cpus", d.CPUs)
	}
	argv = append(argv, d.image(), "sh", "-c", "echo open; exec cat >/dev/null")
	cmd := exec.CommandContext(context.WithoutCancel(ctx), "docker", argv[1:]...)
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	problems := &capped{}
	cmd.Stderr = problems
	if err := cmd.Start(); err != nil {
		return err
	}
	d.stdin, d.wait = in, cmd.Wait
	if line, err := bufio.NewReader(out).ReadString('\n'); err != nil || line != "open\n" {
		closed := d.Close()
		return errors.Join(fmt.Errorf("the container of the map did not start: %s", problems.String()), err, closed)
	}
	return nil
}

func (d *Door) sources(flags []string) error {
	words := d.fill(flags, d.Inside, d.Tool.AskSeconds)
	for i := 1; i < len(words); i++ {
		if words[i-1] != "--volume" {
			continue
		}
		from, _, _ := strings.Cut(words[i], ":")
		if _, err := os.Stat(from); err != nil {
			return fmt.Errorf("the container of the map cannot mount %s: %w", from, err)
		}
	}
	return nil
}

// Close ends the container.
func (d *Door) Close() error {
	if d.stdin == nil {
		return nil
	}
	err := errors.Join(d.stdin.Close(), d.wait())
	d.stdin = nil
	return err
}

func (d *Door) image() string {
	for _, word := range d.Tool.Run {
		if strings.Contains(word, "@sha256:") {
			return word
		}
	}
	return ""
}

func (d *Door) template() (flags, command []string, err error) {
	at := slices.Index(d.Tool.Run, d.image())
	if at < 0 {
		return nil, nil, errors.New("the unit names no pinned image")
	}
	for _, p := range []string{d.Project, d.Inside, d.Map, d.Unit} {
		if !path.IsAbs(p) || strings.ContainsAny(p, ":,\"\\\n") {
			return nil, nil, fmt.Errorf("a container cannot take the path %q", p)
		}
	}
	return d.Tool.Run[:at], d.Tool.Run[at+1:], nil
}

func (d *Door) fill(words []string, here string, seconds int) []string {
	fill := strings.NewReplacer(
		"{project}:{project}", d.Project+":"+d.Inside, "{docker}", "docker", "{user}", d.User, "{unit}", d.Unit,
		"{project}", d.Inside, "{here}", here, "{map}", d.Map, "{seconds}", strconv.Itoa(seconds))
	argv := make([]string, len(words))
	for i, word := range words {
		argv[i] = fill.Replace(word)
	}
	return argv
}

// Answer runs what a request asks for, or refuses it.
func (d *Door) Answer(ctx context.Context, r Request) Reply {
	words, here, seconds, err := d.allowed(r)
	if err != nil {
		return refusal(err)
	}
	argv, err := d.command(words, here, seconds)
	if err != nil {
		return refusal(err)
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(seconds)*time.Second+patience)
	defer cancel()
	out, errs := &capped{}, &capped{}
	start := d.start
	if start == nil {
		start = run
	}
	code, err := start(ctx, argv, out, errs)
	if err != nil {
		return refusal(err)
	}
	reply := Reply{Code: code, Out: out.Bytes(), Err: errs.Bytes()}
	if code == 0 && r.Make == len(d.Tool.Make) {
		if reply.Proof, err = d.proof(); err != nil {
			return refusal(err)
		}
	}
	return reply
}

func (d *Door) allowed(r Request) (words []string, here string, seconds int, err error) {
	if r.Make != 0 {
		if r.Make < 0 || r.Make > len(d.Tool.Make) || len(r.Words) > 0 || r.Here != "" {
			return nil, "", 0, errors.New("a step of making the map takes nothing but its number")
		}
		return d.Tool.Make[r.Make-1], d.Inside, d.Tool.MakeSeconds, nil
	}
	if len(r.Words) == 0 || !slices.Contains(d.Tool.Asks, r.Words[0]) {
		return nil, "", 0, errors.New("this is no question to the map")
	}
	here = path.Clean(cmp.Or(r.Here, d.Inside))
	if here != d.Inside && !strings.HasPrefix(here, d.Inside+"/") {
		return nil, "", 0, errors.New("the folder is not in the project")
	}
	for i := 1; i < len(r.Words); i++ {
		switch word := r.Words[i]; {
		case word == "--dfs":
		case (word == "--depth" || word == "--budget") && i+1 < len(r.Words) && isCount(r.Words[i+1]):
			i++
		case strings.HasPrefix(word, "-") || path.IsAbs(word) || slices.Contains(strings.Split(word, "/"), ".."):
			return nil, "", 0, fmt.Errorf("the map takes no %q", word)
		}
	}
	return r.Words, here, d.Tool.AskSeconds, nil
}

func isCount(word string) bool {
	n, err := strconv.Atoi(word)
	return err == nil && n > 0
}

func (d *Door) command(words []string, here string, seconds int) ([]string, error) {
	_, command, err := d.template()
	if err != nil {
		return nil, err
	}
	argv := append([]string{"docker", "exec", "--workdir", here, d.name}, d.fill(command, here, seconds)...)
	return append(argv, words...), nil
}

func (d *Door) proof() ([]byte, error) {
	root, err := os.OpenRoot(d.Map)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.ReadFile(d.Tool.Proof)
}

// Serve answers one request on each connection until the listener closes.
func (d *Door) Serve(ctx context.Context, l net.Listener) error {
	for {
		conn, err := l.Accept()
		if errors.Is(err, net.ErrClosed) {
			return nil
		}
		if err != nil {
			return err
		}
		go d.handle(ctx, conn)
	}
}

func (d *Door) handle(ctx context.Context, conn net.Conn) {
	defer func() { _ = conn.Close() }()
	slow := time.AfterFunc(patience, func() { _ = conn.Close() })
	var r Request
	in := json.NewDecoder(io.LimitReader(conn, mostRequest))
	in.DisallowUnknownFields()
	reply := refusal(errors.New("the request is not understood"))
	err := in.Decode(&r)
	slow.Stop()
	if err == nil {
		reply = d.Answer(ctx, r)
	}
	_ = json.NewEncoder(conn).Encode(reply)
}

// Listen opens the socket that a session mounts, for a session that runs as the same user.
func Listen(ctx context.Context, file string) (net.Listener, error) {
	l, err := (&net.ListenConfig{}).Listen(ctx, "unix", file)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(file, 0o600); err != nil {
		return nil, errors.Join(err, l.Close())
	}
	return l, nil
}

func refusal(err error) Reply {
	return Reply{Code: refusedCode, Err: []byte("map door: " + err.Error() + "\n")}
}

func run(ctx context.Context, argv []string, out, errs io.Writer) (int, error) {
	cmd := exec.CommandContext(ctx, "docker", argv[1:]...)
	cmd.Stdout, cmd.Stderr = out, errs
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && ctx.Err() == nil {
		return exit.ExitCode(), nil
	}
	return 0, cmp.Or(ctx.Err(), err)
}

type capped struct{ bytes.Buffer }

func (c *capped) Write(p []byte) (int, error) {
	c.Buffer.Write(p[:min(len(p), max(0, mostOutput-c.Len()))])
	return len(p), nil
}
