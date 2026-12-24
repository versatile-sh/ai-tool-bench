package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type lined struct {
	text   []string
	starts []int
}

func split(text string) lined {
	out := lined{}
	at := 0
	for line := range strings.SplitSeq(text, "\n") {
		out.text, out.starts = append(out.text, line), append(out.starts, at)
		at += len(line) + 1
	}
	return out
}

func (l lined) of(at int) int {
	i, exact := slices.BinarySearch(l.starts, at)
	if !exact {
		i--
	}
	return i
}

func (l lined) lines(s span) span { return span{l.of(s.from), l.of(s.to) + 1} }

func (j *job) origin(spans []span, at int) int {
	moved := 0
	for i, s := range spans {
		if at < s.from {
			break
		}
		p := j.places[i]
		if at < s.to {
			return p.At + min(at-s.from, len(p.Old))
		}
		moved = s.to - p.At - len(p.Old)
	}
	return at - moved
}

func (j *job) shown(t *try) []string {
	const beside = 5
	was, now := split(j.before), split(j.after)
	pieces := []spot{}
	for _, s := range t.spots {
		one := spot{was.lines(span{j.origin(t.spans, s.was.from), j.origin(t.spans, s.was.to)}), now.lines(s.now)}
		pieces = append(pieces, one.trimmed(was.text, now.text))
	}
	slices.SortFunc(pieces, func(a, b spot) int {
		return cmp.Or(cmp.Compare(a.was.from, b.was.from), cmp.Compare(a.now.from, b.now.from), cmp.Compare(a.was.to, b.was.to))
	})
	joined := []spot{}
	for _, one := range pieces {
		if last := len(joined) - 1; last >= 0 && (one.was.from <= joined[last].was.to+beside || one.now.from <= joined[last].now.to+beside) {
			joined[last] = joined[last].with(one)
			continue
		}
		joined = append(joined, one)
	}
	out := []string{}
	for _, one := range joined {
		out = append(out, one.drawn(j.name, was.text, now.text, beside))
	}
	return out
}

func (s spot) trimmed(was, now []string) spot {
	for s.was.from < s.was.to && s.now.from < s.now.to && was[s.was.from] == now[s.now.from] {
		s.was.from, s.now.from = s.was.from+1, s.now.from+1
	}
	for s.was.from < s.was.to && s.now.from < s.now.to && was[s.was.to-1] == now[s.now.to-1] {
		s.was.to, s.now.to = s.was.to-1, s.now.to-1
	}
	return s
}

func (s spot) with(o spot) spot {
	return spot{
		span{min(s.was.from, o.was.from), max(s.was.to, o.was.to)},
		span{min(s.now.from, o.now.from), max(s.now.to, o.now.to)},
	}
}

func (s spot) drawn(name string, was, now []string, beside int) string {
	out := []string{fmt.Sprintf("%s, line %d", name, s.now.from+1)}
	add := func(mark string, lines []string) {
		for _, line := range lines {
			out = append(out, mark+printed(line))
		}
	}
	from, end := max(0, s.now.from-beside), min(len(now), s.now.to+beside)
	add("  ", now[from:s.now.from])
	a, b := was[s.was.from:s.was.to], now[s.now.from:s.now.to]
	at := 0
	for _, one := range diff(whole(a), whole(b)) {
		add("  ", a[at:one.a1])
		add("- ", a[one.a1:one.a2])
		add("+ ", b[one.b1:one.b2])
		at = one.a2
	}
	add("  ", a[at:])
	add("  ", now[s.now.to:end])
	const most = 160
	if more := len(out) - most; more > 0 {
		out = append(out[:most], fmt.Sprintf("(%d more lines of this piece are not shown)", more))
	}
	return strings.Join(out, "\n")
}

func whole(lines []string) []token {
	out := []token{}
	for _, line := range lines {
		out = append(out, token{text: line})
	}
	return out
}

func printed(line string) string {
	const most = 600
	line = strings.ReplaceAll(strings.ToValidUTF8(line, "?"), "\r", `\r`)
	if long := []rune(line); len(long) > most {
		return fmt.Sprintf("%s (%d more characters)", string(long[:most]), len(long)-most)
	}
	return line
}

func words(name, text string) []token {
	code, notes := scan(name, text)
	return slices.SortedFunc(slices.Values(append(code, notes...)), func(a, b token) int { return cmp.Compare(a.at, b.at) })
}

func printedAgain(name, guess, after string, spans []span) int {
	was, now := words(name, guess), words(name, after)
	place := func(at int) int {
		i, _ := slices.BinarySearchFunc(spans, at, func(s span, at int) int { return cmp.Compare(s.to-1, at) })
		if i == len(spans) || spans[i].from > at {
			return -1
		}
		return i
	}
	lines, changed := split(guess), map[int]bool{}
	i, k := 0, 0
	for _, one := range append(diff(was, now), hunk{len(was), len(was), len(now), len(now)}) {
		for ; i+1 < one.a1; i, k = i+1, k+1 {
			before, then := guess[was[i].end():was[i+1].at], after[now[k].end():now[k+1].at]
			if before == then {
				continue
			}
			lost, made := strings.Contains(before, "\n"), strings.Contains(then, "\n")
			in := place(was[i].at)
			if inside := in >= 0 && in == place(was[i+1].at); inside && lost && !made || !inside && (lost || made) {
				changed[lines.of(was[i+1].at)] = true
			}
		}
		i, k = one.a2, one.b2
	}
	return len(changed)
}
