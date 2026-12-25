package inputs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

var connection = []string{
	"PATH", "http_proxy", "https_proxy", "HTTPS_PROXY", "all_proxy", "ALL_PROXY", "no_proxy", "NO_PROXY",
	"SSL_CERT_FILE", "SSL_CERT_DIR", "GIT_SSL_CAINFO",
}

var refusedForNow = regexp.MustCompile(`returned error: (429|5\d\d)`)

func clone(ctx context.Context, spec result.Input, into string, depth int) error {
	steps := [][]string{{"init", "-q", "--template="}}
	for _, setting := range [][2]string{
		{"core.abbrev", "10"}, {"core.autocrlf", "false"}, {"core.eol", "lf"}, {"core.fileMode", "true"},
		{"gc.auto", "0"}, {"maintenance.auto", "false"}, {"advice.detachedHead", "false"},
	} {
		steps = append(steps, []string{"config", setting[0], setting[1]})
	}
	steps = append(
		steps,
		[]string{"remote", "add", "origin", spec.URL},
		[]string{"fetch", "-q", "--depth", strconv.Itoa(depth), "origin", spec.Commit},
		[]string{"checkout", "-q", spec.Commit},
	)
	for _, step := range steps {
		if err := patiently(ctx, func() error { return unlessBusy(git(ctx, into, step...)) }); err != nil {
			return err
		}
	}
	return nil
}

func unlessBusy(err error) error {
	if err != nil && refusedForNow.MatchString(err.Error()) {
		return busy{answer: err.Error()}
	}
	return err
}

func refresh(ctx context.Context, dir string) error {
	if err := git(ctx, dir, "update-index", "-q", "--really-refresh"); err != nil {
		return err
	}
	index := filepath.Join(dir, ".git", "index")
	if err := os.Chmod(index, 0o644); err != nil {
		return err
	}
	later := moment.Add(time.Second)
	if err := os.Chtimes(index, later, later); err != nil {
		return err
	}
	return os.Chtimes(filepath.Dir(index), moment, moment)
}

func git(ctx context.Context, dir string, args ...string) error {
	_, err := gitOutput(ctx, dir, args...)
	return err
}

func gitOutput(ctx context.Context, dir string, args ...string) ([]byte, error) {
	home, err := os.MkdirTemp("", "aibench-home-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(home) }()
	cmd := exec.CommandContext(ctx, "git", slices.Concat([]string{"-C", dir}, args)...)
	outside := slices.DeleteFunc(cmd.Environ(), func(pair string) bool {
		name, _, _ := strings.Cut(pair, "=")
		return !slices.Contains(connection, name)
	})
	cmd.Env = append(
		outside,
		"HOME="+home, "LC_ALL=C", "TZ=UTC", "GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_ATTR_NOSYSTEM=1",
	)
	out, err := cmd.Output()
	if ended := (*exec.ExitError)(nil); errors.As(err, &ended) {
		out = append(out, ended.Stderr...)
	}
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(string(out[:min(len(out), 300)])))
	}
	return out, nil
}
