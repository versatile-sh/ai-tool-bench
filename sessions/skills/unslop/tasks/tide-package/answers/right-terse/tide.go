// Package tide tells you when the tide turns in a harbour, and how high the water is until then. It works from
// a tide table in a text file.
//
// NOT FOR NAVIGATION: a table can't know about wind or air pressure. Together they move the water by more than
// 0.5 m.
//
// Every time is UTC. Every height counts in metres from chart datum upwards.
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

// Kind is Low or High.
type Kind int

const (
	// Low water, written as L.
	Low Kind = iota
	// High water, written as H.
	High
)

// An Event is one high or low water. If Metres is below zero, the sea has dropped under chart datum.
type Event struct {
	At     time.Time
	Metres float64
	Kind   Kind
}

// A Table is one harbour with its events. Nothing changes a Table once Parse has made it, so you can share it
// between goroutines and don't need a mutex.
type Table struct {
	harbour string
	events  []Event
}

var (
	// ErrFormat: Parse did not understand a line. See the message for the line number.
	ErrFormat = errors.New("tide: bad line")
	// ErrRange: the table does not reach that far, and we would rather say so than make something up.
	ErrRange = errors.New("tide: outside the table")
)

const layout = "2006-01-02 15:04"

// Parse reads a tide table. Line 1 names the harbour. After that there is one event per line:
//
//	2026-03-05 04:12 H 3.84
//
// which is date, time, H or L, metres. Blank lines are fine, and so are comments (they start with #).
//
// You get ErrFormat if the lines aren't sorted by time, if two high waters or two low waters follow each other,
// or if there are fewer than two events. bufio.Scanner sets one more limit: beyond 64 KB per line you get its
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
				// Next and Height do a binary search, so unsorted events must not get in.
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

// Harbour is the name from line 1.
func (t *Table) Harbour() string { return t.harbour }

// Next looks for the first high or low water strictly later than after. If there isn't one, you get ErrRange.
//
// It is a binary search over roughly 1,410 events if your table covers a year.
func (t *Table) Next(kind Kind, after time.Time) (Event, error) {
	i := sort.Search(len(t.events), func(i int) bool { return t.events[i].At.After(after) })
	for ; i < len(t.events); i++ {
		if t.events[i].Kind == kind {
			return t.events[i], nil
		}
	}
	return Event{}, ErrRange
}
