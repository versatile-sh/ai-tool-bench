package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

func TestMain(m *testing.M) {
	if err := sandbox.Prepare(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

const head = `
id = "demo"
title = "t"
question = "q"
limits = "l"
expect_items = %d
independent_items = "each is another file"
[harness]
board = "b"
concept = "c"
agent = "none"
model = "none"
tasks = "t"
runs = "r"
isolation = "i"
judge = "j"
quality = "q"
measured_by = "m"
measured_by_kind = "this-bench"
example = %q
[[arms]]
name = "raw"
role = "baseline"
run = "cat in.txt"
[[arms]]
name = "tool"
role = "candidate"
key = "own-tool"
run = '''%s'''
[[comparisons]]
arm = "tool"
against = "raw"
thesis = "smaller"
`

func load(t *testing.T, text string, files map[string]string) manifest.Case {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "demo")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	files["case.toml"] = text
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c, err := manifest.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

type tool struct{ run, input, item, more string }

func (o tool) load(t *testing.T) manifest.Case {
	t.Helper()
	if o.input == "" {
		o.input = "hay needle hay needle"
	}
	text := fmt.Sprintf(head, 1, "one", o.run) + `
[source]
evidence = "executed"
[[metrics]]
name = "bytes"
[[metrics]]
name = "lines"
` + o.more + "\n[[items]]\nid = \"one\"\n" + o.item
	return load(t, text, map[string]string{"in.txt": o.input})
}

func (o tool) must(t *testing.T) (result.Result, Evidence) {
	t.Helper()
	r, evidence, err := Run(t.Context(), o.load(t))
	if err != nil {
		t.Fatal(err)
	}
	return r, evidence
}

func (o tool) refused(t *testing.T, want string) {
	t.Helper()
	_, _, err := Run(t.Context(), o.load(t))
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want %q", err, want)
	}
}

const needle = "facts = '(needle)'"

func TestAToolThatDoesNothingShowsNoChange(t *testing.T) {
	t.Parallel()
	one := tool{run: "cat in.txt", item: needle}.load(t)
	c := one
	c.Items, c.ExpectItems = nil, 6
	for i := range c.ExpectItems {
		item := one.Items[0]
		if i > 0 {
			item.ID = fmt.Sprint("copy", i)
		}
		c.Items = append(c.Items, item)
	}
	r, _, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	got := r.Comparisons[0]
	if size := got.Metrics[0].Value; size.Verdict != "no change" || size.GeomeanChangePct != 0 || got.State != result.NoChange {
		t.Errorf("got %+v, %s", size, got.State)
	}
	if got.Outcomes[0].Key != visible || got.Outcomes[0].Value.Verdict != result.QualityHeld {
		t.Errorf("got %+v", got.Outcomes)
	}
}

func TestAToolThatDeletesInformationIsCaught(t *testing.T) {
	t.Parallel()
	r, _ := tool{run: "head -c 6 in.txt", item: needle}.must(t)
	c := r.Comparisons[0]
	if c.Kept != 0 || c.Wanted != 1 || c.Outcomes[0].Value.Verdict != result.QualityWorse {
		t.Errorf("got %+v and %+v", c.Facts, c.Outcomes)
	}
	if own := r.Standings[1].Quality[0].Value; own.Passed != 0 || own.Total != 1 || own.CI95Pct != nil {
		t.Errorf("got %+v", own)
	}
}

func TestAScoreIsComparedWithTheBaseline(t *testing.T) {
	t.Parallel()
	r, _ := tool{run: "head -n 1 in.txt", input: "a\nb\nc\nd\n"}.must(t)
	lines, _ := r.Comparisons[0].Metrics.Get("lines")
	if lines.ReferenceTotal != 4 || lines.CandidateTotal != 1 {
		t.Errorf("got %+v", lines)
	}
	own, _ := r.Standings[1].Scores.Get("lines")
	if own.Total != 1 || own.ChangePct == nil || *own.ChangePct != -75 {
		t.Errorf("got %+v", own)
	}
	if base, _ := r.Standings[0].Scores.Get("lines"); base.Total != 4 || base.ChangePct != nil {
		t.Errorf("the baseline has a change against itself: %+v", base)
	}
}

func TestAnUntrustworthySampleIsRefused(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		tool
		want string
	}{
		"a crash is not a saving":           {tool{run: "echo error; exit 3"}, "tool failed (exit 3)"},
		"an empty output is not a saving":   {tool{run: "true"}, "produced no text"},
		"blank space is not an output":      {tool{run: "echo; echo"}, "produced no text"},
		"an output that varies":             {tool{run: "od -An -tx1 -N16 /dev/urandom"}, "not deterministic"},
		"facts that match nothing":          {tool{run: "cat in.txt", item: "facts = '(absent)'"}, "matches nothing"},
		"an oversized original":             {tool{run: "cat in.txt", input: strings.Repeat("needle ", 5000)}, "over 30000"},
		"an exhibit without a text":         {tool{run: "cat in.txt", more: "[[exhibits]]\ntitle = \"t\"\nsource = \"s\"\nrun = \"true\"\n"}, "printed nothing"},
		"an exhibit of an unknown item":     {tool{run: "cat in.txt", more: "[[exhibits]]\ntitle = \"t\"\nitem = \"two\"\nsource = \"s\"\nrun = \"ls\"\n"}, `"two" is not one of the items`},
		"an overhead that cannot be loaded": {tool{run: "cat in.txt", more: "[[overhead]]\nname = \"o\"\nper = \"turn\"\nrun = \"exit 1\"\n"}, `overhead "o"`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c.refused(t, c.want)
		})
	}
}

