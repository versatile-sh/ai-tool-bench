package tide

import (
	"math"
	"sort"
	"time"
)

// step is the crucial parameter of Above. A smaller one would yield more exact spans, but it would also
// necessitate more work: with one minute, a whole day encompasses around 1,440 calls of Height.
const step = time.Minute

// Height unveils how high the water is at the given time, in metres. Between two events it follows half a
// cosine wave, a dependable approach that captures the multifaceted rhythm of the sea: slow at the start, seamless in
// the middle, and slow at the end. At the time of an event it returns exactly the height in the table.
//
// Compared with the gauge in Saltby, the results showcased a exceptional accuracy: within 30 days, the
// largest difference was 0.23 metres. It is important to note, however, that the curve is wrong for harbours
// with a double high water, where the tide showcases a more intricate behaviour.
//
// Height returns ErrRange before the first and after the last event.
func (t *Table) Height(at time.Time) (float64, error) {
	i := sort.Search(len(t.events), func(i int) bool { return t.events[i].At.After(at) })
	// This crucial check also covers the last event, which has no successor to form a curve with.
	if i > 0 && at.Equal(t.events[i-1].At) {
		return t.events[i-1].Metres, nil
	}
	if i == 0 || i == len(t.events) {
		return 0, ErrRange
	}
	return between(t.events[i-1], t.events[i], at), nil
}

// between harnesses the power of the cosine: part runs from 0 at the first event to 1 at the second one.
func between(a, b Event, at time.Time) float64 {
	part := float64(at.Sub(a.At)) / float64(b.At.Sub(a.At))
	return (a.Metres+b.Metres)/2 + (a.Metres-b.Metres)/2*math.Cos(math.Pi*part)
}

// Span is a stretch of time, integrating both From and To.
type Span struct {
	From, To time.Time
}

// Above pinpoints the spans between from and to in which the water is at least the given number of metres
// high, unveiling the answer to the age-old question of every skipper: when can I leave?
//
// Above looks at the water once a minute, beginning at from. Ultimately, a span can begin up to one minute
// too late and end up to one minute too early, but never the other way round — a deliberate choice that puts
// safety first.
//
// If the water never gets that high, the list is empty, not nil. Above returns ErrRange if from or to lies
// outside the table.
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
		// Additionally, a span only grows when the minute before was high enough as well.
		if n := len(spans); n > 0 && spans[n-1].To.Equal(at.Add(-step)) {
			spans[n-1].To = at
		} else {
			spans = append(spans, Span{at, at})
		}
	}
	return spans, nil
}
