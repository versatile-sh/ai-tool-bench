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
	"regexp"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

type used struct {
	name                   string
	sessions, with, called int
}

func (u *used) add(n int) {
	u.sessions++
	u.called += n
	if n > 0 {
		u.with++
	}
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
		n, err := callsIn(filepath.Join(dir, row.Stream), callOf(row.Arm))
		if err != nil {
			return fmt.Errorf("%s, run %d: %w", row.Task, row.Run, err)
		}
		at := slices.IndexFunc(jobs, func(u *used) bool { return u.name == row.Task })
		if at < 0 {
			at, jobs = len(jobs), append(jobs, &used{name: row.Task})
		}
		jobs[at].add(n)
		all.add(n)
	}
	if all.sessions == 0 {
		return fmt.Errorf("%s has no session with %v", dir, programs)
	}
	for _, u := range append(jobs, all) {
		fmt.Fprintf(out, "%s: called in %d of %d sessions, %d calls\n", u.name, u.with, u.sessions, u.called)
	}
	return nil
}

func callOf(program string) *regexp.Regexp {
	const before = `(?:^|[;&|({` + "`" + `]|(?:^|\s)(?:if|while|do|then|else|time|-?exec|xargs(?:[ \t]+-\S+(?:[ \t]+(?:\d+|\{\}))?)*|timeout[ \t]+\S+)[ \t])`
	return regexp.MustCompile(`(?m)` + before + `[ \t]*(?:\w+=\S*[ \t]+)*(?:[^\s;&|]*/)?` + regexp.QuoteMeta(program) + `(?:[ \t]|$)`)
}

func callsIn(stream string, call *regexp.Regexp) (n int, err error) {
	file, err := os.Open(stream)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	packed, err := gzip.NewReader(file)
	if err != nil {
		return 0, err
	}
	for lines := bufio.NewReader(packed); err == nil; {
		var raw []byte
		raw, err = lines.ReadBytes('\n')
		for _, command := range commandsIn(raw) {
			n += len(call.FindAllString(command, -1))
		}
	}
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return n, err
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