func TestAMissingItemIsRefused(t *testing.T) {
	t.Parallel()
	c := tool{run: "cat in.txt"}.load(t)
	c.ExpectItems = 2
	if _, _, err := Run(t.Context(), c); err == nil || !strings.Contains(err.Error(), "read 1 items, expected 2") {
		t.Errorf("got %v", err)
	}
}

func TestBothSidesMayFailInTheSameWay(t *testing.T) {
	t.Parallel()
	c := tool{run: "echo short; exit 1"}.load(t)
	c.Arms[0].Run = "echo much longer; exit 1"
	r, _, err := Run(t.Context(), c)
	if err != nil || *r.Comparisons[0].ExitCodesPreserved != 1 {
		t.Errorf("got %v", err)
	}
}

func TestEveryMeasuredTextIsPublishedInFullWithItsHash(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("é", 40_000)
	c := tool{run: "cat in.txt", input: long, more: "[[exhibits]]\ntitle = \"t\"\nitem = \"one\"\nsource = \"s\"\nrun = \"echo shown\"\n"}.load(t)
	c.Source.AllowOversize = true
	r, evidence, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	texts, _ := r.Items[0].Texts.Get("tool")
	sum := sha256.Sum256([]byte(long))
	if texts[0].Characters != 40_000 || texts[0].SHA256 != hex.EncodeToString(sum[:]) || evidence[texts[0].File] != long {
		t.Errorf("got %+v", texts[0])
	}
	if shown := r.Exhibits[0].Text; shown.File != "exhibit-1.txt" || evidence[shown.File] != "shown\n" {
		t.Errorf("got %+v", shown)
	}
}

func TestTheOrderOfADiskDoesNotMatterWhenLinesAreSorted(t *testing.T) {
	t.Parallel()
	r, evidence := tool{run: "printf 'b\\na\\n'", item: "sort_lines = true"}.must(t)
	if got := evidence["one.tool.txt"]; got != "a\nb" || r.Items[0].Texts == nil {
		t.Errorf("got %q", got)
	}
}

