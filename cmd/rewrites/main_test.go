package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/outside"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

func claudeCodeApplies(code string, list []edit) (string, error) {
	for _, e := range list {
		if stands := strings.Count(code, e.Old); stands == 0 || stands > 1 && !e.All {
			return "", fmt.Errorf("the text stands %d times: %q", stands, e.Old)
		}
		code = strings.ReplaceAll(code, e.Old, e.New)
	}
	return code, nil
}

func TestSingleEditsAreAcceptedAndGiveTheRightText(t *testing.T) {
	for name, c := range map[string]struct {
		code, right string
		edits       int
		stays       []int
	}{
		"one line, two places":            {"x(f(a, b), f(a, b))\ny\n", "x(g(b, a), g(b, a))\ny\n", 1, nil},
		"equal lines":                     {"  f(a, b)\nz\n    f(a, b)\n", "  g(b, a)\nz\n    g(b, a)\n", 1, nil},
		"a line inside a longer one":      {"f(a, b)\nif f(a, b) {\n", "g(b, a)\nif g(b, a) {\n", 1, nil},
		"the same text that has to stay":  {"one\nf(a, b)\ntwo\nf(a, b)\n", "one\ng(b, a)\ntwo\nf(a, b)\n", 1, []int{1}},
		"a neighbour that was changed":    {"p\nf(a, b)\nq(f(a, b))\nr\nq(f(a, b))\n", "p\ng(b, a)\nq(g(b, a))\nr\nq(f(a, b))\n", 2, []int{2}},
		"the last line without a newline": {"q\nf(a, b)", "q\ng(b, a)", 1, nil},
	} {
		list, err := ofFile("f", c.code, swaps(c.code, c.stays))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		got, err := claudeCodeApplies(c.code, list)
		if err != nil || got != c.right || len(list) != c.edits {
			t.Errorf("%s: %d edits give %q, %v", name, len(list), got, err)
		}
	}
}

func TestAnEditThatWouldChangeTooMuchIsRefused(t *testing.T) {
	const code = "f(a, b)\nr\nq(f(a, b))\n"
	if list, err := ofFile("f", code, swaps(code, []int{1})); err == nil {
		t.Errorf("the first line cannot be told from the last one, and the edits are %v", list)
	}
}

func swaps(code string, stays []int) []place {
	const swap = "f(a, b)"
	places, seen := []place{}, 0
	for at := strings.Index(code, swap); at >= 0; seen++ {
		if !slices.Contains(stays, seen) {
			places = append(places, place{At: at, Old: swap, New: []string{"unused", "g(b, a)"}})
		}
		next := strings.Index(code[at+len(swap):], swap)
		if next < 0 {
			break
		}
		at += len(swap) + next
	}
	return places
}

func TestTheSingleEditsOfEveryJobGiveItsRightResult(t *testing.T) {
	_, plan := rewritePlan(t)
	for _, task := range plan.Queue {
		source, err := inputs.Fetch(t.Context(), task.Repo, plan.Inputs[task.Repo].Pin())
		if err != nil {
			t.Fatal(err)
		}
		hand, err := edits(filepath.Join(task.Dir, "check"), source)
		if err != nil {
			t.Fatal(err)
		}
		calls := map[string][]edit{}
		for line := range strings.Lines(hand.text) {
			var e edit
			if err := json.Unmarshal([]byte(line), &e); err != nil {
				t.Fatal(err)
			}
			calls[e.File] = append(calls[e.File], e)
		}
		imports, _, err := read(filepath.Join(task.Dir, "check", "imports.jsonl"))
		if err != nil && (task.ID == "go-ioutil" || !errors.Is(err, os.ErrNotExist)) {
			t.Fatal(err)
		}
		count := 0
		for name, places := range placesOf(t, task) {
			raw, err := os.ReadFile(filepath.Join(source, name))
			if err != nil {
				t.Fatal(err)
			}
			places = slices.DeleteFunc(places, func(p place) bool { return p.Free })
			count += len(places)
			code := string(raw)
			got, err := claudeCodeApplies(code, calls["/work/repo/"+name])
			if err != nil || got != rightText(code, slices.Concat(imports[name], places), 0, len(code)) {
				t.Errorf("%s: the edits of %s end in another text, %v", task.ID, name, err)
			}
		}
		if count != hand.places {
			t.Errorf("%s: %d places are counted, not %d", task.ID, hand.places, count)
		}
	}
}

func TestEveryListIsWhatTheParserOfTheLanguageFinds(t *testing.T) {
	root, plan := rewritePlan(t)
	again := againPlan(t, root)
	var of struct{ Jobs map[string]string }
	if _, err := toml.DecodeFile(filepath.Join(root, "sessions", "comby-again", "places.toml"), &of); err != nil || len(of.Jobs) != len(again.Queue) {
		t.Fatalf("%d of %d jobs say how their places are found: %v", len(of.Jobs), len(again.Queue), err)
	}
	folder := filepath.Join(root, "sessions", "rewrite", "right")
	finder := filepath.Join(t.TempDir(), "right")
	if text, err := exec.CommandContext(t.Context(), "go", "build", "-o", finder, folder).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, text)
	}
	for _, task := range plan.Queue {
		_, job, _ := strings.Cut(task.ID, "-")
		lists := map[string]string{"places.jsonl": job}
		if task.ID == "go-ioutil" {
			lists["imports.jsonl"] = job + "-imports"
		}
		t.Run(task.ID, func(t *testing.T) { sameLists(t, plan, task, finder, folder, lists) })
	}
	for _, task := range again.Queue {
		t.Run(task.ID, func(t *testing.T) {
			sameLists(t, again, task, finder, folder, map[string]string{"places.jsonl": of.Jobs[task.ID]})
		})
	}
}

