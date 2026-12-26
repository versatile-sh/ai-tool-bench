package session

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const gateDied = "the gate to the model had ended in this round or before it"

type ending struct {
	lost     bool
	since    time.Time
	answered time.Time
}

func (e *ending) read(raw []byte) {
	var line stamped
	if json.Unmarshal(raw, &line) != nil {
		return
	}
	at := line.WrittenAt
	if at.IsZero() {
		at = line.Timestamp
	}
	switch {
	case line.Type == "system" && line.Subtype == "api_retry" && line.RetryAfter == nil, line.Type == "result" && line.lost():
		if !e.lost {
			e.lost, e.since = true, at
		}
	case line.Type == "assistant" && line.Message.Model != "<synthetic>":
		e.lost, e.answered = false, at
	case line.Type == "result":
		e.lost = false
	}
}

func (row *Row) ending(dir string) (out ending, err error) {
	if row.Stream == "" {
		return out, nil
	}
	file, err := os.Open(filepath.Join(dir, row.Stream))
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	plain, err := gzip.NewReader(file)
	if err != nil {
		return out, err
	}
	for lines := bufio.NewReader(plain); ; {
		raw, err := lines.ReadBytes('\n')
		out.read(raw)
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return out, err
		}
	}
}

func (r *Recording) leaveOut(dir string) error {
	for i := range r.Starts {
		if len(r.Starts[i].Refused) == 0 || !r.failedUnseen(i+1) {
			continue
		}
		if err := r.leaveOutAfterDeath(dir, i+1); err != nil {
			return err
		}
	}
	return nil
}

func (r *Recording) failedUnseen(start int) bool {
	for i := range r.Sessions {
		if row := &r.Sessions[i]; row.Start == start && (row.Status == AgentError || row.Status == TimedOut) {
			return true
		}
	}
	return false
}

func (r *Recording) leaveOutAfterDeath(dir string, start int) error {
	ends, answered, died := map[int]ending{}, time.Time{}, time.Time{}
	for i := range r.Sessions {
		row := &r.Sessions[i]
		if row.Start != start {
			continue
		}
		end, err := row.ending(dir)
		if err != nil {
			return err
		}
		if end.answered.After(answered) {
			answered = end.answered
		}
		if end.lost && row.Status != APIError {
			ends[i] = end
			if died.IsZero() || end.since.Before(died) {
				died = end.since
			}
		}
	}
	if died.IsZero() {
		return nil
	}
	hit, size := map[round]bool{}, map[round]int{}
	for i := range r.Sessions {
		row := &r.Sessions[i]
		if row.Start != start {
			continue
		}
		began, err := time.Parse(time.RFC3339, row.TogetherSince)
		if err != nil {
			return err
		}
		size[row.round()]++
		_, lost := ends[i]
		stopped := began.Add(time.Duration(row.StartDelayMS+row.WallMS) * time.Millisecond)
		if lost || began.After(died) || (row.Status == TimedOut && stopped.After(answered)) {
			hit[row.round()] = true
		}
	}
	whole := true
	for i := range r.Sessions {
		row := &r.Sessions[i]
		if row.Start != start {
			continue
		}
		whole = whole && size[row.round()] == len(r.Commands.Keys())
		if _, lost := ends[i]; lost {
			row.Status, row.Detail, row.Finished, row.Passed = APIError, networkLost, false, false
			row.ChargedUSD = dearest(row.CostUSD, row.ReportedCostUSD)
		}
		if hit[row.round()] {
			row.LeftOut = gateDied
			for _, part := range row.parts() {
				part.SameTime = false
			}
		}
	}
	if whole && start == len(r.Starts) {
		r.ReservedUSD = 0
	}
	return nil
}

func dearest(prices ...*float64) float64 {
	most := 0.0
	for _, usd := range prices {
		if usd != nil {
			most = max(most, *usd)
		}
	}
	return most
}

func (r *Recording) repairs(arms []Arm) string {
	var out strings.Builder
	rounds, sessions := map[round]bool{}, 0
	for i := range r.Sessions {
		if row := &r.Sessions[i]; row.LeftOut != "" {
			rounds[row.round()] = true
			sessions++
		}
	}
	if sessions > 0 {
		fmt.Fprintf(&out, " Rounds recorded again on every side, because the program that leads the sessions to the model had ended: %d, with %d sessions.", len(rounds), sessions)
	}
	again := []string{}
	for _, arm := range arms {
		n, most := 0, 0
		for i := range r.Sessions {
			if row := &r.Sessions[i]; row.Arm == arm.Name && row.Installs > 1 {
				n++
				most = max(most, row.Installs)
			}
		}
		if n > 0 {
			again = append(again, fmt.Sprintf("%s before %d sessions, with at most %d tries", arm.Name, n, most))
		}
	}
	if len(again) > 0 {
		fmt.Fprintf(&out, " Installing a side failed at first and began again from a clean state: %s.", strings.Join(again, ", "))
	}
	return out.String()
}
