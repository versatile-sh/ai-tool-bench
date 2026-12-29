package session

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/engine"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const ownPlan, ownCase = "../../sessions/plan.toml", "../../sessions/case.toml"

func onlyTheFile(t *testing.T, path string) *Plan {
	t.Helper()
	p, err := Load(t.Context(), path, func(context.Context, string, result.Input) (string, error) { return "", errors.New("nothing to fetch") })
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func realPlan(t *testing.T) *Plan {
	t.Helper()
	p := onlyTheFile(t, ownPlan)
	for _, id := range p.Later {
		group, repo, _ := strings.Cut(id, "-")
		if !slices.ContainsFunc(p.Queue, func(task Task) bool { return task.ID == id }) {
			p.Queue = append(p.Queue, Task{ID: id, Group: group, Repo: repo, Checks: Checks{Works: []string{"job"}}})
		}
	}
	return p
}

func madeUp(t *testing.T, p *Plan, size Size) *Recording {
	t.Helper()
	plan, err := p.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	settings, err := p.Settings()
	if err != nil {
		t.Fatal(err)
	}
	rec := &Recording{Plan: plan, Model: p.Model}
	for _, task := range p.Work(size) {
		for run := 1; run <= size.RunsFor(task.ID); run++ {
			for i, arm := range p.Arms {
				usd, yes, waited := 0.2+0.01*float64(i), true, int64(4)
				row := Row{
					Task: task.ID, Settings: settings[task.ID], Arm: arm.Name, Group: task.Group, Library: task.Repo, Run: run, Attempt: 1, SameTime: true, TogetherSince: "2030-01-02T03:04:05Z",
					Status: Ended, Finished: true, Correct: true, Passed: true, Safe: &yes, Checks: []Verdict{{"job", Works, true, false}}, Answered: []string{p.Model}, PlanLimit: json.RawMessage(`{"account":"mine"}`),
					CostUSD: &usd, AloneUSD: &usd, ReportedCostUSD: &usd, ChargedUSD: usd, ModelMS: &waited, Wait: &Wait{}, Tokens: Tokens{Input: 10, Output: 20 + i}, Timeline: Timeline{WallMS: 5, Steps: 1, ToolChars: 9},
				}
				row.Models = map[string]Tokens{p.Model: row.Tokens}
				row.watched()
				if arm.Name == "rtk" && task.Group == "fix" {
					row.RewrittenChars = 5
				}
				rec.Sessions = append(rec.Sessions, row)
			}
		}
	}
	return rec
}

func (row *Row) watched() {
	row.FirstTextMS, row.BusyBefore = new(int64(2)), new(0.0)
	row.Facts = &FactsKept{Read: &Kept{Kept: 1, Of: 2}, Answer: &Kept{Kept: 2, Of: 2}, Mistakes: &Mistakes{Of: 1}}
	half, model := Tokens{Input: row.Tokens.Input / 2, Output: row.Tokens.Output / 2}, ""
	for model = range row.Models {
	}
	row.Trace = &Trace{EndMS: 5, Tools: []Use{}, Requests: []Ask{
		{Model: model, FirstTokenMS: new(int64(1)), Blocks: []Piece{{Kind: "text", EndMS: 2}}, Tokens: half},
		{Model: model, AtMS: 3, FirstTokenMS: new(int64(1)), Blocks: []Piece{{Kind: "text", EndMS: 5}}, Tokens: Tokens{Input: row.Tokens.Input - half.Input, Output: row.Tokens.Output - half.Output}},
	}}
}

func TestALookStopsForEveryReasonNotToGoOn(t *testing.T) {
	p := realPlan(t)
	pilot, normal := p.Sizes["pilot"], p.Sizes["normal"]
	normal.MaxTotalUSD = 320
	shell, err := Shell(ownCase)
	if err != nil || !slices.Equal(shell, []string{"rtk"}) {
		t.Fatalf("%v %v", shell, err)
	}
	if l := p.Look(madeUp(t, p, pilot), pilot, normal, shell); l.Err() != nil || l.Comparable != 18 || l.Expected != 18 || l.AtMean < 190 || l.AtMean > 200 {
		t.Fatalf("a good pilot gives %+v", l)
	}
	for want, spoil := range map[string]func(*Recording){
		"not every side":        func(r *Recording) { r.Sessions = r.Sessions[:12] },
		"timeout":               func(r *Recording) { r.Sessions[3].Status = TimedOut },
		"answered by":           func(r *Recording) { r.Sessions[4].Answered = []string{p.Model, "another"} },
		"did not finish":        func(r *Recording) { r.Sessions[5].CheckBroken = "the check did not finish in 90 seconds" },
		"never changed":         func(r *Recording) { clearChanged(r) },
		"changed the output of": func(r *Recording) { r.Sessions[0].RewrittenChars = 1 },
		"the agent counts": func(r *Recording) {
			other := 0.25
			r.Sessions[1].ReportedCostUSD = &other
		},
		"a price is missing": func(r *Recording) { r.Sessions[1].CostUSD = nil },
		"only 1 of 3":        func(r *Recording) { r.Sessions[0].Correct, r.Sessions[6].Correct = false, false },
		"would stop at":      func(r *Recording) { r.Sessions[2].ChargedUSD = 9 },
	} {
		rec := madeUp(t, p, pilot)
		spoil(rec)
		if err := p.Look(rec, pilot, normal, shell).Err(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q gave %v", want, err)
		}
	}
}

func clearChanged(r *Recording) {
	for i := range r.Sessions {
		r.Sessions[i].RewrittenChars = 0
	}
}

func publish(t *testing.T, p *Plan, rec *Recording) (manifest.Case, result.Result, string) {
	t.Helper()
	return publishAs(t, p, rec, ownCase, "normal")
}

func publishAs(t *testing.T, p *Plan, rec *Recording, declared, size string) (manifest.Case, result.Result, string) {
	t.Helper()
	cases := t.TempDir()
	id, err := Publication{Plan: p, Size: p.Sizes[size], Declared: declared, Cases: cases}.Write(rec)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(cases, id)
	c, err := manifest.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := engine.Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	return c, out, dir
}

func TestAnUnfinishedRecordingShowsNoSide(t *testing.T) {
	p := realPlan(t)
	normal := p.Sizes["normal"]
	short := *p
	short.Queue = p.Queue[:len(p.Queue)-1]
	missing := madeUp(t, p, normal)
	missing.Sessions[7].SameTime = false
	for name, c := range map[string]struct {
		plan *Plan
		rec  *Recording
	}{
		"pilot": {p, madeUp(t, p, p.Sizes["pilot"])}, "a job that is not built": {&short, madeUp(t, &short, normal)},
		"one group without a result": {p, apart(missing, 7, len(p.Arms))},
	} {
		cases := t.TempDir()
		publication := Publication{Plan: c.plan, Size: normal, Declared: ownCase, Cases: cases}
		if done, err := publication.Finished(c.rec); err != nil || done {
			t.Errorf("%s: finished %t, %v", name, done, err)
		}
		if _, err := publication.Write(c.rec); !errors.Is(err, ErrUnfinished) {
			t.Errorf("%s: %v", name, err)
		}
		path, err := publication.Progress(c.rec, cases)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(path)
		if err != nil || !bytes.Contains(raw, []byte("of 864 sessions")) {
			t.Errorf("%s: %s %v", name, raw, err)
		}
		for _, arm := range p.Arms {
			if bytes.Contains(raw, []byte(arm.Name)) {
				t.Errorf("%s: the progress names %s", name, arm.Name)
			}
		}
	}
}

func apart(rec *Recording, at, arms int) *Recording {
	for i := at / arms * arms; i < (at/arms+1)*arms; i++ {
		rec.Sessions[i].SameTime = false
	}
	return rec
}

func TestAPublishedCaseKeepsWhatItMustNotShow(t *testing.T) {
	p := realPlan(t)
	c, out, dir := publish(t, p, madeUp(t, p, p.Sizes["normal"]))
	if c.ExpectItems != 41 || c.Harness.Provisional != "" || c.Harness.Date != "2030-01-02" || c.Harness.Runs != "3 to 5 per job and side, 864 sessions" {
		t.Errorf("the case says %+v", c.Harness)
	}
	i := slices.IndexFunc(c.Arms, func(a result.Arm) bool { return a.Name == "rtk" })
	if used := c.Arms[i].ToolRuns; used == nil || used.Used != 55 || used.Of != 144 {
		t.Errorf("rtk was used in %+v", used)
	}
	for _, one := range out.Comparisons {
		if cost, _ := one.Metrics.Get("cost in dollars"); cost.N != 41 || cost.Independent != 16 {
			t.Errorf("%s has %d jobs in %d libraries", one.Arm, cost.N, cost.Independent)
		}
	}
	whole, err := os.ReadFile(filepath.Join(dir, RecordingFile))
	if err != nil || bytes.Contains(whole, []byte("mine")) {
		t.Errorf("the limits of the account are published: %v", err)
	}
	if err := Recount(dir); err != nil {
		t.Error(err)
	}
	if err := os.WriteFile(filepath.Join(dir, MeasuresFile), []byte("[]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if Recount(dir) == nil {
		t.Error("changed measures were not noticed")
	}
}

func TestASmallerSizeIsPublishedAsAFirstPart(t *testing.T) {
	p := realPlan(t)
	first := p.Sizes["first"]
	publication := Publication{Plan: p, Size: first, Declared: ownCase, Cases: t.TempDir()}
	id, err := publication.Write(madeUp(t, p, first))
	if err != nil {
		t.Fatal(err)
	}
	c, err := manifest.Load(filepath.Join(publication.Cases, id))
	if err != nil {
		t.Fatal(err)
	}
	if !c.Source.FirstPart || c.Harness.Provisional != "first part, 41 of 144 pairs" {
		t.Errorf("first part %t, %q", c.Source.FirstPart, c.Harness.Provisional)
	}
	text, err := os.ReadFile(ownCase)
	if err != nil {
		t.Fatal(err)
	}
	publication.Declared = filepath.Join(t.TempDir(), "case.toml")
	if err := os.WriteFile(publication.Declared, bytes.Replace(text, []byte("run_field = \"run\"\n"), nil, 1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := publication.Write(madeUp(t, p, first)); err == nil || !strings.Contains(err.Error(), "are a first part") {
		t.Errorf("a first part that nobody can mark: %v", err)
	}
}

func TestASecondRecordingStandsBesideThePublishedOneAndCountsNowhere(t *testing.T) {
	p, cases := realPlan(t), t.TempDir()
	rec, apart := madeUp(t, p, p.Sizes["normal"]), map[string]string{}
	for _, name := range []string{"", "agent-sessions-again"} {
		id, err := Publication{Plan: p, Size: p.Sizes["normal"], Declared: ownCase, Cases: cases, As: name}.Write(rec)
		if err != nil {
			t.Fatal(err)
		}
		c, err := manifest.Load(filepath.Join(cases, id))
		if err != nil || c.ID != id {
			t.Fatalf("%s holds the case %s, %v", id, c.ID, err)
		}
		apart[id] = c.Apart
	}
	if first, stands := apart["agent-sessions"]; !stands || first != "" {
		t.Errorf("the first one says %q", first)
	}
	if !strings.Contains(apart["agent-sessions-again"], "another recording of agent-sessions,") {
		t.Errorf("the cases are %v", apart)
	}
	if id, err := (Publication{Plan: p, Size: p.Sizes["normal"], Declared: ownCase, Cases: cases, As: "../again"}).Write(rec); err == nil {
		t.Errorf("a path was taken as the name %s", id)
	}
}

func TestTheTimesOfADisturbedRoundAreLeftOutOnEverySide(t *testing.T) {
	p := realPlan(t)
	rec := madeUp(t, p, p.Sizes["normal"])
	quiet, before, _ := publish(t, p, rec)
	if len(quiet.Metrics) != 25 || strings.Contains(quiet.Limits, "left out") {
		t.Errorf("%d metrics, %s", len(quiet.Metrics), quiet.Limits)
	}
	rec.Sessions[2].Wait.OthersUS, rec.Sessions[2].WallMS = 9_999, 400
	some, after, dir := publish(t, p, rec)
	if len(some.Metrics) != 25 || !strings.Contains(some.Limits, "all times of 1 of 144 rounds are left out on every side") {
		t.Errorf("%d metrics, %s", len(some.Metrics), some.Limits)
	}
	if err := Recount(dir); err != nil {
		t.Error(err)
	}
	for i, m := range rec.Measures() {
		if m.ModelTimesLeftOut != (i < len(p.Arms)) || m.ToolTimesLeftOut != m.ModelTimesLeftOut || (m.TotalMS == nil) != m.ModelTimesLeftOut || (m.ModelMS == nil) != m.ModelTimesLeftOut || m.CostUSD == nil || m.Passed == nil {
			t.Fatalf("session %d: %+v", i, m)
		}
	}
	for i := range before.Comparisons {
		was, _ := before.Comparisons[i].Metrics.Get("cost in dollars")
		if is, _ := after.Comparisons[i].Metrics.Get("cost in dollars"); is.N != was.N || is.MedianChangePct != was.MedianChangePct {
			t.Errorf("the price changed: %+v, %+v", was, is)
		}
	}
	times := func(c manifest.Case) (out []string) {
		for _, m := range c.Metrics {
			if strings.HasSuffix(m.Field, "_ms") {
				out = append(out, m.Field)
			}
		}
		return out
	}
	for i := range rec.Sessions {
		rec.Sessions[i].BusyBefore = new(mostBusy)
	}
	model, _, _ := publish(t, p, rec)
	if left := times(model); len(left) != len(times(quiet))-2 || slices.ContainsFunc(left, func(field string) bool { return strings.Contains(field, "tool") || strings.Contains(field, "rest") }) {
		t.Errorf("every round began beside other work, and the times %q are published", left)
	}
	for i := range rec.Sessions {
		rec.Sessions[i].Wait = nil
	}
	if none, _, _ := publish(t, p, rec); slices.ContainsFunc(none.Metrics, func(m result.Metric) bool { return strings.HasSuffix(m.Field, "_ms") }) || !strings.Contains(none.Limits, "no time is published") {
		t.Errorf("times without a measured wait are published: %s", none.Limits)
	}
}

func countsOfTheChecks(t *testing.T) map[string]any {
	t.Helper()
	fields, count := map[string]any{}, regexp.MustCompile(`COUNT (\w+) [%$]`)
	err := filepath.WalkDir("../../sessions", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.Contains(file, "/check/") && !strings.Contains(file, "/lib/") {
			return err
		}
		raw, err := os.ReadFile(file)
		for _, match := range count.FindAllSubmatch(raw, -1) {
			name := string(match[1])
			fields[name+"_pct"], fields[name+"_count"] = nil, nil
		}
		return err
	})
	if err != nil || len(fields) == 0 {
		t.Fatalf("%d fields, %v", len(fields), err)
	}
	return fields
}

func countsOfTheJudge(t *testing.T, file string) map[string]bool {
	t.Helper()
	var plan struct{ Judge string }
	_, err := toml.DecodeFile(strings.TrimSuffix(file, "-case.toml")+".toml", &plan)
	if errors.Is(err, fs.ErrNotExist) || err == nil && plan.Judge == "" {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	sources, err := filepath.Glob(filepath.Join(filepath.Dir(file), plan.Judge, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	fields, count := map[string]bool{}, regexp.MustCompile(`(?:\bcount\(|\{Name: )"(\w+)", `)
	for _, source := range sources {
		if strings.HasSuffix(source, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range count.FindAllSubmatch(raw, -1) {
			name := string(match[1])
			fields[name+"_pct"], fields[name+"_count"] = true, true
		}
	}
	return fields
}

func TestEveryCaseReadsFieldsThatARowHas(t *testing.T) {
	raw, err := json.Marshal(Measures{PassesCheck: new(false), PassedAnyVersion: new(false), WarmUSD: new(0.0)})
	if err != nil {
		t.Fatal(err)
	}
	row, found := countsOfTheChecks(t), 0
	if err := json.Unmarshal(raw, &row); err != nil {
		t.Fatal(err)
	}
	for _, pattern := range []string{"*case.toml", "*/cases/*.toml"} {
		files, err := filepath.Glob("../../sessions/" + pattern)
		if err != nil {
			t.Fatal(err)
		}
		found += len(files)
		for _, file := range files {
			var c struct {
				Metrics []struct{ Name, Field string }
			}
			if _, err := toml.DecodeFile(file, &c); err != nil {
				t.Fatal(err)
			}
			judged := countsOfTheJudge(t, file)
			for _, metric := range c.Metrics {
				if _, known := row[metric.Field]; !known && !judged[metric.Field] {
					t.Errorf("%s: no row has the field %q, so %q would have no value", file, metric.Field, metric.Name)
				}
			}
		}
	}
	if found < 10 {
		t.Errorf("only %d case files were found", found)
	}
}

func TestARecordingWaitsForTheVerdictOfEverySession(t *testing.T) {
	p := realPlan(t)
	for want, spoil := range map[string]func(*Row){
		"no check has judged it": func(row *Row) { row.Checks = nil },
		"it differs": func(row *Row) {
			row.Checks, row.CheckBroken = nil, "its finished work cannot be built again: it differs"
		},
		"90 seconds": func(row *Row) { row.CheckBroken = "the check did not finish in 90 seconds" },
	} {
		rec := madeUp(t, p, p.Sizes["normal"])
		spoil(&rec.Sessions[4])
		spoil(&rec.Sessions[9])
		cases := t.TempDir()
		_, err := Publication{Plan: p, Size: p.Sizes["normal"], Declared: ownCase, Cases: cases}.Write(rec)
		if err == nil || !strings.Contains(err.Error(), want) || !strings.HasPrefix(err.Error(), rec.Sessions[4].folder()+" ended") {
			t.Errorf("a recording without a verdict is published: %v", err)
		}
		if written, err := os.ReadDir(cases); err != nil || len(written) > 0 {
			t.Errorf("%d folders were written, %v", len(written), err)
		}
	}
}

func TestAFinishedRecordingNamesWhatItLeavesOut(t *testing.T) {
	p := realPlan(t)
	rec := madeUp(t, p, p.Sizes["normal"])
	late, broken, apart := &rec.Sessions[1], &rec.Sessions[2], rec.Sessions[0]
	late.Status, late.Finished, late.Passed = TimedOut, false, false
	broken.Status, broken.Finished, broken.CheckBroken, broken.Passed, broken.Correct = TimedOut, false, "the check did not finish in 90 seconds", false, false
	apart.SameTime, apart.Attempt = false, 2
	rec.Sessions = append(rec.Sessions, apart)
	c, out, _ := publish(t, p, rec)
	for _, want := range []string{
		"right: rtk 1.", "not right: does-nothing 1, rtk 1.", "was interrupted: 1.",
	} {
		if !strings.Contains(c.Limits, want) {
			t.Errorf("%q is missing in %s", want, c.Limits)
		}
	}
	if c.Harness.Provisional != "" || c.ExpectItems != 41 || len(c.Metrics) != 25 {
		t.Errorf("%d items, %d metrics, %+v", c.ExpectItems, len(c.Metrics), c.Harness)
	}
	outcomes, _ := out.Items[0].Outcomes.Get("right and safe")
	for arm, want := range map[string]string{"no-tool": "3/3", "does-nothing": "2/3", "rtk": "2/2"} {
		if got, _ := outcomes.Get(arm); got == nil || fmt.Sprintf("%d/%d", got.Passed, got.Total) != want {
			t.Errorf("%s has %+v, want %s", arm, got, want)
		}
	}
}

func TestTheRepliesArePublishedWithTheNamesOfTheirSides(t *testing.T) {
	p := repliesPlan(t)
	rec := madeUp(t, p, p.Sizes["normal"])
	cases := t.TempDir()
	id, err := Publication{Plan: p, Size: p.Sizes["normal"], Declared: "../../sessions/replies-case.toml", Cases: cases}.Write(rec)
	if err != nil {
		t.Fatal(err)
	}
	c, err := manifest.Load(filepath.Join(cases, id))
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := engine.Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Items) != 30 || len(out.Comparisons) != 4 || c.Harness.Provisional != "" {
		t.Errorf("%d items, %d comparisons, %q", len(out.Items), len(out.Comparisons), c.Harness.Provisional)
	}
	for _, m := range c.Metrics {
		if m.YesNo {
			continue
		}
		values, _ := out.Items[0].Metrics.Get(m.Name)
		if value, _ := values.Get("answer-concisely-plus-megacave"); value == nil {
			t.Errorf("%s is missing for a side with another name", m.Name)
		}
	}
	if l := p.Look(madeUp(t, p, p.Sizes["pilot"]), p.Sizes["pilot"], p.Sizes["normal"], nil); l.Expected != 15 || l.Comparable != 15 {
		t.Errorf("%+v", l)
	}
}

func repliesPlan(t *testing.T) *Plan {
	t.Helper()
	if testing.Short() {
		t.Skip("needs a pinned download")
	}
	p, err := Load(t.Context(), "../../sessions/replies.toml", inputs.Fetch)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestARecordingOfAnotherModelOrPlanIsNotPublished(t *testing.T) {
	p := realPlan(t)
	rec := madeUp(t, p, p.Sizes["pilot"])
	dir := t.TempDir()
	save := func() {
		raw, err := result.JSON(rec)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "sessions.json"), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	save()
	if _, err := p.Read(dir); err != nil {
		t.Fatal(err)
	}
	rec.Sessions[4].Versions = Versions{Agent: "another"}
	rec.Sessions[10].Versions = Versions{Agent: "one"}
	save()
	if _, err := p.Read(dir); err == nil {
		t.Error("two versions of one side were read")
	}
	rec.Sessions[4].Versions, rec.Sessions[10].Versions = Versions{}, Versions{}
	rec.Sessions[4].Settings = "other"
	save()
	if _, err := p.Read(dir); err == nil {
		t.Error("a session with other settings was read")
	}
	rec = madeUp(t, p, p.Sizes["normal"])
	rec.Model = "claude-opus-5-6"
	save()
	if _, err := p.Read(dir); err == nil {
		t.Error("another model was read")
	}
	if _, err := (Publication{Plan: p, Size: p.Sizes["normal"], Declared: ownCase, Cases: t.TempDir()}).Write(rec); err == nil {
		t.Error("another model was published")
	}
	rec.Model, rec.Plan = p.Model, "other"
	save()
	if _, err := p.Read(dir); err == nil {
		t.Error("another plan was read")
	}
}

func TestThePublishedRowsComeFromTheirRecordings(t *testing.T) {
	found, err := filepath.Glob("../../cases/*/" + RecordingFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range found {
		if err := Recount(filepath.Dir(path)); err != nil {
			t.Error(err)
		}
	}
}

func TestPublishingAgainLosesNothing(t *testing.T) {
	filled := regexp.MustCompile(`(?m)^(date|runs|expect_items|limits|provisional|first_part|public_with) = .*\n|used = \d+, of = \d+|: [\w-]+ ran in \d+ sessions[^"\n]*`)
	from := map[string]string{}
	if err := filepath.WalkDir("../../sessions", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".toml" {
			return err
		}
		text, err := os.ReadFile(path)
		if id := caseID.FindSubmatch(text); id != nil {
			from[string(id[1])] = filled.ReplaceAllString(string(text), "")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	found, err := filepath.Glob("../../cases/*/" + RecordingFile)
	if err != nil || len(found) == 0 {
		t.Fatalf("%d cases, %v", len(found), err)
	}
	for _, path := range found {
		text, err := os.ReadFile(filepath.Join(filepath.Dir(path), "case.toml"))
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Base(filepath.Dir(path))
		for block := range strings.SplitSeq(filled.ReplaceAllString(string(text), ""), "\n\n") {
			if !strings.Contains(from[name], strings.TrimSpace(block)) {
				t.Errorf("cases/%s says this, and the file in sessions that it is published from does not:\n%s", name, block)
			}
		}
	}
}
