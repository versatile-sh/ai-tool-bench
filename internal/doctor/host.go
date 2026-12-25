package doctor

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	patience   = 15 * time.Second
	memoryFile = "/proc/meminfo"
	greeting   = "a file of this computer\n"
)

// OnThisComputer returns the looks at the real computer. Fill in Cache, Missing, Needs, Licence, Key and Lookup before you look.
func OnThisComputer() Host {
	return Host{
		OS: runtime.GOOS, Arch: runtime.GOARCH, Processors: runtime.NumCPU(),
		Run: run, Memory: memory, Room: room, Answers: answers, Container: container,
		Load: func(ctx context.Context) (session.Computer, error) {
			return session.LookAtComputer(ctx, session.Containers)
		},
	}
}

func run(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	return string(out), err
}

func memory() (int64, error) {
	file, err := os.Open(memoryFile)
	if err != nil {
		return 0, err
	}
	defer func() { _ = file.Close() }()
	return available(file)
}

func available(from io.Reader) (int64, error) {
	for lines := bufio.NewScanner(from); lines.Scan(); {
		var kilobytes int64
		if n, err := fmt.Sscanf(lines.Text(), "MemAvailable: %d kB", &kilobytes); err == nil && n == 1 {
			return kilobytes << 10, nil
		}
	}
	return 0, errors.New(memoryFile + " does not say how much memory is available")
}

func room(folder string) (int64, error) {
	at, err := filepath.Abs(folder)
	if err != nil {
		return 0, err
	}
	for {
		var disk unix.Statfs_t
		err := unix.Statfs(at, &disk)
		if err == nil {
			return int64(float64(disk.Bavail) * float64(disk.Bsize)), nil
		}
		if !errors.Is(err, fs.ErrNotExist) || at == filepath.Dir(at) {
			return 0, err
		}
		at = filepath.Dir(at)
	}
}

func answers(ctx context.Context, server string) error {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodHead, "https://"+server+"/", http.NoBody)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "aibench")
	response, err := http.DefaultTransport.RoundTrip(request)
	if err != nil {
		return err
	}
	return response.Body.Close()
}

func container(ctx context.Context, folder string, write bool) (err error) {
	if err := sandbox.Prepare(ctx); err != nil {
		return err
	}
	here, err := os.MkdirTemp(folder, "doctor-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(here)) }()
	file := filepath.Join(here, "hello")
	if write {
		return writes(ctx, here, file)
	}
	if err := errors.Join(os.Chmod(here, 0o755), os.WriteFile(file, []byte(greeting), 0o644)); err != nil {
		return err
	}
	text, _, err := sandbox.Box{Case: here}.Run(ctx, "cat /case/hello && ls /sys/class/net", "")
	if err != nil {
		return err
	}
	if rest, read := strings.CutPrefix(text, greeting); !read {
		return fmt.Errorf("it could not read a file of this computer: %s", strings.TrimSpace(text))
	} else if strings.TrimSpace(rest) != "lo" {
		return fmt.Errorf("it has a network, and it must not: %s", strings.Join(strings.Fields(rest), " "))
	}
	return nil
}

func writes(ctx context.Context, folder, file string) error {
	text, code, err := sandbox.Box{Work: folder}.Run(ctx, "printf '"+greeting+"' >/work/hello", "")
	if err != nil {
		return err
	}
	if code != 0 {
		return errors.New(strings.TrimSpace(text))
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if string(raw) != greeting {
		return fmt.Errorf("the file holds %q", raw)
	}
	return os.WriteFile(file, nil, 0o600)
}
