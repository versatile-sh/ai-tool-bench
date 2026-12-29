package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	private = 0o600
	try     = `#!/bin/sh
# Runs one command in the folder "after", in a container without a network: sh try.sh go test -run Mine .
cd "$(dirname "$0")" && mkdir -p cache && exec docker run --rm --network none --cpus 1 ${PROCESSORS:+--cpuset-cpus "$PROCESSORS"} --user "$(id -u):$(id -g)" \
  -e HOME=/tmp -e PATH=/inputs/go/go/bin:/usr/local/bin:/usr/bin:/bin -e GOCACHE=/cache -e GOTMPDIR=/cache \
  -e GOTOOLCHAIN=local -e GOPROXY=off -e GOFLAGS=-buildvcs=false \
  -v "$PWD/after:/after" -v "$PWD/cache:/cache" -v "%s:/inputs/go:ro" -w /after \
  %s "$@"
`
)

func (b bench) hand(ctx context.Context, out string, lines []line, more func(line) string) error {
	if _, err := os.Stat(out); !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s is there already; name a new folder", out)
	}
	plan, err := session.Load(ctx, b.plan, b.fetch)
	if err != nil {
		return err
	}
	language, err := b.fetch(ctx, "go", plan.Inputs["go"].Pin())
	if err != nil {
		return err
	}
	jobs := 0
	for _, task := range plan.Queue {
		mine := slices.DeleteFunc(slices.Clone(lines), func(one line) bool { return one.Job != task.ID })
		if len(mine) == 0 {
			continue
		}
		jobs++
		library := ""
		if task.Repo != "" {
			if library, err = b.fetch(ctx, task.Repo, plan.Inputs[task.Repo].Pin()); err != nil {
				return err
			}
		}
		into := filepath.Join(out, task.ID)
		if err := fill(ctx, into, library, task.Dir, mine, more); err != nil {
			return fmt.Errorf("%s: %w", task.ID, err)
		}
		if err := os.WriteFile(filepath.Join(into, "try.sh"), fmt.Appendf(nil, try, language, sandbox.Image), private); err != nil {
			return err
		}
	}
	fmt.Fprintf(b.say, "%d lines of %d jobs are in %s; a reader gets this folder and %s\n", len(lines), jobs, out, filepath.Join(b.test, "READING.md"))
	return nil
}

func fill(ctx context.Context, into, library, job string, lines []line, more func(line) string) error {
	after := filepath.Join(into, "after")
	for _, copied := range []string{filepath.Join(into, "before"), after} {
		if err := os.MkdirAll(copied, 0o755); err != nil {
			return err
		}
		if library == "" {
			continue
		}
		if err := os.CopyFS(copied, os.DirFS(library)); err != nil {
			return err
		}
	}
	for name, from := range map[string]string{"start.patch": "start.patch", "facts.toml": "check/facts.toml"} {
		raw, err := os.ReadFile(filepath.Join(job, from))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(into, name), raw, private); err != nil {
			return err
		}
	}
	change, err := filepath.Abs(into)
	if err != nil {
		return err
	}
	box := sandbox.Box{Work: after, Workdir: "/work", Inputs: map[string]string{"job": change}, Timeout: 5 * time.Minute}
	if text, code, err := box.Run(ctx, "git apply /inputs/job/start.patch", ""); err != nil {
		return err
	} else if code != 0 {
		return fmt.Errorf("the change does not fit: %s", text)
	}
	var list strings.Builder
	for _, one := range lines {
		fmt.Fprintf(&list, "%s\t%s\n%s", one.Key, one.Text, more(one))
	}
	return os.WriteFile(filepath.Join(into, "lines.txt"), []byte(list.String()), private)
}
