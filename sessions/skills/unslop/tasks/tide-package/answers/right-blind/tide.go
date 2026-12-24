// Package tide works with the tide table of a harbour. It reads the table, finds the next high or low water,
// and tells you how high the water is in between.
//
// All times are in UTC. All heights are in metres above chart datum.
//
// Don't use it for navigation. It doesn't know about wind and air pressure, and they can move the water by
// more than half a metre.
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

// Kind says whether an event is a high or a low water.
type Kind int

const (
	// Low is low water, written as L in the file.
	Low Kind = iota
	// High is high water, written as H in the file.
	High
)

// Event is one line of the table: a time, a height in metres and a kind. The height is negative if the water
// falls below chart datum.
type Event struct {
	At     time.Time
	Metres float64
	Kind   Kind
}

// Table has the events of one harbour. Nothing changes it after Parse, so goroutines can share it without a
// lock.
type Table struct {
	harbour string
	events  []Event
}

var (
	// ErrFormat means that a line couldn't be read. The message has the number of the line.
	ErrFormat = errors.New("tide: bad line")
	// ErrRange means that the answer isn't in the table. The package doesn't guess what happens before the
	// first event or after the last one.
	ErrRange = errors.New("tide: outside the table")
)

const layout = "2006-01-02 15:04"

// Parse reads a table. The first line is the name of the harbour. Every other line is an event with a date, a
// time, H or L, and a height:
//
//	2026-03-05 04:12 H 3.84
//
// Empty lines are skipped, and so are lines that start with #.
//
// The events have to be sorted by time, and high and low water have to alternate. If not, you get ErrFormat.
// You also need at least two events. Parse reads with a bufio.Scanner, so a line longer than 64 KB gives you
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
				// Next and Height use a binary search, so the order has to be right.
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

// Harbour returns the name from the first line of the file.
func (t *Table) Harbour() string { return t.harbour }

// Next returns the first event of the given kind after a time. An event at exactly that time doesn't count.
//
// It uses a binary search, so it's fast even with a whole year in the table (about 1,410 events). If there is
// no such event any more, it returns ErrRange.
func (t *Table) Next(kind Kind, after time.Time) (Event, error) {
	i := sort.Search(len(t.events), func(i int) bool { return t.events[i].At.After(after) })
	for ; i < len(t.events); i++ {
		if t.events[i].Kind == kind {
			return t.events[i], nil
		}
	}
	return Event{}, ErrRange
}
