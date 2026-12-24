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

type Kind int

const (
	Low Kind = iota
	High
)

type Event struct {
	At     time.Time
	Metres float64
	Kind   Kind
}

type Table struct {
	harbour string
	events  []Event
}

var (
	ErrFormat = errors.New("tide: bad line")
	ErrRange  = errors.New("tide: outside the table")
)

const layout = "2006-01-02 15:04"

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

func (t *Table) Harbour() string { return t.harbour }

func (t *Table) Next(kind Kind, after time.Time) (Event, error) {
	i := sort.Search(len(t.events), func(i int) bool { return t.events[i].At.After(after) })
	for ; i < len(t.events); i++ {
		if t.events[i].Kind == kind {
			return t.events[i], nil
		}
	}
	return Event{}, ErrRange
}
