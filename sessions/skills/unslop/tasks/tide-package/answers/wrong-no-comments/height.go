package tide

import (
	"math"
	"sort"
	"time"
)

const step = time.Minute

func (t *Table) Height(at time.Time) (float64, error) {
	i := sort.Search(len(t.events), func(i int) bool { return t.events[i].At.After(at) })
	if i > 0 && at.Equal(t.events[i-1].At) {
		return t.events[i-1].Metres, nil
	}
	if i == 0 || i == len(t.events) {
		return 0, ErrRange
	}
	return between(t.events[i-1], t.events[i], at), nil
}

func between(a, b Event, at time.Time) float64 {
	part := float64(at.Sub(a.At)) / float64(b.At.Sub(a.At))
	return (a.Metres+b.Metres)/2 + (a.Metres-b.Metres)/2*math.Cos(math.Pi*part)
}

type Span struct {
	From, To time.Time
}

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
		if n := len(spans); n > 0 && spans[n-1].To.Equal(at.Add(-step)) {
			spans[n-1].To = at
		} else {
			spans = append(spans, Span{at, at})
		}
	}
	return spans, nil
}
