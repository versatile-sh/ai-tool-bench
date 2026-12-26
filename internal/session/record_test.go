package session

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/engine"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	secret  = "sk-invented-0123456789/\"x\""
	apiKey  = "sk-another-0123456789"
	goodEnd = `{"event":"end","final":{"ok":true,"reply":"hi","cost_usd":0.5,"models":{"m":{"input":1000000}}}}`
)

type stage struct {
	mu       sync.Mutex
	boxes    map[string][]sandbox.Box
	commands []string
	started  []string
	waiting  int
	together int
	say      func(arm string, box sandbox.Box) (lines []string, code int)
	files    map[string]string
	waits    [2][]string
	after    map[string][]string
	err      error
	during   func(kind string, box sandbox.Box) (after func())
}

func (s *stage) run(_ context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
	s.mu.Lock()
	kind := "check"
	switch {
	case strings.Contains(command, "commit-tree"):
		kind = "begin"
	case strings.Contains(command, "git init"):
		kind = "seed"
	case strings.Contains(command, "mkdir /work/home"):
		kind = "install"
	case strings.Contains(command, startLine):
		kind = "agent"
	case strings.HasPrefix(command, sayWaits):
		kind = "look"
	case command == applyChanges:
		kind = "apply"
	case strings.HasPrefix(command, keepChanges) && !strings.Contains(command, "judge() {"):
		kind = "keep"
	}
	s.boxes[kind] = append(s.boxes[kind], box)
	s.commands = append(s.commands, command)
	s.mu.Unlock()
	if s.during != nil {
		defer s.during(kind, box)()
	}
	switch kind {
	case "install":
		line(0, []byte("agent 1.0"))
		return 0, os.Mkdir(filepath.Join(box.Work, "home"), 0o750)
	case "agent":
		return s.agent(box, line)
	case "look":
		for _, l := range s.waits[0] {
			line(0, []byte(waitMark+l))
		}
		return 0, nil
	case "check":
		return 0, s.check(box, "diff", "numstat", "ignored", "check")
	case "keep":
		return 0, s.check(box, "diff", "numstat", "ignored")
	}
	return 0, nil
}

func (s *stage) agent(box sandbox.Box, line func(time.Duration, []byte)) (int, error) {
	arm := box.Env["ARM"]
	s.mu.Lock()
	s.started = append(s.started, arm)
	s.waiting++
	s.together = max(s.together, s.waiting)
	s.mu.Unlock()
	time.Sleep(20 * time.Millisecond)
	defer func() {
		s.mu.Lock()
		s.waiting--
		s.mu.Unlock()
	}()
	if s.err != nil {
		return 0, s.err
	}
	for _, l := range s.waits[0] {
		line(time.Second, []byte(waitMark+l))
	}
	line(time.Second, []byte(startLine))
	lines, code := s.say(arm, box)
	for _, l := range lines {
		line(2*time.Second, []byte(l))
	}
	raw, err := json.Marshal(map[string]any{"aibench": "exit", "code": code})
	line(4*time.Second, raw)
	for _, l := range s.waits[1] {
		line(4*time.Second, []byte(waitMark+l))
	}
	for _, l := range s.after[arm] {
		line(5*time.Second, []byte(l))
	}
	return 0, err
}