func TestAnOutputInTheOrderOfTheDiskIsRefused(t *testing.T) {
	t.Parallel()
	shuffled := func() sandbox.Box {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, dir[len(dir)-3:]), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		return sandbox.Box{Case: dir}
	}
	r := Bench{boxes: [2]sandbox.Box{shuffled(), box(manifest.Case{Dir: t.TempDir()}, nil)}}
	if _, _, err := r.stable(t.Context(), job{command: "ls"}); err == nil || !strings.Contains(err.Error(), "two copies") {
		t.Errorf("got %v", err)
	}
	for _, command := range []string{"od -An -tx1 -N16 /dev/urandom", "exit $(od -An -tu1 -N1 /dev/urandom)"} {
		if _, _, err := r.stable(t.Context(), job{command: command}); err == nil {
			t.Errorf("%s was accepted", command)
		}
	}
	if text, _, err := r.stable(t.Context(), job{command: "echo b; echo a", sorted: true}); err != nil || text != "a\nb" {
		t.Errorf("got %q, %v", text, err)
	}
}

func TestTheHookDecidesWhatRuns(t *testing.T) {
	t.Parallel()
	hooked := func(hook string) (result.Result, error) {
		c := tool{run: "x", input: "a long original text"}.load(t)
		c.Arms[1].Run, c.Arms[1].Hook = c.Arms[0].Run, hook
		r, _, err := Run(t.Context(), c)
		return r, err
	}
	rewritten, err := hooked(`f() { echo "noise" >&2; echo "head -c 3 ${1#cat }"; }; f`)
	if err != nil {
		t.Fatal(err)
	}
	command, _ := rewritten.Items[0].Commands.Get("tool")
	answer, _ := rewritten.Items[0].HookAnswers.Get("tool")
	if command != "head -c 3 in.txt" || answer != command || rewritten.Comparisons[0].Metrics[0].Value.CandidateTotal != 3 {
		t.Errorf("ran %q after the answer %q", command, answer)
	}
	silent, err := hooked("false")
	if err != nil {
		t.Fatal(err)
	}
	command, _ = silent.Items[0].Commands.Get("tool")
	if answer, listed := silent.Items[0].HookAnswers.Get("tool"); command != "cat in.txt" || answer != "" || !listed {
		t.Errorf("ran %q after the answer %q", command, answer)
	}
	if size := silent.Comparisons[0].Metrics[0].Value; size.Effect == nil || size.Equal != 1 {
		t.Errorf("an untouched command changed: %+v", size)
	}
	if _, err := hooked("missing-program"); err == nil || !strings.Contains(err.Error(), "did not run (exit 127)") {
		t.Errorf("a hook that is not there gave %v", err)
	}
}

func TestEachKindOfFactIsCountedApart(t *testing.T) {
	t.Parallel()
	c := tool{
		run: "grep test in.txt", item: `facts = { test = 'test (\w+)', error = 'error (\w+)', all = '(test|error)' }`,
		input: "test one\ntest two\nerror e1\nerror e2\nerror e3\n",
	}.load(t)
	r, _, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, kind := range r.Comparisons[0].FactsByKind {
		got = append(got, fmt.Sprintf("%s %d/%d", kind.Key, kind.Value.Kept, kind.Value.Wanted))
	}
	if text := strings.Join(got, ", "); text != "test 2/2, error 0/3, all 1/2" {
		t.Errorf("got %s", text)
	}
	if f := r.Comparisons[0].Facts; f.Kept != 3 || f.Wanted != 7 {
		t.Errorf("the kinds add up to %d of %d", f.Kept, f.Wanted)
	}
}

func TestFactsAreCountedOnWhatTheHostLetsThrough(t *testing.T) {
	t.Parallel()
	c := tool{
		run: "echo id9999", item: `facts = '(id\d+)'`, more: "[[metrics]]\nname = \"tokens_after_host_cut\"\n[[metrics]]\nname = \"tokens_after_preview\"\n",
		input: "id1000 " + strings.Repeat("x", 25_000) + " id2000 " + strings.Repeat("y", 10_000) + " id9999\n",
	}.load(t)
	c.Source.AllowOversize = true
	r, _, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	for metric, want := range map[string][3]int{"tokens_after_host_cut": {3, 2, 1}, "tokens_after_preview": {3, 1, 1}} {
		counts, _ := r.Items[0].FactsAfterCut.Get(metric)
		if len(counts) != 3 || counts[0].Value != want[0] || counts[1].Value != want[1] || counts[2].Value != want[2] {
			t.Errorf("%s: got %v, want %v", metric, counts, want)
		}
	}
	var verdicts []string
	for _, e := range r.Comparisons[0].Outcomes {
		verdicts = append(verdicts, e.Key+": "+e.Value.Verdict)
	}
	want := "information still visible: worse, information in the first 30,000 characters: worse, information in the preview: worse"
	if got := strings.Join(verdicts, ", "); got != want {
		t.Errorf("got %s", got)
	}
}

