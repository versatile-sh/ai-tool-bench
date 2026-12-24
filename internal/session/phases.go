package session

import (
	"cmp"
	"slices"
)

// Phases divides the whole time of a session; the first four parts add up to it.
type Phases struct {
	WaitingMS int64
	// WorkingMS is the model reasoning and writing. The end of reasoning is unknown: a text after it often comes all at once.
	WorkingMS int64
	ToolMS    int64
	RestMS    int64
	// ThinkingMS is the most of WorkingMS that can have been reasoning.
	ThinkingMS int64
}

type span struct{ from, to int64 }

// Phases gives each moment of a session that lasted wall milliseconds to one phase; while the model answers, no tool counts.
func (t *Trace) Phases(wall int64) Phases {
	out, model, last := Phases{}, []span{}, min(t.EndMS, wall)
	inside := func(at, from int64) int64 { return min(max(at, from), last) }
	for i, ask := range t.Requests {
		if ask.Helper {
			continue
		}
		from := inside(ask.AtMS, 0)
		if len(ask.Blocks) == 0 {
			to := inside(t.next(i), from)
			out.WaitingMS += to - from
			model = append(model, span{from, to})
			continue
		}
		at := inside(ask.begins(), from)
		out.WaitingMS += at - from
		for _, block := range ask.Blocks {
			to := inside(block.EndMS, at)
			out.WorkingMS += to - at
			if block.Kind == thinking {
				start := at
				if block.ThinkingMS != nil {
					start = inside(block.EndMS-*block.ThinkingMS, at)
				}
				out.ThinkingMS += to - start
			}
			at = to
		}
		model = append(model, span{from, at})
	}
	tools := []span{}
	for _, use := range t.Tools {
		if !use.Helper {
			from := inside(use.StartMS, 0)
			tools = append(tools, span{from, inside(use.EndMS, from)})
		}
	}
	answering := length(model)
	out.ToolMS = length(append(tools, model...)) - answering
	out.RestMS = wall - out.WaitingMS - out.WorkingMS - out.ToolMS
	return out
}

func (p Phases) plus(o Phases) Phases {
	return Phases{p.WaitingMS + o.WaitingMS, p.WorkingMS + o.WorkingMS, p.ToolMS + o.ToolMS, p.RestMS + o.RestMS, p.ThinkingMS + o.ThinkingMS}
}

func (t *Trace) next(i int) int64 {
	for _, later := range t.Requests[i+1:] {
		if !later.Helper {
			return later.AtMS
		}
	}
	return t.EndMS
}

func (a Ask) begins() int64 {
	first := a.Blocks[0]
	if first.Kind == thinking && first.ThinkingMS != nil {
		return first.EndMS - *first.ThinkingMS
	}
	if a.FirstTokenMS == nil {
		return first.EndMS
	}
	return min(first.EndMS, max(a.AtMS, a.RetryMS)+*a.FirstTokenMS)
}

func length(spans []span) int64 {
	ordered := slices.SortedFunc(slices.Values(spans), func(a, b span) int { return cmp.Compare(a.from, b.from) })
	total, reached := int64(0), int64(0)
	for _, one := range ordered {
		if one.to > reached {
			total += one.to - max(one.from, reached)
			reached = one.to
		}
	}
	return total
}

// Following counts the blocks of one kind that come right after reasoning, and those of them that were there at once.
type Following struct{ All, AtOnce int }

func (t *Trace) following(kind string) (out Following) {
	const once = 50
	for _, ask := range t.Requests {
		for i, block := range ask.Blocks {
			if i == 0 || ask.Helper || block.Kind != kind || ask.Blocks[i-1].Kind != thinking {
				continue
			}
			out.All++
			if block.EndMS-ask.Blocks[i-1].EndMS <= once {
				out.AtOnce++
			}
		}
	}
	return out
}

func (t *Trace) notes() (n int) {
	for _, ask := range t.Requests {
		for _, block := range ask.Blocks {
			if block.Kind == note {
				n++
			}
		}
	}
	return n
}

// ThinkingCalls counts the requests whose answer has at least one block of reasoning.
func (t *Trace) ThinkingCalls() int {
	n := 0
	for _, ask := range t.Requests {
		if slices.ContainsFunc(ask.Blocks, func(b Piece) bool { return b.Kind == thinking }) {
			n++
		}
	}
	return n
}