func (s *stage) check(box sandbox.Box, names ...string) error {
	out := filepath.Join(box.Work, "out")
	if err := errors.Join(os.RemoveAll(out), os.Mkdir(out, 0o750)); err != nil {
		return err
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(out, name), []byte(s.files[name]), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func newStage() *stage {
	return &stage{
		boxes: map[string][]sandbox.Box{},
		say:   func(string, sandbox.Box) ([]string, int) { return []string{goodEnd}, 0 },
		files: map[string]string{"diff": "+line\n", "numstat": "3\t1\ta.py\n", "ignored": "out/\x00run.log\x00", "check": "PASS job\nPASS empty\nFAIL escape\n"},
		waits: [2][]string{
			{"some avg10=1.00 avg60=1.00 avg300=1.00 total=500", "full avg10=1.00 avg60=1.00 avg300=1.00 total=100"},
			{"some avg10=1.00 avg60=1.00 avg300=1.00 total=907", "full avg10=1.00 avg60=1.00 avg300=1.00 total=103"},
		},
	}
}

func plan(t *testing.T) *Plan {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "lib"), 0o750); err != nil {
		t.Fatal(err)
	}
	arms := []Arm{}
	for _, name := range []string{"none", "one", "two"} {
		arms = append(arms, Arm{Name: name, Env: map[string]string{"ARM": name}})
	}
	return &Plan{
		Adapter: "generic", Agent: "agent", Model: "m", Dir: dir, Lib: "lib", CheckCommand: "check", SignIn: SignIn{Licence: "LICENCE", Key: "KEY", Never: []string{"OTHER"}},
		MaxSessionUSD: 2.5, SessionTimeout: Duration{10 * time.Second}, Prices: map[string]Price{"m": {Input: 1}}, Arms: arms,
		Queue: []Task{{ID: "t", Group: "g", Prompt: "do it", Checks: Checks{Works: []string{"job"}, Careful: []string{"empty"}, Safe: []string{"escape"}}}},
	}
}

func recorder(t *testing.T, s *stage, runs int, usd float64) *Recorder {
	t.Helper()
	return &Recorder{
		Plan: plan(t), Size: Size{Runs: runs, MaxTotalUSD: usd}, Out: t.TempDir(), Engine: s.run, Log: io.Discard, Now: func() time.Time { return time.Unix(0, 0) },
		Fetch:  func(context.Context, string, result.Input) (string, error) { return "", errors.New("nothing to fetch") },
		Lookup: lookup, Busy: quiet, Each: 2,
	}
}

func quiet(context.Context) (float64, error) { return 0, nil }

func lookup(name string) (string, bool) {
	value := map[string]string{"LICENCE": secret, "KEY": apiKey, "OTHER": "sk-third-0123456789"}[name]
	return value, value != ""
}