const versusControl = `[[arms]]
name = "control"
role = "control"
run = "grep -v b2 in.txt"
[[comparisons]]
arm = "tool"
against = "control"
thesis = "t"
`

func TestAReferenceThatLostFactsIsNotPerfect(t *testing.T) {
	t.Parallel()
	c := tool{
		run: "grep -v a1 in.txt", item: `facts = '(\w\d)'`, more: versusControl, input: "a1\nb2\nc3\nd4\n",
	}.load(t)
	r, texts, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	check := func(r result.Result) {
		q, _ := r.Comparisons[1].Outcomes.Get(visible)
		if q.Reference.Passed != 3 || q.Candidate.Passed != 3 || q.Better != 1 || q.Worse != 1 || q.Equal != 2 || q.Verdict != result.QualityWorse {
			t.Errorf("got %+v", q)
		}
	}
	check(r)
	if q := r.Comparisons[0].Outcomes[0].Value; q.Reference.Passed != 4 || q.Better != 0 || q.Worse != 1 {
		t.Errorf("against the original: got %+v", q)
	}
	r.Items[0].Facts, r.Items[0].FactsShared = nil, nil
	settled, err := Settle(c, r, texts)
	if err != nil {
		t.Fatal(err)
	}
	check(settled)
	c.Items[0].Facts = nil
	c.Arms[1].Run = "cat in.txt"
	if _, err := Settle(c, r, texts); err == nil {
		t.Error("a changed command was accepted")
	}
}

func TestAnItemThatNeverRanMakesNoGroupOfItsOwn(t *testing.T) {
	t.Parallel()
	rows := []string{pair("lost", "x", "null", "null", "", "")}
	for i := range 7 {
		rows = append(rows, pair(fmt.Sprint("a", i), "x", "100", "50", "9/9", "9/9"))
	}
	r, _, err := Run(t.Context(), sessions(t, 8, "a0", rows...))
	if err != nil {
		t.Fatal(err)
	}
	if groups := r.Comparisons[0].Groups.Keys(); len(groups) != 1 {
		t.Errorf("got the groups %q", groups)
	}
}

func TestAStateNeedsTheSavingAndTheOutcomeOfTheSameItems(t *testing.T) {
	t.Parallel()
	rows := []string{pair("c", "x", "null", "10", "", "")}
	for i := range 10 {
		rows = append(rows, pair(fmt.Sprint("a", i), "x", "100", "100", "9/9", "9/9"), pair(fmt.Sprint("b", i), "x", "100", "10", "", ""))
	}
	r, _, err := Run(t.Context(), sessions(t, 21, "a0", rows...))
	if err != nil {
		t.Fatal(err)
	}
	c := r.Comparisons[0]
	if c.Metrics[0].Value.Settled == nil || c.Metrics[0].Value.Settled.Alone != "improves" || c.State != result.NoChange {
		t.Errorf("the saving is %s and the state %s", c.Metrics[0].Value.Verdict, c.State)
	}
	with, _ := c.Groups.Get("with checks ok")
	without, _ := c.Groups.Get("without checks ok")
	if len(with.Metrics) == 0 || with.Metrics[0].Value.N != 10 || len(without.Metrics) == 0 || without.Metrics[0].Value.CandidateTotal != 100 || without.Metrics[0].Value.Dropped != 1 {
		t.Errorf("got %+v and %+v", with, without)
	}
}

