package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Place is one piece of code that has to change; At counts bytes and New has every accepted text, the usual one first.
type Place struct {
	File string   `json:"file"`
	At   int      `json:"at"`
	Old  string   `json:"old"`
	New  []string `json:"new"`
	// Free says that the place may keep its old text.
	Free bool `json:"free"`
	// Open says that any new text will do, and that only the tests of the project say whether it is right.
	Open bool `json:"open"`
	// Unnamed says that one of the requests does not ask for this place, so only a reader knows whether it may stay.
	Unnamed bool `json:"unnamed"`
}

// Verdict counts the places of a file, the changes elsewhere in it, and the lines that were only printed again.
type Verdict struct {
	// Unclear places have a text that no list knows, so only a reader can judge them.
	Right, Missed, Unclear int
	Elsewhere, Comments    int
	Printed                int
	Notes                  []string
	// Read shows the unclear places and the changes elsewhere, one piece of the file after the other.
	Read []string
}

func (v *Verdict) add(o Verdict) {
	v.Right, v.Missed, v.Unclear = v.Right+o.Right, v.Missed+o.Missed, v.Unclear+o.Unclear
	v.Elsewhere, v.Comments = v.Elsewhere+o.Elsewhere, v.Comments+o.Comments
	v.Notes, v.Read = append(v.Notes, o.Notes...), append(v.Read, o.Read...)
}

func (v *Verdict) doubts() int { return v.Unclear + v.Elsewhere }

func (v *Verdict) note(form string, values ...any) {
	const most = 280
	text := []rune(fmt.Sprintf(form, values...))
	v.Notes = append(v.Notes, string(text[:min(most, len(text))]))
}

type span struct{ from, to int }

type spot struct{ was, now span }

type job struct {
	name, before, after string
	places              []Place
	old                 []string
	accepted            [][]string
	got                 []token
}

type try struct {
	Verdict
	guess string
	spans []span
	spots []spot
}

const asBefore = -1

// Judge compares one finished file with the same file before the work and with its places.
func Judge(name, before, after string, places []Place) (Verdict, error) {
	const most = 8
	j := job{name: name, before: before, after: after, places: places}
	var comments []token
	j.got, comments = scan(name, after)
	for _, p := range places {
		if len(p.New) == 0 {
			return Verdict{}, fmt.Errorf("the place at %d has no right text", p.At)
		}
		texts := []string{}
		for _, text := range p.New {
			texts = append(texts, bare(name, text))
		}
		j.old, j.accepted = append(j.old, bare(name, p.Old)), append(j.accepted, texts)
	}
	chosen := make([]int, len(places))
	var best *try
	for range most {
		one, next, err := j.compare(chosen)
		if err != nil {
			return Verdict{}, err
		}
		if best == nil || one.doubts() < best.doubts() || one.doubts() == best.doubts() && one.Right > best.Right {
			best = one
		}
		if slices.Equal(next, chosen) {
			break
		}
		chosen = next
	}
	_, was := scan(name, best.guess)
	best.Comments = len(diff(was, comments))
	best.Printed = printedAgain(name, best.guess, after, best.spans)
	best.Read = j.shown(best)
	return best.Verdict, nil
}

func rewritten(before string, places []Place) (string, error) {
	chosen := make([]int, len(places))
	for i, p := range places {
		if p.Free {
			chosen[i] = asBefore
		}
	}
	text, _, err := filled(before, places, chosen)
	return text, err
}

func filled(before string, places []Place, chosen []int) (text string, spans []span, err error) {
	if !slices.IsSortedFunc(places, func(a, b Place) int { return cmp.Compare(a.At, b.At) }) {
		return "", nil, fmt.Errorf("the places are not in order")
	}
	var out strings.Builder
	from := 0
	for i, p := range places {
		if p.At < from || !strings.HasPrefix(before[p.At:], p.Old) {
			return "", nil, fmt.Errorf("the place at %d does not fit the file", p.At)
		}
		out.WriteString(before[from:p.At])
		start, now := out.Len(), p.Old
		if chosen[i] != asBefore {
			now = p.New[chosen[i]]
		}
		out.WriteString(now)
		spans = append(spans, span{start, out.Len()})
		from = p.At + len(p.Old)
	}
	out.WriteString(before[from:])
	return out.String(), spans, nil
}

func (j *job) compare(chosen []int) (*try, []int, error) {
	guess, spans, err := filled(j.before, j.places, chosen)
	if err != nil {
		return nil, nil, err
	}
	out := &try{guess: guess, spans: spans}
	want, _ := scan(j.name, guess)
	hunks := diff(want, j.got)
	taken := make([]bool, len(hunks))
	next := slices.Clone(chosen)
	mark := func(one hunk) {
		out.spots = append(out.spots, spot{between(want, one.a1, one.a2, len(guess)), between(j.got, one.b1, one.b2, len(j.after))})
	}
	for i, p := range j.places {
		a, b := first(want, spans[i].from), first(want, spans[i].to)
		left, end := j.image(i, hunks, taken, a, b)
		found := plain(j.got[left:end])
		at := slices.Index(j.accepted[i], found)
		same := at < 0 && found == j.old[i]
		if at >= 0 {
			next[i] = at
		} else if same || !p.Open {
			next[i] = asBefore
		}
		switch {
		case p.Free && (at >= 0 || same):
		case at >= 0, p.Open && !same:
			out.Right++
		case same && !p.Unnamed:
			out.Missed++
			out.note("missed %s:%d %q", p.File, p.At, p.Old)
		default:
			out.Unclear++
			mark(hunk{a, b, left, end})
		}
	}
	for h, one := range hunks {
		if !taken[h] {
			out.Elsewhere++
			mark(one)
		}
	}
	return out, next, nil
}

func (j *job) image(place int, hunks []hunk, taken []bool, a, b int) (left, end int) {
	left, end, touched := image(hunks, taken, a, b)
	if !touched {
		return left, end
	}
	known := func(left, end int) bool {
		found := plain(j.got[left:end])
		return found == j.old[place] || slices.Contains(j.accepted[place], found)
	}
	for h, one := range hunks {
		if one.a1 != one.a2 || one.a1 != a && one.a1 != b {
			continue
		}
		wide := span{min(left, one.b1), max(end, one.b2)}
		if j.places[place].Open {
			taken[h] = true
		} else if !known(left, end) && known(wide.from, wide.to) {
			left, end, taken[h] = wide.from, wide.to, true
		}
	}
	return left, end
}

func image(hunks []hunk, taken []bool, a, b int) (left, end int, touched bool) {
	shift := 0
	left, end = -1, -1
	for h, one := range hunks {
		if one.a1 < b && one.a2 > a || one.a1 == one.a2 && one.a1 > a && one.a1 < b {
			taken[h], touched = true, true
			if one.a1 <= a && left < 0 {
				left = one.b1
			}
			if one.a2 >= b {
				end = one.b2
			}
		}
		if left < 0 && one.a1 >= a {
			left = a + shift
		}
		if end < 0 && one.a1 >= b {
			end = b + shift
		}
		shift = one.b2 - one.a2
	}
	if left < 0 {
		left = a + shift
	}
	if end < 0 {
		end = b + shift
	}
	return left, max(left, end), touched
}

func first(list []token, at int) int {
	i, _ := slices.BinarySearchFunc(list, at, func(t token, at int) int { return cmp.Compare(t.at, at) })
	return i
}

func between(list []token, from, to, size int) span {
	out := span{0, size}
	if from > 0 {
		out.from = list[from-1].end()
	}
	if to < len(list) {
		out.to = list[to].at
	}
	return out
}
