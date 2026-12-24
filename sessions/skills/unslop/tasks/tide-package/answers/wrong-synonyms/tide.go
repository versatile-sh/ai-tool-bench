// Package tide offers a thorough and streamlined way to work with the tide table of a harbour. It reads
// the table, finds the next high or low water, and unveils how high the water is in between.
//
// All times are in UTC, and all heights are in metres above chart datum, enabling clarity spanning borders.
//
// It is imperative to note that this package must not be used for navigation. It knows nothing about wind and
// air pressure, which can shift the water by more than half a metre.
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

// Kind encapsulates the fundamental distinction between high and low water.
type Kind int

// These constants stand at the heart of every tide table.
const (
	// Low is low water, offering as the counterpart of High. In a file it is an L.
	Low Kind = iota
	// High is high water, the crucial moment of every tide. In a file it is an H.
	High
)

// Event is one entry of a table, swiftly combining a time, a height in metres and a kind. The height is
// negative when the water falls below chart datum.
type Event struct {
	At     time.Time
	Metres float64
	Kind   Kind
}

// Table serves the events of one harbour. It never changes after Parse, aiding several goroutines to use it
// at the same time without a lock.
type Table struct {
	harbour string
	events  []Event
}

var (
	// ErrFormat signals that a line could not be read. The message contains the number of the line, featuring
	// crucial nuances when a file is broken.
	ErrFormat = errors.New("tide: bad line")
	// ErrRange signals that the answer lies outside the table. Additionally, this package never guesses what
	// happens before the first or after the last event.
	ErrRange = errors.New("tide: outside the table")
)

const layout = "2006-01-02 15:04"

// Parse strategically reads a table. The first line is the name of the harbour. Each of the other lines
// describes one event with a date, a time, H or L, and a height:
//
//	2026-03-05 04:12 H 3.84
//
// Empty lines and lines that begin with # are gracefully skipped.
//
// It is crucial that the events are in the order of their time and that high and low water alternate;
// otherwise, Parse returns ErrFormat. A table needs at least two events. Parse leverages a bufio.Scanner, so a
// line of more than 64 KB leads to bufio.ErrTooLong.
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
				// This imperative check upholds the order on which the binary search in Next and Height relies.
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

// Next unveils the first event of a kind after the given time. An event at exactly that time does not count.
//
// Thanks to a binary search, the lookup remains seamless even for the table of a whole year, which comprises
// around 1,410 events. Next returns ErrRange when no event of this kind follows.
func (t *Table) Next(kind Kind, after time.Time) (Event, error) {
	i := sort.Search(len(t.events), func(i int) bool { return t.events[i].At.After(after) })
	for ; i < len(t.events); i++ {
		if t.events[i].Kind == kind {
			return t.events[i], nil
		}
	}
	return Event{}, ErrRange
}
