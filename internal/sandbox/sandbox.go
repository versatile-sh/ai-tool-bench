// Package sandbox runs a shell command in a new container that has no history and no trace of the host.
package sandbox

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/clock"
)

const (
	// Image holds every program a case can use besides its own inputs.
	Image = "node@sha256:94e2ee3f505eff24c7ce2b866a6df9285f9652c42c9beefd1070ec3effc13e1f"
	// Now is the date, in seconds, that git uses as today.
	Now = 1_798_000_000

	platform       = "linux/amd64"
	resident       = "1000:1000"
	defaultTimeout = 120 * time.Second
	started        = "\x01aibench started\n"

	exitTimeout = 124
	exitDocker  = 125
	exitKilled  = 137
)

// Box says what the container of a command can see.
type Box struct {
	// Case is a host folder, read-only at /case.
	Case string
	// Workdir is where the command starts: /case when Case is set and / otherwise.
	Workdir string
	// Inputs are host folders, read-only at /inputs/<name> and named by INPUT_<NAME>.
	Inputs map[string]string
	// Path lists folders of the container searched before the programs of the image.
	Path []string
	// Work is a host folder, writable at /work; only recorded sessions need one.
	Work string
	// Env adds variables whose values are not secret.
	Env map[string]string
	// PassEnv names host variables to hand over, so that a secret value never appears in a command line.
	PassEnv []string
	// Stdin is read by the command of Stream; an open pipe lets the caller answer what the command prints.
	Stdin *os.File
	// Network opens the network; only recorded sessions need it.
	Network bool
	// Gate opens the network to the hosts of a gate and to nothing else.
	Gate *Gate
	// Timeout stops the command; zero means two minutes.
	Timeout time.Duration
	// Processors belong to this container alone; without them it waits for the next free place of Pin.
	Processors []string
}

var slots = numbered(runtime.NumCPU() / 2)

// Limit sets how many containers the whole program runs at once; call it before the first one starts.
func Limit(jobs int) {
	slots = numbered(jobs)
}

var (
	pinned []string
	share  = 2
)

// Pin gives every later container one or two processors of this list, in its order, such as 0,8,1,9.
// An empty list means the processors of the whole host.
func Pin(list string, each int) error {
	pinned, share = nil, 2
	if each != 1 && each != 2 {
		return fmt.Errorf("a container gets one or two processors, not %d", each)
	}
	share = each
	if list == "" {
		return nil
	}
	names := strings.Split(list, ",")
	seen := map[int]bool{}
	for _, name := range names {
		n, err := strconv.Atoi(name)
		if err != nil || n < 0 || !exists(n) || seen[n] {
			return fmt.Errorf("%q is no list of different processors such as 0,8,1,9", list)
		}
		seen[n] = true
	}
	if len(names)%each != 0 {
		return fmt.Errorf("%q has no pair for the last processor", list)
	}
	pinned = names
	return nil
}

func numbered(jobs int) chan int {
	free := make(chan int, max(1, jobs))
	for slot := range cap(free) {
		free <- slot
	}
	return free
}

var ready struct {
	sync.Mutex
	image bool
}

// Prepare downloads the image once, by digest, so every machine runs the same programs.
// Every Box asks for it by itself; a program calls it earlier when nothing may wait for the download later.
func Prepare(ctx context.Context) error {
	ready.Lock()
	defer ready.Unlock()
	if !ready.image && exec.CommandContext(ctx, "docker", "image", "inspect", Image).Run() != nil {
		out, err := exec.CommandContext(ctx, "docker", "pull", "-q", "--platform", platform, Image).CombinedOutput()
		if err != nil {
			return fmt.Errorf("docker is needed and could not get the image: %w: %s", err, head(out))
		}
	}
	ready.image = true
	return nil
}

// Run returns everything one command printed, errors included, and its exit code.
func (b Box) Run(ctx context.Context, command, stdin string) (text string, code int, err error) {
	var out bytes.Buffer
	code, err = b.start(ctx, "exec 2>&1\n"+command, strings.NewReader(stdin), &out)
	if err != nil {
		return "", code, err
	}
	return string([]rune(out.String())), code, nil
}

// Stream hands over each line of standard output with the time since the command started.
// Standard error is dropped; the bytes are only valid during the call.
func (b Box) Stream(ctx context.Context, command string, line func(at time.Duration, raw []byte)) (code int, err error) {
	reader, writer := io.Pipe()
	done := make(chan error, 1)
	go func() { done <- timed(reader, line) }()
	var stdin io.Reader
	if b.Stdin != nil {
		stdin = b.Stdin
	}
	code, err = b.start(ctx, "printf '"+started+"'\nexec 2>/dev/null\n"+command, stdin, writer)
	return code, errors.Join(err, writer.Close(), <-done)
}

func timed(from io.Reader, line func(at time.Duration, raw []byte)) error {
	lines := bufio.NewReaderSize(from, 1<<20)
	elapsed := clock.Start()
	for first := true; ; first = false {
		raw, err := lines.ReadBytes('\n')
		at := elapsed()
		switch {
		case first && string(raw) == started:
			elapsed = clock.Start()
		case len(raw) > 0:
			line(at, bytes.TrimSuffix(raw, []byte("\n")))
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func (b Box) start(ctx context.Context, script string, stdin io.Reader, stdout io.Writer) (int, error) {
	name := "aibench-" + rand.Text()
	args, err := b.args(name)
	if err != nil {
		return 0, err
	}
	if err := Prepare(ctx); err != nil {
		return 0, cmp.Or(ctx.Err(), err)
	}
	limit := b.Timeout
	if limit <= 0 {
		limit = defaultTimeout
	}
	args = append(args, "timeout", "-k", "5", fmt.Sprintf("%.3f", limit.Seconds()), "sh", "-c", script)

	place := []string{"--cpuset-cpus", strings.Join(b.Processors, ",")}
	if len(b.Processors) == 0 {
		queue := slots
		select {
		case slot := <-queue:
			defer func() { queue <- slot }()
			place = processors(slot, usable())
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
	args = append(append([]string{"run"}, place...), args...)
	var problems bytes.Buffer
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, &problems
	cmd.Cancel = func() error {
		return errors.Join(remove(context.WithoutCancel(ctx), name), cmd.Process.Kill())
	}
	cmd.WaitDelay = 10 * time.Second

	elapsed := clock.Start()
	err = cmd.Run()
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return 0, fmt.Errorf("could not run docker: %w", err)
	}
	code := cmd.ProcessState.ExitCode()
	switch {
	case code == exitDocker && problems.Len() > 0:
		return code, fmt.Errorf("docker could not start the container: %s", head(problems.Bytes()))
	case (code == exitTimeout || code == exitKilled) && elapsed() >= limit:
		return code, fmt.Errorf("took more than %s: %s", limit, script)
	case code == exitKilled:
		return code, fmt.Errorf("was killed, which usually means too little memory: %s", script)
	}
	return code, nil
}

func remove(ctx context.Context, name string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	return exec.CommandContext(ctx, "docker", "rm", "-f", name).Run()
}

func head(raw []byte) string {
	const most = 300
	return strings.TrimSpace(string(raw[:min(len(raw), most)]))
}

func processors(slot int, all []string) []string {
	names := pinned
	if len(names) == 0 {
		names = all[:len(all)-len(all)%share]
	}
	if len(names) == 0 {
		return nil
	}
	first := share * slot % len(names)
	return []string{"--cpuset-cpus", strings.Join(names[first:first+share], ",")}
}

func (b Box) user() string {
	if b.Work == "" {
		return resident
	}
	return fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())
}