func TestItemsThatLookLikeTheSameDataAreReported(t *testing.T) {
	t.Parallel()
	items := func(values ...float64) []result.Item {
		out := make([]result.Item, len(values))
		for i := range values {
			second := values[i] * 3
			out[i].Metrics.Set("cost", result.Ordered[*float64]{{Key: "raw", Value: &values[i]}})
			out[i].Metrics.Set("lines", result.Ordered[*float64]{{Key: "raw", Value: &second}})
		}
		return out
	}
	r := Bench{Case: manifest.Case{
		Source: manifest.Source{Evidence: manifest.Published}, Arms: []result.Arm{{Name: "raw", Role: manifest.Baseline}},
		Metrics: []result.Metric{{Name: "cost"}, {Name: "lines"}},
	}}
	if got := r.warnings(items(100, 100.5, 200, 200.2, 300, 400, 500, 501)); len(got) != 1 || !strings.Contains(got[0], "6 of 8 items") {
		t.Errorf("got %q", got)
	}
	if got := r.warnings(items(100, 110, 120, 130, 140, 150, 151)); len(got) != 0 {
		t.Errorf("different items gave %q", got)
	}
}

func TestSessionsWithoutTheirFamilyAreRefused(t *testing.T) {
	t.Parallel()
	text := strings.Replace(fmt.Sprintf(head, 1, "a", ""), "independent_items = \"each is another file\"\n", "", 1) +
		"[source]\nevidence = \"recorded\"\nfile = \"s.json\"\nid_field = \"id\"\narm_field = \"arm\"\nfamily_field = \"set\"\n[[metrics]]\nname = \"cost\"\nfield = \"cost\"\n"
	const without = `[{"id": "a", "arm": "raw", "cost": 1}, {"id": "a", "arm": "own-tool", "cost": 1}]`
	if _, _, err := Run(t.Context(), load(t, text, map[string]string{"s.json": without})); err == nil || !strings.Contains(err.Error(), "no item has a family") {
		t.Errorf("got %v", err)
	}
	with := strings.ReplaceAll(without, `"id": "a"`, `"id": "a", "set": "one"`)
	r, _, err := Run(t.Context(), load(t, text, map[string]string{"s.json": with}))
	if err != nil || r.Items[0].Family != "one" {
		t.Errorf("got %+v, %v", r.Items, err)
	}
}

func TestSimilarItemsAreOnePieceOfEvidence(t *testing.T) {
	t.Parallel()
	items := make([]result.Item, 12)
	for i := range items {
		before, after := 100.0, 50.0+float64(i)
		items[i].Metrics.Set("bytes", result.Ordered[*float64]{{Key: "raw", Value: &before}, {Key: "tool", Value: &after}})
	}
	r := Bench{Case: manifest.Case{Metrics: []result.Metric{{Name: "bytes"}}}}
	r.Comparisons = []manifest.Pair{{Arm: "tool", Against: "raw"}}
	if got := r.compare(items)[0].Metrics[0].Value; got.Verdict != "improves" || got.Independent != 12 {
		t.Errorf("twelve different items are %q", got.Verdict)
	}
	for i := range items {
		items[i].Family = []string{"grep", "find"}[i%2]
	}
	if got := r.compare(items)[0].Metrics[0].Value; got.Verdict == "improves" || got.Independent != 2 {
		t.Errorf("two families are %q", got.Verdict)
	}
}

func TestACommandSeesItsFieldAndItsOwnFolder(t *testing.T) {
	t.Parallel()
	_, evidence := tool{run: `echo "{extra}"; pwd`, item: `extra = "from the item"`}.must(t)
	if got := evidence["one.tool.txt"]; got != "from the item\n/case\n" {
		t.Errorf("got %q", got)
	}
}

