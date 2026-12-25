package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/session"
	"github.com/versatile-sh/ai-tool-bench/internal/usage"
)

type used struct {
	name                         string
	sessions, with, more, called int
}

func (u *used) add(all, more int) {
	u.sessions++
	u.called += all
	u.with += min(1, all)
	u.more += min(1, more)
}

func calls(dir string, out io.Writer) error {
	raw, err := os.ReadFile(filepath.Join(dir, "sessions.json"))
	if err != nil {
		return err
	}
	rec := &session.Recording{}
	if err := json.Unmarshal(raw, rec); err != nil {
		return err
	}
	jobs, all := []*used{}, &used{name: "all jobs"}
	for _, row := range rec.Comparable() {
		if !slices.Contains(programs, row.Arm) {
			continue
		}
		ran, more, err := callsIn(filepath.Join(dir, row.Stream), row.Arm)
		if err != nil {
			return fmt.Errorf("%s, run %d: %w", row.Task, row.Run, err)
		}
		at := slices.IndexFunc(jobs, func(u *used) bool { return u.name == row.Task })
		if at < 0 {
			at, jobs = len(jobs), append(jobs, &used{name: row.Task})
		}
		jobs[at].add(ran, more)
		all.add(ran, more)
	}
	if all.sessions == 0 {
		return fmt.Errorf("%s has no session with %v", dir, programs)
	}
	for _, u := range append(jobs, all) {
		fmt.Fprintf(out, "%s: called in %d of %d sessions, in %d for more than its help, %d calls\n", u.name, u.with, u.sessions, u.more, u.called)
	}
	return nil
}

func callsIn(stream, program string) (all, more int, err error) {
	file, err := os.Open(stream)
	if err != nil {
		return 0, 0, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	packed, err := gzip.NewReader(file)
	if err != nil {
		return 0, 0, err
	}
	for lines := bufio.NewReader(packed); err == nil; {
		var raw []byte
		raw, err = lines.ReadBytes('\n')
		for _, command := range commandsIn(raw) {
			ran, asked := usage.Calls(command, program, false)
			all, more = all+ran, more+asked
		}
	}
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return all, more, err
}

func commandsIn(raw []byte) (out []string) {
	var line struct {
		Type    string `json:"type"`
		Message struct {
			Content []struct {
				Input struct {
					Command string `json:"command"`
				} `json:"input"`
			} `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(raw, &line) != nil || line.Type != "assistant" {
		return nil
	}
	for _, block := range line.Message.Content {
		out = append(out, block.Input.Command)
	}
	return out
}
