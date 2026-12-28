package session

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

func TestWhenTheGateEndsTheRoundStopsAtOnceAndIsRecordedAgain(t *testing.T) {
	s := newStage()
	r := recorder(t, s, 2, 100)
	gone, once := make(chan struct{}), sync.Once{}
	r.gone = gone
	r.Engine = func(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
		if !strings.Contains(command, startLine) || box.Env["ARM"] == "one" {
			return s.run(ctx, box, command, line)
		}
		line(time.Second, []byte(startLine))
		line(2*time.Second, []byte(`{"event":"usage","id":"1","model":"m","tokens":{"input":100000}}`))
		once.Do(func() { close(gone) })
		<-ctx.Done()
		return 0, ctx.Err()
	}
	begun := time.Now()
	rec, err := r.Record(t.Context())
	if !errors.Is(err, ErrGate) || time.Since(begun) > 20*time.Second {
		t.Fatalf("the recorder ended with %v after %s", err, time.Since(begun))
	}
	if n := len(rec.Comparable()); n != 0 || rec.ReservedUSD != 0 {
		t.Errorf("%d sessions of a broken round count, and $%.2f are held", n, rec.ReservedUSD)
	}
	for i := range rec.Sessions {
		if row := &rec.Sessions[i]; row.Run != 1 || (row.Arm != "one" && (row.Status != APIError || row.ChargedUSD >= r.Plan.MaxSessionUSD)) {
			t.Errorf("run %d of %s is %s and counts $%.2f", row.Run, row.Arm, row.Status, row.ChargedUSD)
		}
	}
	r.gone, r.Engine = nil, s.run
	rec = record(t, r)
	for _, row := range rec.Comparable() {
		if want := map[int]int{1: 2, 2: 1}[row.Run]; row.Attempt != want {
			t.Errorf("run %d compares attempt %d", row.Run, row.Attempt)
		}
	}
	if n := len(rec.Comparable()); n != 6 || rec.LostUSD != 0 {
		t.Errorf("%d sessions count, $%.2f are lost", n, rec.LostUSD)
	}
}