func TestTheCostOfAToolIsCountedFromItsOwnOutput(t *testing.T) {
	t.Parallel()
	c := tool{run: "echo hay", more: `[[metrics]]
name = "tokens"
[[overhead]]
name = "rules"
per = "session"
run = "cat"
stdin = '{"out": {"text": "one two three"}}'
json_path = ["out", "text"]
[[overhead]]
name = "reminder"
per = "turn"
run = "echo one two"
[[claims]]
arm = "tool"
against = "raw"
metric = "bytes"
stat = "candidate_total"
published = 4
tolerance = 0
where = "here"
[[claims]]
arm = "tool"
against = "raw"
metric = "bytes"
stat = "candidate_total"
published = 6
tolerance = 1
where = "here"
`}.load(t)
	r, _, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Overhead) != 2 || r.Overhead[0].Tokens != 3 || r.Overhead[1].Tokens != 3 || r.Overhead[1].Per != "turn" {
		t.Errorf("got %+v", r.Overhead)
	}
	if !r.Claims[0].Matches || r.Claims[1].Matches || r.Claims[1].Recomputed != 4 {
		t.Errorf("got %+v", r.Claims)
	}
}

const listed = `[source]
evidence = "recorded"
file = "s.json"
id_field = "task"
arm_field = "side"
group_field = "kind"
note_field = "why"
[[metrics]]
name = "cost"
field = "usd"
[[metrics]]
name = "checks ok"
field = "ok"
yes_no = true
`

func session(task, side, kind, cost, checks string) string {
	return fmt.Sprintf(`{"task": %q, "side": %q, "kind": %q, "usd": %s, "ok": %q}`, task, side, kind, cost, checks)
}

func pair(task, kind, before, after, checksBefore, checksAfter string) string {
	return session(task, "raw", kind, before, checksBefore) + ",\n" + session(task, "own-tool", kind, after, checksAfter)
}

func sessions(t *testing.T, items int, example string, pairs ...string) manifest.Case {
	t.Helper()
	return load(t, fmt.Sprintf(head, items, example, "")+listed, map[string]string{"s.json": "[" + strings.Join(pairs, ",\n") + "]"})
}

func TestAListIsReadWithItsGapsAndCounts(t *testing.T) {
	t.Parallel()
	c := sessions(t, 3, "a", pair("a", "x", "10", "5", "5/5", "4/5"), pair("b", "y", "10", `"timeout"`, "", ""), pair("c", "x", "20", "10", "1", "0"))
	r, _, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	cost, _ := r.Items[1].Metrics.Get("cost")
	if gap, _ := cost.Get("tool"); gap != nil {
		t.Errorf("a word became the number %v", *gap)
	}
	checks, _ := r.Items[1].Outcomes.Get("checks ok")
	if gap, listed := checks.Get("tool"); gap != nil || !listed {
		t.Errorf("got %v", checks)
	}
	if _, wrong := r.Items[0].Metrics.Get("checks ok"); wrong {
		t.Error("a yes or no is also listed as a size")
	}
	entry := r.Comparisons[0]
	if entry.Metrics[0].Value.N != 2 || entry.Metrics[0].Value.Dropped != 1 || len(entry.Groups) != 2 {
		t.Errorf("got %+v", entry)
	}
	if q := entry.Outcomes[0].Value; q.Reference.Passed != 6 || q.Candidate.Passed != 4 || q.Candidate.Total != 6 {
		t.Errorf("got %+v", q)
	}
	if own := r.Standings[1]; own.Scores[0].Value.N != 2 || own.Scores[0].Value.Total != 15 || own.Scores[0].Value.Min != 5 ||
		own.Scores[0].Value.P25 != 6.25 || own.Scores[0].Value.P75 != 8.75 || own.Scores[0].Value.P90 != 9.5 || own.Scores[0].Value.Max != 10 || own.Quality[0].Value.CI95Pct == nil {
		t.Errorf("got %+v", own)
	}
}

func TestASideCountsEveryAnswerOfItsOwnThatWasJudged(t *testing.T) {
	t.Parallel()
	c := sessions(t, 3, "a", pair("a", "x", "10", "5", "1", "1"), pair("b", "y", "10", "5", "1", ""), pair("c", "x", "20", "10", "0", "1"))
	r, _, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []result.Count{{Passed: 2, Total: 3}, {Passed: 2, Total: 2}} {
		if own, _ := r.Standings[i].Quality.Get("checks ok"); own.Count != want {
			t.Errorf("%s alone: got %+v, want %+v", r.Standings[i].Arm, own, want)
		}
	}
	if q := r.Comparisons[0].Outcomes[0].Value; q.Reference.Total != 2 || q.Candidate.Total != 2 {
		t.Errorf("a comparison counts only what both sides have: got %+v", q)
	}
}

