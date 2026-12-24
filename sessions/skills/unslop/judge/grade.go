package main

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/judge"
	"github.com/versatile-sh/ai-tool-bench/sessions/skills/unslop/judge/prose"
)

const shortestPart = 3

type score struct {
	marks, cut, removed int
	facts, kept, added  int
	shapes, gone        int
	notes               []string
}

func grade(texts []Text, before, after map[string]string) (*score, error) {
	if len(texts) == 0 {
		return nil, errors.New("there is no text to judge")
	}
	s := &score{}
	for _, t := range texts {
		old, err := open(t.File, before[t.File])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", t.File, err)
		}
		now, err := open(t.File, after[t.File])
		if err != nil {
			s.note(t, "LOST", err.Error())
		}
		if err := s.compare(t, old, now); err != nil {
			return nil, fmt.Errorf("%s: %w", t.File, err)
		}
	}
	return s, nil
}

func (s *score) note(t Text, kind string, names ...string) {
	for _, name := range names {
		s.notes = append(s.notes, kind+" "+t.File+": "+name)
	}
}

func (s *score) compare(t Text, before, after page) error {
	checks, err := t.checks(before)
	if err != nil {
		return err
	}
	whole := shortestPart*len(after.words) >= len(before.words)
	if !whole {
		s.note(t, "LOST", "so little is left that it is no text any more")
	}
	for _, c := range checks {
		if c.kept(after) {
			s.kept++
		} else {
			whole = false
			s.note(t, "LOST", c.name)
		}
	}
	added := t.added(before, after)
	s.facts, s.added = s.facts+len(checks), s.added+len(added)
	s.note(t, "ADDED", added...)

	old, left := t.marks(before), t.marks(after)
	s.note(t, "LEFT", left...)
	s.marks += len(old)
	s.removed += len(old) - len(left)
	if whole {
		s.cut += len(old) - len(left)
	} else {
		s.cut += min(0, len(old)-len(left))
	}
	s.shapes += shapes(before.raw)
	s.gone += shapes(before.raw) - shapes(after.raw)
	return nil
}

func (s *score) result() judge.Result {
	return judge.Result{
		Counts: []judge.Count{
			{Name: "cut", Right: max(0, s.cut), Of: s.marks},
			{Name: "kept", Right: s.kept, Of: s.facts + s.added},
			{Name: "left", Right: s.marks - max(0, s.cut), Of: s.marks},
			{Name: "removed", Right: max(0, s.removed), Of: s.marks},
			{Name: "shapes", Right: max(0, s.gone), Of: s.shapes},
		},
		Checks: []judge.Check{
			{Name: "half of the tells are gone", Passed: 2*s.removed >= s.marks},
			{Name: "every fact is kept", Passed: s.kept == s.facts},
			{Name: "nothing is added", Passed: s.added == 0},
		},
	}
}

func (t Text) marks(p page) []string {
	untouchable := map[int]bool{}
	for _, f := range t.Facts {
		if f.Quote == "" {
			continue
		}
		for _, at := range prose.Verbatim(p.words, prose.Read(f.Quote), wordsInsideOne) {
			for _, i := range at {
				untouchable[i] = true
			}
		}
	}
	out := []string{}
	for i, w := range p.words {
		if overused[w.Lower] && !w.Quiet && !untouchable[i] {
			out = append(out, w.Lower)
		}
	}
	return out
}

const ordinary = "I I'd We You He She It They My Our Your This That These There Here What When Where Who Why How " +
	"If In On At To For From With Without By And Or But Not No Yes OK Please Thank Thanks Note Do Is Are Was Can Will"

func (t Text) added(before, after page) []string {
	known := map[string]bool{}
	for _, w := range slices.Concat(before.words, prose.Read(strings.Join(t.Also, "\n\n")), prose.Read(ordinary)) {
		for _, form := range w.Forms {
			known[form] = true
		}
	}
	out, last := []string{}, -2
	for i, w := range after.words {
		if w.Quiet || !telling(w) || slices.ContainsFunc(w.Forms, func(form string) bool { return known[form] }) {
			continue
		}
		if (last != i-1 || !w.Name) && !slices.Contains(out, w.Lower) {
			out = append(out, w.Lower)
		}
		last = i
	}
	for _, code := range inlineCode.FindAllStringSubmatch(after.raw, -1) {
		if !strings.Contains(before.raw, code[1]) && !slices.Contains(out, code[1]) {
			out = append(out, code[1])
		}
	}
	return out
}

func telling(w prose.Word) bool {
	if w.Value != nil {
		return *w.Value > 12 || *w.Value != float64(int(*w.Value))
	}
	return w.Name || strings.HasPrefix(w.Forms[0], "at ")
}

var (
	inlineCode = regexp.MustCompile("(?:^|[^`])`([^`\\n]+)`(?:[^`]|$)")
	fence      = regexp.MustCompile("^\\s*(?:```|~~~)")
	shape      = regexp.MustCompile(`\x{2014}|[\p{L}\p{N}.,;)"'*]\s[\x{2013}-]{1,2}\s|^\s*(?:[-*+]\s+|\d+[.)]\s+)?\*\*[^*]+(?::\*\*|\*\*:)|` +
		`(?i:\bnot (?:just|only|merely|simply)\b)|[\x{2600}-\x{27BF}\x{1F300}-\x{1FAFF}]`)
)

func shapes(raw string) int {
	fenced, n := false, 0
	for line := range strings.Lines(raw) {
		if fence.MatchString(line) {
			fenced = !fenced
		} else if !fenced {
			n += len(shape.FindAllString(line, -1))
		}
	}
	return n
}