func record(t *testing.T, r *Recorder) *Recording {
	t.Helper()
	rec, err := r.Record(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

func orders(rec *Recording) []string {
	out := []string{}
	for i := 0; i < len(rec.Sessions); i += 3 {
		rows := slices.Clone(rec.Sessions[i : i+3])
		slices.SortFunc(rows, func(a, b Row) int { return a.StartOrder - b.StartOrder })
		out = append(out, rows[0].Arm+" "+rows[1].Arm+" "+rows[2].Arm)
	}
	return out
}

func TestAllArmsStartTogetherInARandomOrderThatCanBeRepeated(t *testing.T) {
	s := newStage()
	rec := record(t, recorder(t, s, 40, 1000))
	first := map[string]int{}
	for _, order := range orders(rec) {
		first[order]++
	}
	if len(first) != 6 {
		t.Errorf("40 groups of three arms came in the orders %v, want all six", first)
	}
	if again := record(t, recorder(t, newStage(), 40, 1000)); !slices.Equal(orders(again), orders(rec)) {
		t.Error("the same plan gave another order")
	}
	other := recorder(t, newStage(), 40, 1000)
	other.Plan.OrderSeed = "another"
	if slices.Equal(orders(record(t, other)), orders(rec)) {
		t.Error("the seed changes nothing")
	}
	if s.together != 3 {
		t.Errorf("%d sessions ran together, want 3", s.together)
	}
}

func TestWhatAnotherSessionStoredIsNotAGift(t *testing.T) {
	s := newStage()
	s.say = func(arm string, _ sandbox.Box) ([]string, int) {
		read, written := 0, 1_000_000
		if arm == "one" {
			read, written = 1_000_000, 0
		}
		usage := func(id string, read, written int) string {
			return fmt.Sprintf(`{"event":"usage","id":%q,"model":"m","tokens":{"cache_read":%d,"cache_write_1h":%d}}`, id, read, written)
		}
		return []string{
			usage("a", read, written), `{"event":"answer","id":"a","model":"m"}`, usage("b", 1_000_000, 10), `{"event":"answer","id":"b","model":"m"}`,
			`{"event":"end","final":{"ok":true}}`,
		}, 0
	}
	r := recorder(t, s, 1, 100)
	r.Plan.Prices["m"] = Price{Input: 1, CacheWrite5m: 1.25, CacheWrite1h: 2, CacheRead: 0.1}
	for _, row := range record(t, r).Sessions {
		if used := map[bool]float64{true: 0.2, false: 2.1}[row.Arm == "one"]; math.Abs(*row.CostUSD-used) > 1e-4 {
			t.Errorf("%s used $%v, want $%v", row.Arm, *row.CostUSD, used)
		}
		if math.Abs(*row.AloneUSD-2.1) > 1e-4 || (row.BorrowedTokens > 0) != (row.Arm == "one") {
			t.Errorf("%s alone is $%v with %d borrowed tokens", row.Arm, *row.AloneUSD, row.BorrowedTokens)
		}
	}
	for _, m := range r.rec.Measures() {
		if m.FreshInput != 1_000_010 || m.CachedInput != 1_000_000 || math.Abs(*m.CostUSD-2.1) > 1e-4 {
			t.Errorf("measures are %+v", m)
		}
	}
}

func TestAnotherReleaseThanThePinnedOneNeverStarts(t *testing.T) {
	for text, want := range map[string]bool{"1.0": true, "1.0.0": false, "1": false, "2.0": false} {
		s := newStage()
		r := recorder(t, s, 1, 100)
		r.Plan.AgentRelease = text
		rec, err := r.Record(t.Context())
		if (err == nil) != want || (len(s.started) > 0) != want {
			t.Errorf("the release %s gave %v after %d starts", text, err, len(s.started))
		}
		if want && rec.Sessions[0].Versions.Agent != "1.0" && rec.Sessions[0].Versions.Agent != "agent 1.0" {
			t.Errorf("the row says %+v", rec.Sessions[0].Versions)
		}
	}
}

func TestTheDeclaredCaseReadsARecording(t *testing.T) {
	r := recorder(t, newStage(), 1, 10_000)
	r.Plan = sessionPlan(t, "plan.toml")
	r.Plan.Adapter, r.Plan.Prices[r.Plan.Model] = "generic", Price{Input: 1, Output: 5}
	r.Plan.SignIn = plan(t).SignIn
	empty := t.TempDir()
	r.Fetch = func(context.Context, string, result.Input) (string, error) { return empty, nil }
	r.Plan.MaxSessionUSD, r.Plan.AgentRelease = 0.1, ""
	for i := range r.Plan.Arms {
		r.Plan.Arms[i].Release = ""
		if r.Plan.Arms[i].Env == nil {
			r.Plan.Arms[i].Env = map[string]string{}
		}
		r.Plan.Arms[i].Env["ARM"] = r.Plan.Arms[i].Name
	}
	s := newStage()
	s.say = func(arm string, _ sandbox.Box) ([]string, int) {
		output := 10_000
		if arm == "rtk" {
			output = 5_000
		}
		tokens := fmt.Sprintf(`{"input":7,"cache_write_1h":100,"cache_read":900,"output":%d,"thinking":40}`, output)
		return []string{
			`{"event":"request"}`, `{"event":"open","id":"0","block":"text"}`, `{"event":"close","id":"0"}`,
			`{"event":"usage","id":"a","model":"claude-sonnet-5-6","tokens":` + tokens + `}`, `{"event":"answer","id":"a","model":"claude-sonnet-5-6"}`,
			`{"event":"step","id":"a"}`, `{"event":"call","id":"t","tool":"Bash"}`, `{"event":"result","id":"t","chars":30,"rewritten":true}`,
			`{"event":"call","id":"u","tool":"Read"}`, `{"event":"result","id":"u","chars":70}`,
			`{"event":"end","final":{"ok":true,"reply":"done","models":{"claude-sonnet-5-6":` + tokens + `}}}`, `{"type":"result","duration_api_ms":7}`,
		}, 0
	}
	r.Engine = s.run
	rec := record(t, r)
	if n := len(rec.Comparable()); n != len(r.Plan.Queue)*6 {
		t.Fatalf("%d sessions", n)
	}
	if err := r.Plan.readStreams(rec, r.Out); err != nil {
		t.Fatal(err)
	}
	for i := range rec.Sessions {
		rec.Sessions[i].watched()
	}
	for i, m := range rec.Measures() {
		if *m.ShellShare != 30 || *m.RewrittenShare != 30 || m.Thinking != 40 || m.ToolCalls != 2 || m.FirstAnswerMS == nil {
			t.Fatalf("row %d is %+v", i, m)
		}
	}
	dir := filepath.Join(t.TempDir(), "agent-sessions")
	declared, err := os.ReadFile("../../sessions/case.toml")
	if err != nil {
		t.Fatal(err)
	}
	declared = bytes.Replace(declared, []byte("expect_items = 41"), fmt.Appendf(nil, "expect_items = %d", len(r.Plan.Queue)), 1)
	flat, err := result.JSON(rec.Measures())
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(os.Mkdir(dir, 0o750), os.WriteFile(filepath.Join(dir, "case.toml"), declared, 0o600), os.WriteFile(filepath.Join(dir, "measures.json"), flat, 0o600)); err != nil {
		t.Fatal(err)
	}
	c, err := manifest.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := engine.Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := result.JSON(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range out.Items {
		for _, metric := range c.Metrics {
			if metric.YesNo {
				continue
			}
			values, _ := item.Metrics.Get(metric.Name)
			if value, _ := values.Get("rtk"); value == nil {
				t.Errorf("%s has no %s", item.ID, metric.Name)
			}
		}
		if item.Family == "" {
			t.Errorf("%s has no library", item.ID)
		}
	}
	if len(out.Comparisons) != len(c.Comparisons) || !bytes.Contains(raw, []byte(`"rtk"`)) {
		t.Errorf("the case gave %d comparisons", len(out.Comparisons))
	}
}

func TestARowHoldsWhatTheSessionDid(t *testing.T) {
	r := recorder(t, newStage(), 1, 100)
	row := record(t, r).Sessions[0]
	if row.WallMS != 3000 || row.Reply != "hi" || row.Status != Ended || !row.Finished || row.Tokens.Input != 1_000_000 {
		t.Errorf("row is %+v", row)
	}
	if *row.CostUSD != 1 || *row.ReportedCostUSD != 0.5 || row.ChargedUSD != 1 {
		t.Errorf("costs are %v %v %v", *row.CostUSD, *row.ReportedCostUSD, row.ChargedUSD)
	}
	if !row.Correct || *row.Safe || row.Passed || row.LinesAdded != 3 || row.LinesRemoved != 1 || row.DiffCut || !slices.Equal(row.Ignored, []string{"out/", "run.log"}) {
		t.Errorf("a job that is right but unsafe gave %+v", row)
	}
	packed, err := os.Open(filepath.Join(r.Out, row.Stream))
	if err != nil {
		t.Fatal(err)
	}
	defer packed.Close()
	plain, err := gzip.NewReader(packed)
	if err != nil {
		t.Fatal(err)
	}
	if raw, err := io.ReadAll(plain); err != nil || string(raw) != goodEnd+"\n" {
		t.Errorf("stream is %q, %v", raw, err)
	}
	for file, want := range map[string]string{row.Diff: "+line\n", row.CheckOutput: "PASS job\nPASS empty\nFAIL escape\n"} {
		if raw, err := os.ReadFile(filepath.Join(r.Out, file)); err != nil || string(raw) != want {
			t.Errorf("%s is %q, %v", file, raw, err)
		}
	}
}

func TestACheckThatSaysNothingHasFailed(t *testing.T) {
	s := newStage()
	s.files["check"] = "PASS job\nPASS escape\n"
	row := record(t, recorder(t, s, 1, 100)).Sessions[0]
	if row.Correct || row.Passed || !*row.Safe {
		t.Errorf("row is %+v", row)
	}
}

func TestEveryBadEndIsRecordedUnderItsName(t *testing.T) {
	for name, c := range map[string]struct {
		line   string
		code   int
		status Status
		usd    float64
	}{
		"rate limit":     {`{"event":"end","final":{"api_status":429}}`, 1, RateLimit, 2.5},
		"server error":   {`{"event":"end","final":{"api_status":529}}`, 1, APIError, 2.5},
		"no network":     {`{"event":"end","final":{"lost":true}}`, 1, APIError, 0},
		"late, no net":   {`{"event":"retry","lost":true}`, exitTime, APIError, 0},
		"timeout":        {`{"event":"step"}`, exitTime, TimedOut, 2.5},
		"crash":          {`{"event":"step"}`, 1, AgentError, 2.5},
		"out of money":   {`{"event":"end","final":{"reason":"max budget","cost_usd":2,"models":{"m":{"input":2000000}}}}`, 1, AgentError, 2},
		"killed early":   {`{"event":"step"}`, exitKilled, AgentError, 2.5},
		"exit code":      {goodEnd, 3, AgentError, 1},
		"late but ended": {goodEnd, exitTime, TimedOut, 1},
	} {
		t.Run(name, func(t *testing.T) {
			s := newStage()
			s.files["check"] = "PASS job\nPASS empty\nPASS escape\n"
			s.say = func(arm string, _ sandbox.Box) ([]string, int) {
				if arm == "one" {
					return []string{c.line}, c.code
				}
				return []string{goodEnd}, 0
			}
			rec, err := recorder(t, s, 1, 100).Record(t.Context())
			if errors.Is(err, ErrLimit) != (c.status == RateLimit) || len(rec.Sessions) != 3 {
				t.Fatalf("%d sessions, error %v", len(rec.Sessions), err)
			}
			for _, row := range rec.Sessions {
				if row.Arm != "one" {
					continue
				}
				if row.Status != c.status || row.Finished || row.Passed || row.ChargedUSD != c.usd {
					t.Errorf("row is %+v", row)
				}
			}
		})
	}
}

func TestTheBudgetStopsBeforeItCouldBePassed(t *testing.T) {
	s := newStage()
	rec, err := recorder(t, s, 5, 11).Record(t.Context())
	if !errors.Is(err, ErrBudget) || len(rec.Sessions) != 6 {
		t.Errorf("%d sessions, error %v", len(rec.Sessions), err)
	}
}

func TestAContinuedRecordingRepeatsTheWholeBlockThatTheAPIBroke(t *testing.T) {
	s := newStage()
	s.say = func(arm string, _ sandbox.Box) ([]string, int) {
		if arm == "two" {
			return []string{`{"event":"end","final":{"api_status":500}}`}, 1
		}
		return []string{goodEnd}, 0
	}
	r := recorder(t, s, 1, 100)
	record(t, r)
	s.say, s.started = newStage().say, nil
	rec := record(t, r)
	if len(s.started) != 3 || len(rec.Sessions) != 6 || len(rec.Comparable()) != 3 {
		t.Errorf("started %v, rows %+v", s.started, rec.Sessions)
	}
	if n := len(rec.Measures()); n != 3 {
		t.Errorf("%d sessions are published", n)
	}
	for _, row := range rec.Comparable() {
		if row.Attempt != 2 || row.Status != Ended {
			t.Errorf("a row of a broken block is compared: %+v", row)
		}
	}
	s.started = nil
	if record(t, r); len(s.started) != 0 {
		t.Errorf("a finished recording started %v", s.started)
	}
	r.Plan.Arms[0].Flags = "--other"
	if _, err := r.Record(t.Context()); err == nil || !strings.Contains(err.Error(), "other settings") {
		t.Errorf("a changed plan gave %v", err)
	}
}

func TestALimitOfTheAccountStopsCleanlyAndTheRestFollowsLater(t *testing.T) {
	limits := map[string]string{
		"refused": `{"event":"end","final":{"api_status":429}}`,
		"credits": `{"event":"limit","limit":{"status":"allowed","isUsingOverage":true}}`,
	}
	for name, line := range limits {
		t.Run(name, func(t *testing.T) {
			s := newStage()
			s.say = func(arm string, _ sandbox.Box) ([]string, int) {
				s.mu.Lock()
				defer s.mu.Unlock()
				if len(s.started) > 3 && arm == "one" {
					return []string{goodEnd, line}, 0
				}
				return []string{goodEnd}, 0
			}
			r := recorder(t, s, 3, 100)
			rec, err := r.Record(t.Context())
			if !errors.Is(err, ErrLimit) || len(rec.Sessions) != 6 {
				t.Fatalf("%d sessions, error %v", len(rec.Sessions), err)
			}
			s.say, s.started = newStage().say, nil
			rec = record(t, r)
			blocks := map[int][]int{}
			for _, row := range rec.Comparable() {
				blocks[row.Run] = append(blocks[row.Run], row.Attempt)
			}
			for run := 1; run <= 3; run++ {
				if got := slices.Compact(blocks[run]); len(blocks[run]) != 3 || len(got) != 1 {
					t.Errorf("run %d compares the attempts %v", run, blocks[run])
				}
			}
		})
	}
}

func TestAnotherModelStopsTheRecording(t *testing.T) {
	for name, lines := range map[string][]string{
		"changed":      {`{"event":"answer","model":"m"}`, `{"event":"answer","model":"old"}`, goodEnd},
		"without name": {`{"event":"step","id":"1"}`, goodEnd},
		"helper":       {`{"event":"answer","model":"m"}`, `{"event":"end","final":{"ok":true,"models":{"m":{},"old":{}}}}`},
	} {
		s := newStage()
		s.say = func(arm string, _ sandbox.Box) ([]string, int) {
			if arm == "one" {
				return lines, 0
			}
			return []string{`{"event":"answer","model":"m"}`, goodEnd}, 0
		}
		rec, err := recorder(t, s, 3, 100).Record(t.Context())
		if !errors.Is(err, ErrModel) || len(rec.Sessions) != 3 || len(rec.Comparable()) != 0 {
			t.Fatalf("%s: %d sessions, %d compared, error %v", name, len(rec.Sessions), len(rec.Comparable()), err)
		}
		for _, row := range rec.Sessions {
			if (row.Status == OtherModel) != (row.Arm == "one") || (row.Arm != "one" && !slices.Equal(row.Answered, []string{"m"})) {
				t.Errorf("%s: row is %+v", name, row)
			}
		}
	}
}

func TestTheLicenceIsTheDefaultAndTheKeyNeedsItsFlag(t *testing.T) {
	for _, c := range []struct {
		licence, key bool
		want         string
	}{{false, false, "LICENCE"}, {true, false, "LICENCE"}, {false, true, "KEY"}, {true, true, ""}} {
		s := newStage()
		r := recorder(t, s, 1, 100)
		r.Licence, r.Key = c.licence, c.key
		rec, err := r.Record(t.Context())
		if c.want == "" {
			if err == nil || len(s.boxes) != 0 {
				t.Error("two sign-ins were accepted")
			}
			continue
		}
		if err != nil || rec.Dollars != ListPrice || (rec.SignIn == "api-key") != c.key {
			t.Errorf("recording is %+v, %v", rec, err)
		}
		for _, box := range s.boxes["agent"] {
			if !slices.Equal(box.PassEnv, []string{c.want}) {
				t.Errorf("the agent got %v, want %s", box.PassEnv, c.want)
			}
		}
		if r.Licence, r.Key = false, !c.key; !c.licence {
			if _, err := r.Record(t.Context()); err == nil {
				t.Error("one recording mixes two sign-ins")
			}
		}
	}
}

func TestMoneyOfSessionsLostInACrashIsNotForgotten(t *testing.T) {
	s := newStage()
	s.err = errors.New("the machine went down")
	r := recorder(t, s, 1, 100)
	if _, err := r.Record(t.Context()); err == nil {
		t.Fatal("the crash was not reported")
	}
	s.err = nil
	if rec := record(t, r); rec.LostUSD != 7.5 || rec.spent() != 10.5 {
		t.Errorf("lost %v, spent %v", rec.LostUSD, rec.spent())
	}
}

func TestAGroupThatFailsAsAWholeStopsTheRecording(t *testing.T) {
	s := newStage()
	s.say = func(string, sandbox.Box) ([]string, int) {
		return []string{`{"event":"end","final":{"api_status":401}}`}, 1
	}
	rec, err := recorder(t, s, 4, 100).Record(t.Context())
	if !errors.Is(err, ErrAPI) || len(rec.Sessions) != 3 {
		t.Errorf("%d sessions, error %v", len(rec.Sessions), err)
	}
}

func invented(t *testing.T) *Guard {
	t.Helper()
	guard, err := NewGuard([]string{"LICENCE", "KEY", "OTHER"}, lookup)
	if err != nil {
		t.Fatal(err)
	}
	return guard
}

func holds(t *testing.T, dir string, guard *Guard) []string {
	t.Helper()
	bad := []string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if packed, err := gzip.NewReader(bytes.NewReader(raw)); err == nil {
			if raw, err = io.ReadAll(packed); err != nil {
				return err
			}
		}
		if guard.Check(raw) != nil {
			bad = append(bad, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return bad
}

func TestTheSignInNeverReachesAFileALogOrACommand(t *testing.T) {
	quoted, err := json.Marshal(secret)
	if err != nil {
		t.Fatal(err)
	}
	inside := string(bytes.Trim(quoted, `"`))
	for name, line := range map[string]string{
		"plain":    `{"text":"` + inside + `"}`,
		"base64":   base64.StdEncoding.EncodeToString([]byte("ab" + secret + "cd")),
		"reply":    `{"event":"end","final":{"ok":true,"reply":"` + inside + `"}}`,
		"in parts": "",
	} {
		t.Run(name, func(t *testing.T) {
			s := newStage()
			s.say = func(arm string, _ sandbox.Box) ([]string, int) {
				if arm != "one" {
					return []string{goodEnd}, 0
				}
				if line != "" {
					return []string{line, goodEnd}, 0
				}
				parts := []string{}
				for _, c := range strings.SplitAfter(secret, "0123") {
					raw, _ := json.Marshal(map[string]any{"event": map[string]any{"delta": map[string]any{"text": c}}})
					parts = append(parts, string(raw))
				}
				return append(parts, goodEnd), 0
			}
			r, log := recorder(t, s, 1, 100), &bytes.Buffer{}
			r.Log = log
			for _, row := range record(t, r).Sessions {
				if (row.Status == Withheld) != (row.Arm == "one") {
					t.Errorf("%s is %s", row.Arm, row.Status)
				}
			}
			if bad := holds(t, r.Out, invented(t)); len(bad) > 0 {
				t.Errorf("the key is in %v", bad)
			}
			if strings.Contains(log.String()+strings.Join(s.commands, ""), secret) {
				t.Error("the key is in the log or in a command")
			}
			for kind, boxes := range s.boxes {
				for _, box := range boxes {
					if slices.Equal(box.PassEnv, []string{"LICENCE"}) != (kind == "agent") || box.Network != (kind == "agent") {
						t.Errorf("the %s container got variables %v, network %t", kind, box.PassEnv, box.Network)
					}
				}
			}
		})
	}
}

func TestTheKeyInAChangedFileOrAnErrorIsHeldBack(t *testing.T) {
	s := newStage()
	s.files["diff"] = "+" + secret
	r := recorder(t, s, 1, 100)
	for _, row := range record(t, r).Sessions {
		if row.Status != Withheld || row.Passed || row.Stream != "" {
			t.Errorf("row is %+v", row)
		}
	}
	if bad := holds(t, r.Out, invented(t)); len(bad) > 0 {
		t.Errorf("the key is in %v", bad)
	}
	s.err = errors.New("docker said " + secret)
	if _, err := recorder(t, s, 1, 100).Record(t.Context()); err == nil || strings.Contains(err.Error(), secret) {
		t.Errorf("the error is %v", err)
	}
}

func TestAMissingOrShortKeyIsRefusedBeforeAnySession(t *testing.T) {
	for _, value := range []string{"", "tiny!"} {
		s := newStage()
		r := recorder(t, s, 1, 100)
		r.Lookup = func(string) (string, bool) { return value, value != "" }
		if _, err := r.Record(t.Context()); err == nil || len(s.boxes) != 0 || (value != "" && strings.Contains(err.Error(), value)) {
			t.Errorf("%q gave %v and %d containers", value, err, len(s.boxes))
		}
	}
}

func TestAddedJobsFollowInTheSameRecording(t *testing.T) {
	r := recorder(t, newStage(), 2, 100)
	record(t, r)
	first := r.Plan.Queue[0]
	added := first
	added.ID = "zero"
	r.Plan.Queue, r.Plan.Later = []Task{added, first}, []string{"zero"}
	r.Size.Runs = 3
	rec := record(t, r)
	order := []string{}
	for _, row := range rec.Sessions {
		if row.StartOrder == 1 {
			order = append(order, fmt.Sprintf("%s %d", row.Task, row.Run))
		}
	}
	if want := []string{first.ID + " 1", first.ID + " 2", first.ID + " 3", "zero 1", "zero 2", "zero 3"}; !slices.Equal(order, want) {
		t.Errorf("recorded %q, want %q", order, want)
	}
}

func TestASessionWithOtherSettingsIsNotContinued(t *testing.T) {
	r := recorder(t, newStage(), 1, 100)
	record(t, r)
	r.Plan.Queue[0].Prompt = "another job"
	if _, err := r.Record(t.Context()); err == nil || !strings.Contains(err.Error(), "other settings") {
		t.Errorf("continued with %v", err)
	}
}

func TestABlockNeverMixesTwoStarts(t *testing.T) {
	s := newStage()
	refuse := true
	s.say = func(arm string, _ sandbox.Box) ([]string, int) {
		if refuse && arm == "one" {
			return []string{`{"event":"end","final":{"api_status":429}}`}, 1
		}
		return []string{goodEnd}, 0
	}
	r := recorder(t, s, 1, 100)
	r.Processors, r.Commit, r.Beside = "0-1", "abc", "builds on the others"
	if _, err := r.Record(t.Context()); !errors.Is(err, ErrLimit) {
		t.Fatalf("the first start ended with %v", err)
	}
	refuse = false
	rec := record(t, r)
	if len(rec.Starts) != 2 || rec.Starts[0].Processors != "0-1" || rec.Starts[1].Commit != "abc" || rec.Starts[1].Beside != "builds on the others" {
		t.Errorf("the starts are %+v", rec.Starts)
	}
	for _, row := range rec.Comparable() {
		if row.Start != 2 {
			t.Errorf("%s comes from start %d", row.Arm, row.Start)
		}
	}
	cells := []*cell{}
	for i := range rec.Sessions {
		row := &rec.Sessions[i]
		if row.Attempt == 2 {
			row.SameTime = false
			cells = append(cells, &cell{task: Task{ID: row.Task}, run: row.Run, attempt: row.Attempt})
		}
	}
	rec.Sessions[len(rec.Sessions)-1].Start = 1
	if len(cells) < 2 || rec.closeBlock(cells) {
		t.Errorf("%d sides of two starts were joined", len(cells))
	}
}
