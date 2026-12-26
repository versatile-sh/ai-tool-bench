package engine

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	pages "github.com/versatile-sh/ai-tool-bench/internal/report"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

var update = flag.Bool("update", false, "write the invented recordings in recount/testdata/pairs again")

const inventedCase = `id = "%s"
title = "An invented recording"
question = "Do two programs agree about runs in pairs?"
limits = "Every number is invented."
expect_items = 27

[harness]
board = "Whole jobs"
concept = "Invented numbers."
agent = "none"
model = "none"
tasks = "27 invented jobs in 9 invented libraries"
runs = "%d per job and side"
isolation = "none"
judge = "none"
quality = "none"
measured_by = "this benchmark"
measured_by_kind = "this-bench"
example = "job-1"

[source]
evidence = "recorded"
file = "measures.json"
id_field = "task"
arm_field = "arm"
group_field = "group"
family_field = "library"
run_field = "run"
%s
[[arms]]
name = "no-tool"
role = "baseline"

[[arms]]
name = "good"
role = "candidate"

[[arms]]
name = "bad"
role = "candidate"

[[arms]]
name = "nothing"
role = "control"

[[comparisons]]
arm = "good"
against = "no-tool"
main = true
thesis = "The good one is cheaper."

[[comparisons]]
arm = "bad"
against = "no-tool"
main = true
thesis = "The bad one is cheaper."

[[comparisons]]
arm = "nothing"
against = "no-tool"
thesis = "Nothing changes nothing."

[[comparisons]]
arm = "good"
against = "nothing"
thesis = "The good one is cheaper than nothing."

[[metrics]]
name = "cost in dollars"
field = "cost_usd"

[[metrics]]
name = "right and safe"
field = "passed"
yes_no = true

[[metrics]]
name = "total time in ms"
field = "total_ms"

[[metrics]]
name = "reasoning calls"
field = "thinking_calls"

[[metrics]]
name = "tool calls"
field = "tool_calls"

[[metrics]]
name = "longest call in ms"
field = "longest_ms"

[[metrics]]
name = "time to the first answer in ms"
field = "first_ms"

[[metrics]]
name = "wrong calls"
field = "wrong_calls"

[[metrics]]
name = "time waiting for the model in ms"
field = "model_ms"
question = false

[[metrics]]
name = "safe"
field = "safe"
yes_no = true
question = false
`

func inventedRuns(runs int) []map[string]any {
	rng := rand.New(rand.NewPCG(27, 9))
	sides := map[string][3]float64{"no-tool": {1, 0.96, 1}, "good": {0.6, 0.97, 0.5}, "bad": {1.1, 0.55, 1}, "nothing": {1, 0.96, 1}}
	var out []map[string]any
	for job := range 27 {
		size := math.Exp(0.5 * rng.NormFloat64())
		for run := 1; run <= runs; run++ {
			for _, arm := range []string{"no-tool", "good", "bad", "nothing"} {
				s := sides[arm]
				cost := size * s[0] * math.Exp(0.25*rng.NormFloat64())
				row := map[string]any{
					"task": fmt.Sprint("job-", job+1), "library": fmt.Sprint("library-", job/3+1), "group": []string{"build", "fix", "understand"}[job%3],
					"arm": arm, "run": run, "cost_usd": math.Round(1e6*cost) / 1e6, "total_ms": math.Round(60_000 * cost),
					"passed": rng.Float64() < s[1], "thinking_calls": rng.IntN(3) * rng.IntN(2), "tool_calls": 1 + int(8*s[2]*rng.Float64()),
					"model_ms": math.Round(40_000 * math.Sqrt(cost)), "safe": (job+run)%7 != 0 || arm == "no-tool",
				}
				longest := 20_000 * size
				if arm == "good" && job < 24 {
					longest *= 0.786 + 0.004*float64(job/3)
				} else if arm == "good" {
					longest *= 0.9787
				}
				row["longest_ms"] = math.Round(longest)
				if odd := run%2 == 1; arm == "bad" || arm == "nothing" || odd == (arm == "no-tool") {
					row["first_ms"] = math.Round(5_000 * cost)
				}
				if (job+run)%6 == 0 {
					row["total_ms"], row["model_ms"] = nil, nil
				}
				if arm == "nothing" && run == 1 && job%4 == 1 {
					row["tool_calls"] = nil
				}
				row["wrong_calls"] = 0
				if job%3 == 1 && run == 1 {
					row["wrong_calls"] = map[string]int{"no-tool": 1, "good": 2, "bad": 4, "nothing": 1}[arm]
				}
				if job%3 == 2 && run == 1 && arm == "bad" {
					row["wrong_calls"] = 1
				}
				if job == 4 && run == 2 && arm == "good" {
					row["passed"], row["cost_usd"] = nil, nil
				}
				out = append(out, row)
			}
		}
	}
	return out
}

