package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	open   = "open"
	placed = "placed"
	known  = "known"
	drawn  = 100

	right = "right"
	wrong = "wrong"
	style = "style"
	plus  = " + "
	bar   = " | "
)

type line struct {
	Key  string `json:"key"`
	Job  string `json:"job"`
	Text string `json:"text"`
	Kind string `json:"kind"`
	Says string `json:"says,omitempty"`
}

func named(job, text, kind, says string) line {
	sum := sha256.Sum256([]byte(job + "\x00" + text))
	return line{hex.EncodeToString(sum[:4]), job, text, kind, says}
}

func (b bench) gather(recording string, all bool) (part string, lines []line, err error) {
	part, reports, err := recorded(recording)
	if err != nil {
		return "", nil, err
	}
	if part == "" && b.whole == "" {
		return "", nil, fmt.Errorf("the recording in %s belongs to no part of the plan", recording)
	}
	part = cmp.Or(part, b.whole)
	decided, err := b.decided(part)
	if err != nil {
		return "", nil, err
	}
	reports = slices.DeleteFunc(reports, func(one line) bool { return decided[one.Key] })
	ours, err := b.known()
	if err != nil {
		return "", nil, err
	}
	byKey := map[string]line{}
	for _, one := range slices.Concat(reports, ours) {
		before, seen := byKey[one.Key]
		if seen && (before.Job != one.Job || before.Text != one.Text) {
			return "", nil, fmt.Errorf("two lines share the key %s: %q and %q", one.Key, before.Text, one.Text)
		}
		if !seen {
			byKey[one.Key] = one
		}
	}
	sample := 0
	for _, key := range slices.Sorted(maps.Keys(byKey)) {
		one := byKey[key]
		if one.Kind == placed {
			if sample++; !all && sample > drawn {
				continue
			}
		}
		lines = append(lines, one)
	}
	slices.SortStableFunc(lines, func(a, b line) int { return cmp.Compare(a.Job, b.Job) })
	return part, lines, nil
}

func recorded(folder string) (part string, out []line, err error) {
	raw, err := os.ReadFile(filepath.Join(folder, "sessions.json"))
	if err != nil {
		return "", nil, err
	}
	var held struct {
		Part     string `json:"part"`
		Sessions []struct {
			CheckOutput string `json:"check_output"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal(raw, &held); err != nil {
		return "", nil, err
	}
	for _, one := range held.Sessions {
		if one.CheckOutput == "" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(folder, one.CheckOutput))
		if err != nil {
			return "", nil, err
		}
		for text := range strings.Lines(string(raw)) {
			if found, ok := parse(strings.TrimRight(text, "\n")); ok {
				out = append(out, found)
			}
		}
	}
	return held.Part, out, nil
}

func parse(text string) (one line, ok bool) {
	word, rest, _ := strings.Cut(text, " ")
	job, rest, _ := strings.Cut(rest, " ")
	if word == "OPEN" {
		return named(job, rest, open, ""), true
	}
	says, rest, ok := strings.Cut(rest, bar)
	switch {
	case ok && word == "READ":
		return named(job, rest, open, ""), true
	case ok && word == "REPORT":
		if verdict, names, _ := strings.Cut(says, ": "); verdict == right {
			says = right
		} else {
			says = names
		}
		return named(job, rest, placed, says), true
	}
	return line{}, false
}

var report = regexp.MustCompile(`^(- )?\S+:\d+: `)

func (b bench) known() (out []line, err error) {
	var list struct {
		Line []struct{ Job, Text, Says, Why string } `toml:"line"`
	}
	if _, err := toml.DecodeFile(filepath.Join(b.test, "reading", "known.toml"), &list); err != nil {
		return nil, err
	}
	for _, one := range list.Line {
		out = append(out, named(one.Job, one.Text, known, one.Says))
	}
	for answer, says := range map[string]string{"wrong-traps": wrong, "wrong-style": style} {
		paths, err := filepath.Glob(filepath.Join(b.test, "tasks", "*", "answers", answer, "review.txt"))
		if err != nil {
			return nil, err
		}
		for _, path := range paths {
			raw, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			job := filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(path))))
			for text := range strings.Lines(string(raw)) {
				if text = strings.TrimSpace(text); report.MatchString(text) {
					out = append(out, named(job, text, known, says))
				}
			}
		}
	}
	return out, nil
}
