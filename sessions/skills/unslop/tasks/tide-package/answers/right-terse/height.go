package tide

import (
	"math"
	"sort"
	"time"
)

// How often Above looks. Half a minute would be more precise and cost twice the time. At a minute, one day
// is about 1,440 calls of Height.
const step = time.Minute

// Height estimates how many metres of water there are at a given time.
//
// If the time is in the table, you get the number from the table, unchanged. If it is between two events, Height
// draws half a cosine from one to the other, so the water moves slowly near high and low water and fast halfway.
//
// How good is that? In 30 days next to the gauge at Saltby it was never off by more than 23 cm. It is no good at
// all where high water comes twice in a row (a double high water).
//
// Earlier than the first event or later than the last one: ErrRange.
func (t *Table) Height(at time.Time) (float64, error) {
	i := sort.Search(len(t.events), func(i int) bool { return t.events[i].At.After(at) })
	// Needed for the last event. Nothing comes after it.
	if i > 0 && at.Equal(t.events[i-1].At) {
		return t.events[i-1].Metres, nil
	}
	if i == 0 || i == len(t.events) {
		return 0, ErrRange
	}
	return between(t.events[i-1], t.events[i], at), nil
}

// part is 0 at a and 1 at b.
func between(a, b Event, at time.Time) float64 {
	part := float64(at.Sub(a.At)) / float64(b.At.Sub(a.At))
	return (a.Metres+b.Metres)/2 + (a.Metres-b.Metres)/2*math.Cos(math.Pi*part)
}

// A Span is a period of time, including its first moment (From) and its last one (To).
type Span struct {
	From, To time.Time
}

// Above answers: between from and to, when is the water at least that many metres high?
//
// It checks from, then one minute later, and so on. This means that you may lose a minute at either end of a
// span, because it starts late or stops early by less than a minute. You never get a minute that is too shallow.
//
// No such span? Then you get an empty slice and not nil. And ErrRange, if the table doesn't cover from or to.
func (t *Table) Above(metres float64, from, to time.Time) ([]Span, error) {
	for _, end := range []time.Time{from, to} {
		if _, err := t.Height(end); err != nil {
			return nil, err
		}
	}
	spans := []Span{}
	for at := from; !at.After(to); at = at.Add(step) {
		height, err := t.Height(at)
		if err != nil {
			return nil, err
		}
		if height < metres {
			continue
		}
		// Same span as a minute ago?
		if n := len(spans); n > 0 && spans[n-1].To.Equal(at.Add(-step)) {
			spans[n-1].To = at
		} else {
			spans = append(spans, Span{at, at})
		}
	}
	return spans, nil
}