func sameLists(t *testing.T, plan *session.Plan, task session.Task, finder, folder string, lists map[string]string) {
	t.Helper()
	in, err := mounts(t.Context(), plan, []string{task.Repo, "typescript"})
	if err != nil {
		t.Fatal(err)
	}
	for name, job := range lists {
		var found bytes.Buffer
		if strings.HasPrefix(task.ID, "go-") {
			cmd := exec.CommandContext(t.Context(), finder, job, in[task.Repo])
			cmd.Stdout = &found
			err = cmd.Run()
		} else {
			box := sandbox.Box{Inputs: map[string]string{"right": folder, "source": in[task.Repo], "typescript": in["typescript"]}}
			_, err = session.Containers(t.Context(), box, "node /inputs/right/right.mjs '"+job+"' /inputs/source /inputs/typescript/package/lib/typescript.js", func(_ time.Duration, line []byte) {
				found.Write(append(bytes.TrimRight(line, "\n"), '\n'))
			})
		}
		if err != nil {
			t.Fatal(err)
		}
		stored, err := os.ReadFile(filepath.Join(task.Dir, "check", name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(stored, found.Bytes()) {
			t.Errorf("%s has %d lines and the parser finds %d", name, bytes.Count(stored, []byte("\n")), bytes.Count(found.Bytes(), []byte("\n")))
		}
	}
}

func againPlan(t *testing.T, root string) *session.Plan {
	t.Helper()
	plan, err := session.Load(t.Context(), filepath.Join(root, "sessions", "comby-again.toml"), inputs.Fetch)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestOneJobReplacesItsOwnResultsAndNoOther(t *testing.T) {
	order := []string{"a", "b", "c"}
	old := []row{{Job: "a", Side: "sed"}, {Job: "b", Side: "sed", Tokens: 1}, {Job: "b", Side: "comby", Tokens: 1}, {Job: "gone"}}
	got := merged(merged(old, []row{{Job: "c", Side: "sed"}}, order), []row{{Job: "b", Side: "sed", Tokens: 2}}, order)
	want := []row{{Job: "a", Side: "sed"}, {Job: "b", Side: "sed", Tokens: 2}, {Job: "c", Side: "sed"}}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %v", got)
	}
}

func TestTheReadmeSaysWhatThePlanAndTheListsHold(t *testing.T) {
	root, plan := rewritePlan(t)
	raw, err := os.ReadFile(filepath.Join(root, "sessions", "rewrite", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	lines := regexp.MustCompile("(?m)^\\| `([a-z-]+)` \\| \\[[^]]+\\]\\((\\S+)/tree/([0-9a-f]{40})\\) \\| (\\d+)(?:, and (\\d+) that may change)? \\|").FindAllStringSubmatch(text, -1)
	if len(lines) != len(plan.Queue) {
		t.Errorf("the table has %d jobs and the plan has %d", len(lines), len(plan.Queue))
	}
	for _, task := range plan.Queue {
		must, may := 0, 0
		for _, places := range placesOf(t, task) {
			for _, p := range places {
				if p.Free {
					may++
				} else {
					must++
				}
			}
		}
		from, free := plan.Inputs[task.Repo], ""
		if may > 0 {
			free = fmt.Sprint(may)
		}
		want := []string{task.ID, from.URL, from.Commit, fmt.Sprint(must), free}
		if !slices.ContainsFunc(lines, func(line []string) bool { return slices.Equal(line[1:], want) }) {
			t.Errorf("no line of the table says %q", want)
		}
	}
	set, err := outside.Load(filepath.Join(root, "sessions", "held-out", "rewrite", "1"))
	if err != nil {
		t.Fatal(err)
	}
	counts := set.Count(set.Judged[len(set.Judged)-1])
	right, wrong := counts[outside.Change{Right: true}.Kind()], counts[outside.Change{}.Kind()]
	jobs := len(plan.Queue)
	first, all := plan.Sizes["stage1"].Runs*jobs, plan.Sizes["final"].Runs*jobs
	for _, said := range []string{
		fmt.Sprintf("refuses %d of the %d right ones and lets %d of the %d wrong ones pass", right.Misjudged, right.All, wrong.Misjudged, wrong.All),
		fmt.Sprintf("leaves %d of the %d to readers, %d right ones and %d wrong ones", right.Unclear+wrong.Unclear, right.All+wrong.All, right.Unclear, wrong.Unclear),
		fmt.Sprintf("Over the %d jobs", jobs),
		fmt.Sprintf("184 of 8192, or %.1f of 100", 100*stats.SignTest(11, jobs-11)),
		fmt.Sprintf("With 10 of 13 it would be %.1f of 100", 100*stats.SignTest(10, jobs-10)),
		fmt.Sprintf("We chose %d pairs", all),
		fmt.Sprintf("first part, %d of %d pairs", first, all),
	} {
		if !strings.Contains(text, said) {
			t.Errorf("the page does not say %q", said)
		}
	}
}

func rewritePlan(t *testing.T) (string, *session.Plan) {
	t.Helper()
	if testing.Short() {
		t.Skip("needs pinned downloads")
	}
	root, err := repo.Root()
	if err != nil {
		t.Fatal(err)
	}
	one, err := load(t.Context(), root, "comby")
	if err != nil {
		t.Fatal(err)
	}
	return root, one.plan
}

func placesOf(t *testing.T, task session.Task) map[string][]place {
	t.Helper()
	files, _, err := read(filepath.Join(task.Dir, "check", "places.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	return files
}
