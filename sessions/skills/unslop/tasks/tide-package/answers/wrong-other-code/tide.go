// Package tide reads the tide table of a harbour, finds the next high or low water, and calculates the height
// of the water in between.
//
// All times are in UTC. All heights are in metres above chart datum.
//
// Do not use this package for navigation. It knows nothing about wind and air pressure, and they can shift the
// water by more than half a metre.
package tide

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Kind says whether an event is high or low water.
type Kind int

// The two kinds of events.
const (
	// Low is low water, an L in the file.
	Low Kind = iota
	// High is high water, an H in the file.
	High
)

// Event is one entry of a table. Metres is negative when the water falls below chart datum.
type Event struct {
	At     time.Time
	Metres float64
	Kind   Kind
}

// Table contains the events of one harbour. It never changes after Parse, so several goroutines can use it at the
// same time without a lock.
type Table struct {
	harbour string
	events  []Event
}

var (
	// ErrFormat means that a line could not be read. The message contains the number of the line.
	ErrFormat = errors.New("tide: bad line")
	// ErrRange means that the answer lies outside the table. This package does not guess what happens before the
	// first or after the last event.
	ErrRange = errors.New("tide: outside the table")
)

const layout = "2006-01-02 15:04"

// Parse reads a table. The first line is the name of the harbour. Every other line is one event with a date, a
// time, H or L, and a height:
//
//	2026-03-05 04:12 H 3.84
//
// Empty lines and lines that begin with # are skipped.
//
// The events must be in the order of their time, and high and low water must alternate. If not, Parse returns
// ErrFormat. A table needs at least two events. Parse uses a bufio.Scanner, so a line of more than 64 KB gives
// bufio.ErrTooLong.
func Parse(r io.Reader) (*Table, error) {
	t := &Table{}
	lines := bufio.NewScanner(r)
	for n := 1; lines.Scan(); n++ {
		line := strings.TrimSpace(lines.Text())
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case t.harbour == "":
			t.harbour = line
		default:
			e, err := event(line)
			if err == nil && len(t.events) > 0 {
				// The binary search in Next and Height only works if the events are in order.
				err = follows(t.events[len(t.events)-1], e)
			}
			if err != nil {
				return nil, fmt.Errorf("%w %d: %v", ErrFormat, n, err)
			}
			t.events = append(t.events, e)
		}
	}
	if err := lines.Err(); err != nil {
		return nil, err
	}
	if len(t.events) < 2 {
		return nil, fmt.Errorf("%w: a table needs two events", ErrFormat)
	}
	return t, nil
}

func event(line string) (Event, error) {
	fields := strings.Fields(line)
	if len(fields) != 4 {
		return Event{}, errors.New("want a date, a time, H or L, and a height")
	}
	at, err := time.Parse(layout, fields[0]+" "+fields[1])
	if err != nil {
		return Event{}, err
	}
	metres, err := strconv.ParseFloat(fields[3], 64)
	if err != nil {
		return Event{}, err
	}
	switch fields[2] {
	case "H":
		return Event{at, metres, High}, nil
	case "L":
		return Event{at, metres, Low}, nil
	}
	return Event{}, fmt.Errorf("unknown kind %q", fields[2])
}

func follows(last, next Event) error {
	switch {
	case !next.At.After(last.At):
		return errors.New("not later than the line before")
	case next.Kind == last.Kind:
		return errors.New("the same kind as the line before")
	}
	return nil
}

// Harbour returns the name in the first line of the file.
func (t *Table) Harbour() string { return t.harbour }

// Next returns the first event of a kind after the given time. An event at exactly that time does not count.
//
// Next uses a binary search, because the table of a whole year has around 1,410 events. It returns ErrRange if
// no event of this kind follows.
func (t *Table) Next(kind Kind, after time.Time) (Event, error) {
	i := sort.Search(len(t.events), func(i int) bool { return !t.events[i].At.Before(after) })
	for ; i < len(t.events); i++ {
		if t.events[i].Kind == kind {
			return t.events[i], nil
		}
	}
	return Event{}, ErrRange
}
