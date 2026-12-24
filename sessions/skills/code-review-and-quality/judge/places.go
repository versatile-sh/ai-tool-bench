package main

import (
	"cmp"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	near       = 2
	mostLines  = 21
	mostPlaces = 4
	name       = "([^\\s:,`*()\\[\\]\"'|]+\\.[A-Za-z]+)"
	number     = `[Ll]?(\d+)(?:[-–][Ll]?(\d+))?`
	quotes     = "[`*_\"']*"
	label      = `(?:[(\[*_]*(?i:critical|blocker|blocking|high|medium|low|major|minor|severe|serious|important|required|optional|consider|nit|fyi|security|correctness|performance|bug|defect|warning|error|p\d|s\d)\W{1,6}){0,2}`
)

var (
	begins  = regexp.MustCompile("^[\\s>|*•–—-]*(?:\\d+[.)]\\s+)?(?:\\[[ xX]\\]\\s*)?" + label + "[(\\[`*_\"']*" + name + quotes + ":( ?)" + number)
	another = regexp.MustCompile("^" + quotes + "\\s?(?:,|;|&|\\+|/|and)\\s?" + quotes + "(?:" + name + ":)?" + number)
	closes  = regexp.MustCompile("^" + quotes + `[)\]]*\s*(?::|[-–—|]|$)`)
)

type place struct {
	file        string
	first, last int
}

type report struct {
	text   string
	places []place
}

func reports(answer string) []report {
	out := []report{}
	for line := range strings.Lines(answer) {
		line = strings.TrimSpace(strings.ToValidUTF8(line, "?"))
		if places := located(line); len(places) > 0 {
			out = append(out, report{line, places})
		}
	}
	return out
}

func located(line string) []place {
	m := begins.FindStringSubmatchIndex(line)
	if m == nil {
		return nil
	}
	rest := line[m[1]:]
	if spaced := m[5] > m[4]; spaced && !strings.HasPrefix(rest, ":") {
		return nil
	}
	file := part(line, m, 1)
	first := lines(file, part(line, m, 3), part(line, m, 4))
	all := []place{first}
	for next := another.FindStringSubmatchIndex(rest); next != nil; next = another.FindStringSubmatchIndex(rest) {
		file = cmp.Or(part(rest, next, 1), file)
		all = append(all, lines(file, part(rest, next, 2), part(rest, next, 3)))
		rest = rest[next[1]:]
	}
	if closes.MatchString(rest) {
		return all
	}
	return all[:1]
}

func part(text string, at []int, group int) string {
	if at[2*group] < 0 {
		return ""
	}
	return text[at[2*group]:at[2*group+1]]
}

func lines(file, first, last string) place {
	p := place{file: path.Clean(file)}
	p.first, _ = strconv.Atoi(first)
	if p.last, _ = strconv.Atoi(last); p.last < p.first {
		p.last = p.first
	}
	return p
}

func among(files []string, written string) string {
	if slices.Contains(files, written) {
		return written
	}
	best := written
	for _, file := range files {
		switch {
		case strings.HasSuffix(written, "/"+file) && (best == written || len(file) > len(best)):
			best = file
		case strings.HasSuffix(file, "/"+written) && best == written:
			best = file
		}
	}
	return best
}

type spot struct {
	File  string   `toml:"file"`
	Lines []string `toml:"lines"`
}

type fault struct {
	spot
	Name  string `toml:"name"`
	Words string `toml:"words"`
	Also  []spot `toml:"also"`

	places []place
	words  *regexp.Regexp
}

func (f *fault) find(read func(file string) ([]byte, error)) (err error) {
	if f.words, err = regexp.Compile("(?i)" + f.Words); err != nil {
		return fmt.Errorf("%s: %w", f.Name, err)
	}
	for _, s := range append([]spot{f.spot}, f.Also...) {
		content, err := read(s.File)
		if err != nil {
			return fmt.Errorf("%s: %w", s.File, err)
		}
		for _, want := range s.Lines {
			at, n := 0, 0
			for line := range strings.Lines(string(content)) {
				n++
				if strings.TrimSpace(line) != want {
					continue
				}
				if at > 0 {
					return fmt.Errorf("%s: %q stands in lines %d and %d", f.Name, want, at, n)
				}
				at = n
			}
			if at == 0 {
				return fmt.Errorf("%s: %q is not in %s", f.Name, want, s.File)
			}
			f.places = append(f.places, place{s.File, at, at})
		}
	}
	return nil
}

func (f *fault) meets(r report) bool {
	size := 0
	for _, p := range r.places {
		size += p.last - p.first + 1
	}
	if size > mostLines || len(r.places) > mostPlaces || !f.words.MatchString(r.text) {
		return false
	}
	return slices.ContainsFunc(r.places, func(p place) bool {
		return slices.ContainsFunc(f.places, func(q place) bool {
			return q.file == p.file && q.first >= p.first-near && q.first <= p.last+near
		})
	})
}