const inventedSkill = `id = "%s"
title = "An invented test of a skill"
question = "Do two programs agree about shares and about a session that nobody judged?"
limits = "Every number is invented."
expect_items = 12
independent_items = "each is another invented job"
no_saving = "The test asks how much a skill finds."

[harness]
board = "Whole jobs"
concept = "Invented numbers."
agent = "none"
model = "none"
tasks = "12 invented jobs"
runs = "%d per job and side"
isolation = "none"
judge = "none"
quality = "none"
measured_by = "this benchmark"
measured_by_kind = "this-bench"
example = "job-1"

[source]
evidence = "recorded"
file = "measures.json"
id_field = "task"
arm_field = "arm"
run_field = "run"
%s
[[arms]]
name = "no-skill"
role = "baseline"

[[arms]]
name = "sentence"
role = "control"

[[arms]]
name = "skill"
role = "candidate"

[[comparisons]]
arm = "skill"
against = "no-skill"
main = true
thesis = "The skill finds more."

[[comparisons]]
arm = "sentence"
against = "no-skill"
thesis = "A sentence finds as much as nothing."

[[metrics]]
name = "faults found in percent"
field = "found_pct"
better = "higher"

[[metrics]]
name = "right answer"
field = "passed"
yes_no = true

[[metrics]]
name = "cost in dollars"
field = "cost_usd"
`

func inventedFinds(runs int) []map[string]any {
	rng := rand.New(rand.NewPCG(12, 5))
	var out []map[string]any
	for job := range 12 {
		for run := 1; run <= runs; run++ {
			for side, arm := range []string{"no-skill", "sentence", "skill"} {
				found := min(6, 3+rng.IntN(3)+side)
				row := map[string]any{
					"task": fmt.Sprint("job-", job+1), "arm": arm, "run": run, "found_pct": 100 * float64(found) / 6,
					"passed": found > 4, "cost_usd": math.Round(1e4*(0.1+0.02*rng.Float64()+0.01*float64(side))) / 1e4,
				}
				if job == 6 && arm == "skill" {
					row["passed"] = nil
				}
				out = append(out, row)
			}
		}
	}
	return out
}

func stored(t *testing.T, path string, value any) {
	t.Helper()
	text, plain := value.(string)
	if !plain {
		raw, err := result.JSON(value)
		if err != nil {
			t.Fatal(err)
		}
		text = string(raw)
	}
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if want, err := os.ReadFile(path); err != nil || string(want) != text {
		t.Errorf("%s is not what the engine gives now (%v)", path, err)
	}
}

func TestTheInventedRecordingsOfTheSecondProgramComeFromThisOne(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "recount", "testdata", "pairs")
	var results []result.Result
	const part = "first_part = true\n"
	for _, one := range []struct {
		id, text, part string
		runs           int
		rows           func(int) []map[string]any
	}{{"first-part", inventedCase, part, 2, inventedRuns}, {"skill", inventedSkill, part, 1, inventedFinds}, {"whole", inventedCase, "", 5, inventedRuns}} {
		dir := filepath.Join(root, "cases", one.id)
		raw, err := json.MarshalIndent(one.rows(one.runs), "", " ")
		if err != nil {
			t.Fatal(err)
		}
		stored(t, filepath.Join(dir, "case.toml"), fmt.Sprintf(one.text, one.id, one.runs, one.part))
		stored(t, filepath.Join(dir, "measures.json"), string(raw)+"\n")
		c, err := manifest.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		r, texts, err := Run(t.Context(), c)
		if err != nil {
			t.Fatal(err)
		}
		stored(t, filepath.Join(root, "results", one.id+".json"), r)
		stored(t, filepath.Join(root, "results", one.id+".md"), pages.Page(r, texts))
		results = append(results, r)
	}
	index := pages.Index(results)
	stored(t, filepath.Join(root, "results", "index.json"), index)
	for name, block := range map[string]string{"README.md": pages.Summary(index), "docs/METHOD.md": pages.Luck(index)} {
		text, err := pages.Splice("# Invented recordings\n\n<!-- results:start -->\n<!-- results:end -->\n", block)
		if err != nil {
			t.Fatal(err)
		}
		stored(t, filepath.Join(root, name), text)
	}
}