func TestASideIsInstalledAgainFromACleanStateFiveTimesAtTheMost(t *testing.T) {
	for _, fails := range []int{2, 5} {
		s, mu, tries := newStage(), sync.Mutex{}, 0
		r := recorder(t, s, 1, 100)
		r.Engine = func(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
			if !strings.Contains(command, "mkdir /work/home") || box.Env["ARM"] != "two" {
				return s.run(ctx, box, command, line)
			}
			mu.Lock()
			defer mu.Unlock()
			if _, err := os.Stat(filepath.Join(box.Work, "left")); err == nil {
				t.Error("a try found what the one before it had left")
			}
			if tries++; tries <= fails {
				line(0, []byte("log 0 notes wait for the next session"))
				return 1, os.WriteFile(filepath.Join(box.Work, "left"), nil, 0o600)
			}
			return s.run(ctx, box, command, line)
		}
		rec, err := r.Record(t.Context())
		if fails == mostInstalls {
			if err == nil || !strings.Contains(err.Error(), "0 notes wait") || tries != mostInstalls {
				t.Errorf("after %d tries: %v", tries, err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rec.Sessions {
			if want := map[string]int{"two": 3}[row.Arm]; row.Installs != want {
				t.Errorf("%s was installed %d times", row.Arm, row.Installs)
			}
		}
		if said := rec.repairs(r.Plan.Arms); !strings.Contains(said, "two before 1 sessions, with at most 3 tries") {
			t.Errorf("the page says %q", said)
		}
	}
}

func TestRoundsAfterTheEndOfAGateAreLeftOutOnEverySide(t *testing.T) {
	const (
		answer = `{"type":"assistant","message":{"model":"m","id":"1"},"timestamp":"2026-01-01T00:00:10Z"}`
		good   = answer + "\n" + `{"type":"result","subtype":"success"}`
		lost   = `{"type":"system","subtype":"api_retry","error_status":null,"written_at":"2026-01-01T00:30:20Z"}` + "\n" + `{"type":"result","is_error":true,"api_error":"connection_failed"}`
	)
	type session struct {
		run, start int
		arm, since string
		status     Status
		stream     string
		wall       int64
	}
	sessions := []session{
		{1, 1, "a", "2026-01-01T00:00:00Z", Ended, good, 11_000},
		{1, 1, "b", "2026-01-01T00:00:00Z", AgentError, good, 11_000},
		{2, 1, "a", "2026-01-01T00:00:05Z", Ended, good, 11_000},
		{2, 1, "b", "2026-01-01T00:00:05Z", TimedOut, answer, 900_000},
		{3, 1, "a", "2026-01-01T00:30:00Z", AgentError, lost, 60_000},
		{3, 1, "b", "2026-01-01T00:30:00Z", AgentError, lost, 60_000},
		{4, 2, "a", "2026-01-01T01:00:00Z", Ended, good, 11_000},
		{4, 2, "b", "2026-01-01T01:00:00Z", TimedOut, answer, 900_000},
	}
	dir := t.TempDir()
	rec := &Recording{ReservedUSD: 3, Starts: []Opening{{Refused: map[string]int{"x:443": 1}}, {Refused: map[string]int{"x:443": 1}}}}
	for _, arm := range []string{"a", "b"} {
		rec.Commands.Set(arm, ArmCommands{})
	}
	for _, s := range sessions {
		row := Row{Task: "job", Arm: s.arm, Run: s.run, Attempt: 1, Start: s.start, TogetherSince: s.since, Status: s.status, SameTime: true, ChargedUSD: 1.5, Timeline: Timeline{WallMS: s.wall}}
		var packed bytes.Buffer
		zip := gzip.NewWriter(&packed)
		_, err := zip.Write([]byte(s.stream + "\n"))
		row.Stream = row.folder() + "/stream.jsonl.gz"
		path := filepath.Join(dir, row.Stream)
		if err := errors.Join(err, zip.Close(), os.MkdirAll(filepath.Dir(path), 0o750), os.WriteFile(path, packed.Bytes(), 0o600)); err != nil {
			t.Fatal(err)
		}
		rec.Sessions = append(rec.Sessions, row)
	}
	for range 2 {
		if err := rec.leaveOut(dir); err != nil {
			t.Fatal(err)
		}
		for i := range rec.Sessions {
			row := &rec.Sessions[i]
			out, dead := row.Run == 2 || row.Run == 3, row.Run == 3
			if row.SameTime == out || (row.LeftOut != "") != out || (row.Status == APIError) != dead || (row.ChargedUSD == 0) != dead {
				t.Errorf("run %d of %s: same time %t, %q, %s, $%.2f", row.Run, row.Arm, row.SameTime, row.LeftOut, row.Status, row.ChargedUSD)
			}
		}
	}
	if rec.ReservedUSD != 3 {
		t.Error("money that a later start holds was dropped")
	}
	if said := rec.repairs(nil); !strings.Contains(said, "had ended: 2, with 4 sessions") {
		t.Errorf("the page says %q", said)
	}
	rec.Sessions, rec.Starts = rec.Sessions[4:6], rec.Starts[:1]
	for i := range rec.Sessions {
		rec.Sessions[i].Status = AgentError
	}
	if err := rec.leaveOut(dir); err != nil || rec.ReservedUSD != 0 {
		t.Errorf("$%.2f are held for sessions that never reached the model: %v", rec.ReservedUSD, err)
	}
}

func TestARequestThatReachedNoServerIsAFaultOfTheMachine(t *testing.T) {
	retry := func(status string) string {
		return `{"type":"system","subtype":"api_retry","error_status":` + status + `}`
	}
	const (
		answer = `{"type":"assistant","message":{"model":"m","id":"1"}}`
		good   = `{"type":"result","subtype":"success"}`
	)
	for name, c := range map[string]struct {
		lines []string
		lost  bool
	}{
		"no network at the end":  {[]string{answer, `{"type":"result","is_error":true,"api_error_status":null,"api_error":"connection_failed"}`}, true},
		"still asking":           {[]string{answer, good, retry("null")}, true},
		"it came back":           {[]string{retry("null"), answer, good}, false},
		"the server was full":    {[]string{answer, retry("529")}, false},
		"another kind of error":  {[]string{answer, `{"type":"result","is_error":true,"api_error":"max_output_tokens"}`}, false},
		"stopped while it wrote": {[]string{answer}, false},
	} {
		events := []Event{}
		for _, line := range c.lines {
			events = append(events, ClaudeCode([]byte(line))...)
		}
		if got := Summarise(events, 1).Lost; got != c.lost {
			t.Errorf("%s: lost is %t", name, got)
		}
	}
}

func TestARehearsalWithoutALogStopsWithTheReason(t *testing.T) {
	s := newStage()
	r := recorder(t, s, 1, 100)
	r.Log = nil
	r.Engine = func(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
		if strings.Contains(command, "mkdir /work/home") {
			line(0, []byte("log 0 notes wait for the next session"))
			return 1, nil
		}
		return s.run(ctx, box, command, line)
	}
	if err := r.Rehearse(t.Context(), r.Plan.Queue[0]); err == nil || !strings.Contains(err.Error(), "0 notes wait") {
		t.Errorf("the rehearsal ended with %v", err)
	}
}