func TestAStrangeCountIsRefused(t *testing.T) {
	t.Parallel()
	for _, cell := range []string{"6/5", "-1/5", "0.5", "yes", "1/2/3"} {
		c := sessions(t, 1, "a", pair("a", "x", "10", "5", "5/5", cell))
		if _, _, err := Run(t.Context(), c); err == nil || !strings.Contains(err.Error(), "not a yes or no") {
			t.Errorf("%s gave %v", cell, err)
		}
	}
}

func TestRepeatedSessionsAreReducedToMediansAndCounts(t *testing.T) {
	t.Parallel()
	c := load(t, fmt.Sprintf(head, 1, "7", "")+listed, map[string]string{"s.json": `[
{"task": 7, "side": "raw", "kind": "k", "why": "It ended early.", "usd": 4, "ok": true},
{"task": 7, "side": "own-tool", "kind": "k", "usd": 1, "ok": true},
{"task": 7, "side": "own-tool", "kind": "k", "usd": 3, "ok": false},
{"task": 7, "side": "own-tool", "kind": "k", "usd": null, "ok": true}
]`})
	r, _, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	item := r.Items[0]
	cost, _ := item.Metrics.Get("cost")
	passed, _ := item.Outcomes.Get("checks ok")
	own, _ := passed.Get("tool")
	money, _ := cost.Get("tool")
	if item.ID != "7" || item.Group != "k" || item.Note != "It ended early." || *money != 2 || *own != (result.Count{Passed: 2, Total: 3}) {
		t.Errorf("got %+v: %v, %+v", item, *money, own)
	}
}

func TestASourceFileCannotLeaveItsFolder(t *testing.T) {
	t.Parallel()
	for file, want := range map[string]string{"../secret": "leaves its folder", "other:x": "unknown input"} {
		r := Bench{Case: manifest.Case{Dir: t.TempDir(), Source: manifest.Source{File: file}}}
		if _, err := r.sourceFile(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s gave %v", file, err)
		}
	}
}

func TestTheSameCaseGivesTheSameBytes(t *testing.T) {
	t.Parallel()
	c := tool{run: "head -c 10 in.txt", item: needle}.load(t)
	var seen []string
	for range 2 {
		r, _, err := Run(t.Context(), c)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := result.JSON(r)
		if err != nil {
			t.Fatal(err)
		}
		seen = append(seen, string(raw))
	}
	if seen[0] != seen[1] {
		t.Error("two runs differ")
	}
}

func TestTheStoredItemsGiveTheSameResultWithoutAContainer(t *testing.T) {
	t.Parallel()
	c := sessions(t, 3, "a", pair("a", "x", "10", "5", "5/5", "4/5"), pair("b", "y", "10", `"timeout"`, "", ""), pair("c", "x", "20", "10", "1", "0"))
	want, texts, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := result.JSON(want)
	if err != nil {
		t.Fatal(err)
	}
	var stored result.Result
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	stored.Comparisons, stored.Standings, stored.Claims, stored.Title = nil, nil, nil, "old"
	c.Arms[0].Why = "it is the cheapest choice"
	got, err := Settle(c, stored, texts)
	if err != nil {
		t.Fatal(err)
	}
	want.Arms = c.Arms
	first, _ := result.JSON(want)
	if again, _ := result.JSON(got); string(again) != string(first) {
		t.Errorf("got %s want %s", again, first)
	}
	c.Metrics[0].Better = "higher"
	if _, err := Settle(c, stored, texts); err == nil || !strings.Contains(err.Error(), "run it again") {
		t.Errorf("a changed metric gave %v", err)
	}
}
