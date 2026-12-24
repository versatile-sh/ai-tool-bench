package tide

import (
	"math"
	"sort"
	"time"
)

// step is how far apart the times are that Above looks at. A smaller step gives more exact spans and costs
// more time. With one minute, a whole day is about 1,440 calls of Height.
const step = time.Minute

// Height returns the height of the water at a time, in metres. Between two events it follows half a cosine
// wave, because the water moves slowly just after high or low water and fastest halfway between them. At the
// time of an event you get exactly the height from the table.
//
// We compared this with the gauge in Saltby for 30 days. The biggest difference was 0.23 metres. For harbours
// with a double high water the curve is wrong.
//
// Before the first event and after the last one Height returns ErrRange.
func (t *Table) Height(at time.Time) (float64, error) {
	i := sort.Search(len(t.events), func(i int) bool { return t.events[i].At.After(at) })
	// The last event has no successor, so it has to be handled here.
	if i > 0 && at.Equal(t.events[i-1].At) {
		return t.events[i-1].Metres, nil
	}
	if i == 0 || i == len(t.events) {
		return 0, ErrRange
	}
	return between(t.events[i-1], t.events[i], at), nil
}

// between is the cosine. part goes from 0 at the first event to 1 at the second.
func between(a, b Event, at time.Time) float64 {
	part := float64(at.Sub(a.At)) / float64(b.At.Sub(a.At))
	return (a.Metres+b.Metres)/2 + (a.Metres-b.Metres)/2*math.Cos(math.Pi*part)
}

// Span is a stretch of time. From and To both belong to it.
type Span struct {
	From, To time.Time
}

// Above returns the spans between from and to in which the water is at least metres high. A skipper can use
// it to find out when to leave.
//
// It checks the water once a minute, starting at from. A span can therefore start up to a minute late and end
// up to a minute early. It's never longer than it should be, which is the safe way to be wrong.
//
// If the water never gets that high, you get an empty list and not nil. If from or to is outside the table,
// you get ErrRange.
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
		// Extend the last span only if the minute before was high enough too.
		if n := len(spans); n > 0 && spans[n-1].To.Equal(at.Add(-step)) {
			spans[n-1].To = at
		} else {
			spans = append(spans, Span{at, at})
		}
	}
	return spans, nil
}
