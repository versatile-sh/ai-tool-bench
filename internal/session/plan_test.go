package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const smallPlan = `
adapter = "generic"
models = ["m", "big"]
agent = "agent"
tasks = "tasks"
lib = "lib"
check = "check"
max_session_usd = 1
order_seed = "a"
session_timeout = "1m"
sign_in = { licence = "LICENCE", key = "KEY", never = ["OTHER"] }
[env]
PLAIN = "1"
[prices.m]
input = 1
output = 5
[prices.big]
input = 2
output = 10
[estimate]
input = 500_000
group_time = "2m"
spreads = [{ runs = 0.2, libraries = 0.1 }]
[[arms]]
name = "none"
role = "baseline"
[[arms]]
name = "tool"
folder = "control"
[sizes.big]
runs = 3
max_total_usd = 9
[sizes.small]
runs = 1
max_total_usd = 5
[inputs.repo]
kind = "git"
url = "https://example.com/repo"
commit = "0123456789012345678901234567890123456789"
`

const smallTask = `
id = "one"
group = "fix"
repo = "repo"
prompt = "do it"
[checks]
works = ["job"]
`

func written(t *testing.T, plan, task string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"plan.toml": plan, "tasks/one/task.toml": task, "tasks/one/check/check.py": "", "lib/check.sh": "a", "control/page.md": "a"} {
		path := filepath.Join(dir, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o750), os.WriteFile(path, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func load(t *testing.T, dir string) (*Plan, error) {
	t.Helper()
	return Load(t.Context(), filepath.Join(dir, "plan.toml"), func(context.Context, string, result.Input) (string, error) { return dir, nil })
}

func TestAVaguePlanIsRefused(t *testing.T) {
	if _, err := load(t, written(t, smallPlan, smallTask)); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ file, old, new string }{
		"unknown field":     {"plan", `lib = "lib"`, "lib = \"lib\"\ntypo = 1"},
		"floating input":    {"plan", "0123456789012345678901234567890123456789", "main"},
		"unknown adapter":   {"plan", `"generic"`, `"other"`},
		"no baseline":       {"plan", `"baseline"`, `"tool"`},
		"repeated arm":      {"plan", `"tool"`, `"none"`},
		"no session limit":  {"plan", "max_session_usd = 1", ""},
		"no total limit":    {"plan", "max_total_usd = 9", ""},
		"key in the plan":   {"plan", "PLAIN", "KEY"},
		"other sign-in":     {"plan", "PLAIN", "OTHER"},
		"swallowed flags":   {"plan", `agent = "agent"`, `agent = 'agent \'`},
		"swallowed in talk": {"plan", `agent = "agent"`, "agent = \"agent\"\ntalk = 'agent \\'"},
		"a check for hours": {"plan", `agent = "agent"`, "agent = \"agent\"\ncheck_seconds = 901"},
		"no order":          {"plan", `order_seed = "a"`, ""},
		"no model":          {"plan", `["m", "big"]`, "[]"},
		"no price":          {"plan", "[prices.big]", "[prices.other]"},
		"no sign-in":        {"plan", `licence = "LICENCE", `, ""},
		"no check":          {"task", `works = ["job"]`, ""},
		"another id":        {"task", `"one"`, `"two"`},
		"undeclared source": {"task", `repo = "repo"`, `repo = "other"`},
		"a port is missing": {"plan", `agent = "agent"`, "agent = \"agent\"\nreach = ['a.example:443', 'b.example']"},
		"nobody asks it":    {"plan", `folder = "control"`, "folder = \"control\"\nbeside = 'serve'"},
		"nothing to ask":    {"plan", `folder = "control"`, "folder = \"control\"\nready = 'ask'"},
	} {
		plan, task := smallPlan, smallTask
		if c.file == "plan" {
			plan = strings.Replace(plan, c.old, c.new, 1)
		} else {
			task = strings.Replace(task, c.old, c.new, 1)
		}
		if _, err := load(t, written(t, plan, task)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func fingerprint(t *testing.T, dir string) string {
	t.Helper()
	p, err := load(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	sum, err := p.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	return sum
}

func TestNumbersThatNothingReadsAreInNoPlanAndInNoPrint(t *testing.T) {
	const old = "spreads = [{ runs = 0.2, libraries = 0.1 }]\n"
	if strings.Count(smallPlan, old) != 1 {
		t.Fatal("the small plan is no older one")
	}
	if settingsOf(t, written(t, smallPlan, smallTask)) != settingsOf(t, written(t, strings.Replace(smallPlan, old, "", 1), smallTask)) {
		t.Error("a plan without them has other settings, so its recording cannot be judged again")
	}
	plans, err := filepath.Glob("../../sessions/*.toml")
	if err != nil || len(plans) < 8 {
		t.Fatalf("%d plans, %v", len(plans), err)
	}
	dead := regexp.MustCompile(`(?m)^questions = \d|spreads`)
	for _, name := range plans {
		if raw, err := os.ReadFile(name); err != nil || dead.Match(raw) {
			t.Errorf("%s still has them: %v", name, err)
		}
	}
}

func settingsOf(t *testing.T, dir string) string {
	t.Helper()
	p, err := load(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	all, err := p.Settings()
	if err != nil {
		t.Fatal(err)
	}
	return all["one"]
}

func TestTheFingerprintCoversWhatCanChangeANumber(t *testing.T) {
	same := settingsOf(t, written(t, smallPlan, smallTask))
	if settingsOf(t, written(t, strings.Replace(smallPlan, "runs = 3", "runs = 4", 1), smallTask)) != same {
		t.Error("more sessions of the same plan are another plan")
	}
	changed := []string{
		written(t, strings.Replace(smallPlan, `"agent"`, `"agent --fast"`, 1), smallTask),
		written(t, smallPlan, strings.Replace(smallTask, "do it", "do that", 1)),
		written(t, smallPlan, smallTask), written(t, smallPlan, smallTask), written(t, smallPlan, smallTask),
	}
	for i, file := range map[int]string{2: "tasks/one/check/check.py", 3: "lib/check.sh", 4: "control/page.md"} {
		if err := os.WriteFile(filepath.Join(changed[i], file), []byte("other"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for i, dir := range changed {
		if settingsOf(t, dir) == same {
			t.Errorf("change %d is not seen", i)
		}
	}
}

func TestATaskCanBeAddedWithoutTouchingTheOthers(t *testing.T) {
	dir := written(t, smallPlan, smallTask)
	of := func() (string, map[string]string) {
		p, err := load(t, dir)
		if err != nil {
			t.Fatal(err)
		}
		all, err := p.Settings()
		if err != nil {
			t.Fatal(err)
		}
		return fingerprint(t, dir), all
	}
	plan, before := of()
	added := filepath.Join(dir, "tasks", "two")
	if err := copyTree(filepath.Join(dir, "tasks", "one"), added); err != nil {
		t.Fatal(err)
	}
	write := func(path, text string) {
		if err := os.WriteFile(filepath.Join(dir, path), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("tasks/two/task.toml", strings.Replace(smallTask, `"one"`, `"two"`, 1))
	write("plan.toml", strings.Replace(smallPlan, "tasks = ", "later = [\"two\"]\ntasks = ", 1))
	samePlan, after := of()
	if samePlan != plan || after["one"] != before["one"] || len(after) != 2 || after["two"] == after["one"] {
		t.Errorf("before %v, after %v", before, after)
	}
	write("tasks/two/check/check.py", "other")
	if _, last := of(); last["one"] != before["one"] || last["two"] == after["two"] {
		t.Error("a changed check of one task must change that task only")
	}
	write("lib/check.sh", "other")
	if _, last := of(); last["one"] == before["one"] {
		t.Error("a changed library of checks is not seen")
	}
}

func TestOffersFollowFromThePlan(t *testing.T) {
	p, err := load(t, written(t, smallPlan, smallTask))
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprintf("%+v", p.Offers())
	want := fmt.Sprintf("%+v", []Offer{
		{Name: "small", Sessions: 2, PerArm: 1, Tokens: Tokens{Input: 1_000_000}, ListUSD: 1, MostUSD: 5, Time: 2 * time.Minute},
		{Name: "big", Sessions: 6, PerArm: 3, Tokens: Tokens{Input: 3_000_000}, ListUSD: 3, MostUSD: 9, Time: 6 * time.Minute},
	})
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestAnotherModelGetsItsOwnRecordingAndLimits(t *testing.T) {
	dir := written(t, smallPlan, smallTask)
	p, err := load(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	first := fingerprint(t, dir)
	if err := p.Use("unknown"); err == nil || p.Model != "m" {
		t.Errorf("an unknown model was chosen: %v", err)
	}
	if err := p.Use("big"); err != nil {
		t.Fatal(err)
	}
	if sum, err := p.Fingerprint(); err != nil || sum == first {
		t.Error("two models share one recording")
	}
	if o := p.Offers()[0]; p.MaxSessionUSD != 2 || o.MostUSD != 10 || o.ListUSD != 2 {
		t.Errorf("the limits are $%v and $%v for $%v", p.MaxSessionUSD, o.MostUSD, o.ListUSD)
	}
}

func TestCostNeedsAPriceForEveryModel(t *testing.T) {
	p := Plan{Prices: map[string]Price{"a": {Input: 1, CacheWrite5m: 2, CacheWrite1h: 3, CacheRead: 4, Output: 5}}}
	million := Tokens{Input: 1e6, CacheWrite5m: 1e6, CacheWrite1h: 1e6, CacheRead: 1e6, Output: 1e6, Thinking: 1e6}
	if usd, ok := p.Cost(map[string]Tokens{"a": million}); usd != 15 || !ok {
		t.Errorf("cost is %v, %t", usd, ok)
	}
	if _, ok := p.Cost(map[string]Tokens{"a": million, "b": {}}); ok {
		t.Error("a model without a price was priced")
	}
}

func sessionsThatExclude(loss, rate float64, comparisons int) int {
	quantile := func(p float64) float64 { return math.Sqrt2 * math.Erfinv(2*p-1) }
	z := quantile(1-0.025/float64(comparisons)) + quantile(0.8)
	return int(math.Ceil(z * z * 2 * rate * (1 - rate) / (loss * loss)))
}

func TestThePublishedPlansKeepTheirPromises(t *testing.T) {
	if got := sessionsThatExclude(0.1, 0.9, 1); got != 142 {
		t.Errorf("%d sessions, statistics books say 142", got)
	}
	replies := sessionPlan(t, "replies.toml")
	for name, p := range map[string]*Plan{"plan.toml": realPlan(t), "replies.toml": replies} {
		for _, o := range p.Offers() {
			if room := float64(len(p.Arms)) * p.MaxSessionUSD; o.ListUSD+room > o.MostUSD {
				t.Errorf("%s %s: $%.2f expected and $%.2f of room do not fit in $%.2f", name, o.Name, o.ListUSD, room, o.MostUSD)
			}
		}
	}
	if n := replies.pairs(replies.Sizes["normal"]); n < sessionsThatExclude(0.103, 0.8, 4) {
		t.Errorf("%d replies for each side do not exclude a loss of ten points", n)
	}
}

func TestEveryLibraryGivesTheSameNumberOfPairs(t *testing.T) {
	p := realPlan(t)
	pairs, normal := map[string]int{}, p.Sizes["normal"]
	for _, task := range p.Queue {
		pairs[task.Repo] += normal.RunsFor(task.ID)
	}
	for library, n := range pairs {
		if n != 9 {
			t.Errorf("%s gives %d pairs", library, n)
		}
	}
	if n := p.pairs(normal); len(pairs) != 16 || n != 144 || n < sessionsThatExclude(0.1, 0.9, 1) {
		t.Errorf("%d pairs in %d libraries", n, len(pairs))
	}
	if first := p.Sizes["first"]; len(p.Queue) != 41 || p.pairs(first) != 41 || len(p.Work(first)) != 41 {
		t.Errorf("the first part has %d pairs of %d jobs", p.pairs(first), len(p.Queue))
	}
}

func examplesOf(t *testing.T, raw []byte) map[string]string {
	t.Helper()
	var list struct {
		Cases []struct {
			ID       string
			Examples map[string][]string
		}
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, c := range list.Cases {
		for kind, texts := range c.Examples {
			for i, text := range texts {
				out[fmt.Sprintf("%s__%s%d", c.ID, kind, i)] = text
			}
		}
	}
	return out
}

func TestThePatternsAgreeWithTheirOwnExamples(t *testing.T) {
	t.Parallel()
	p := sessionPlan(t, "replies.toml")
	source, dir := fetched(t, p, "caveman"), t.TempDir()
	raw, err := os.ReadFile(filepath.Join(source, "evals/prompts/fidelity.json"))
	if err != nil {
		t.Fatal(err)
	}
	examples := examplesOf(t, raw)
	for name, text := range examples {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	lib, err := filepath.Abs(p.lib())
	if err != nil {
		t.Fatal(err)
	}
	const all = `cd /work && for f in *__*; do cp "$f" reply.txt; export TASK="${f%%__*}"
echo "$f $(node /inputs/lib/fidelity.mjs | head -n 1)"; done`
	got := map[string]string{}
	box := sandbox.Box{Work: dir, Inputs: map[string]string{"lib": lib, "caveman": source}}
	if err := must(Containers(t.Context(), box, all, func(_ time.Duration, line []byte) {
		name, verdict, _ := strings.Cut(string(line), " ")
		got[name] = verdict
	})); err != nil {
		t.Fatal(err)
	}
	if len(p.Queue) != 30 || len(got) != len(examples) || len(examples) < 60 {
		t.Fatalf("%d cases, %d examples, %d verdicts", len(p.Queue), len(examples), len(got))
	}
	for _, name := range slices.Sorted(maps.Keys(got)) {
		want := "FAIL facts"
		if strings.Contains(name, "__pass") {
			want = "PASS facts"
		}
		if got[name] != want {
			t.Errorf("%s: %s, want %s: %s", name, got[name], want, examples[name])
		}
	}
}

func TestALongPromptCostsFiveTimesAsMuch(t *testing.T) {
	plan := realPlan(t)
	for model, long := range LongPrompts() {
		is := plan.Prices[model]
		for _, pair := range [][2]float64{
			{long.Price.Input, is.Input}, {long.Price.CacheWrite5m, is.CacheWrite5m}, {long.Price.CacheWrite1h, is.CacheWrite1h},
			{long.Price.CacheRead, is.CacheRead}, {long.Price.Output, is.Output},
		} {
			if is.Input == 0 || math.Abs(pair[0]-5*pair[1]) > 1e-9 {
				t.Errorf("%s has the prices %+v, and %+v for a long prompt", model, is, long.Price)
			}
		}
	}
}

func TestThePricesFollowThePublishedFactors(t *testing.T) {
	for _, file := range []string{"plan.toml", "replies.toml"} {
		var p struct{ Prices map[string]Price }
		if _, err := toml.DecodeFile(filepath.Join("..", "..", "sessions", file), &p); err != nil {
			t.Fatal(err)
		}
		for model, want := range map[string][3]float64{"claude-sonnet-5-6": {2, 10, 0.05}, "claude-opus-5-6": {4, 20, 0.05}, "claude-haiku-5-5": {0.10, 0.50, 0.1}} {
			got, in := p.Prices[model], want[0]
			for _, pair := range [][2]float64{{got.Input, in}, {got.Output, want[1]}, {got.CacheRead, in * want[2]}, {got.CacheWrite5m, in * 1.25}, {got.CacheWrite1h, in * 2}} {
				if math.Abs(pair[0]-pair[1]) > 1e-9 {
					t.Errorf("%s: %s has the prices %+v", file, model, got)
				}
			}
		}
	}
}
