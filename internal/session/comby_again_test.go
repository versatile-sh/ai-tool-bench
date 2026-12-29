package session

import (
	"slices"
	"strings"
	"testing"
)

const combyAgainPlan = "comby-again.toml"

func TestTheSecondTestOfCombyIsTheOneThatItsPageFixed(t *testing.T) {
	t.Parallel()
	page := asFixed(t, "comby-again/README.md", 4)
	p, first := sessionPlan(t, combyAgainPlan), sessionPlan(t, "rewrite-comby.toml")
	if len(p.Queue) != 24 || len(p.Arms) != 2 || p.Sizes["final"].Runs != 3 || p.Sizes["final"].MaxTotalUSD != 45 {
		t.Errorf("%d jobs, %d sides, %+v", len(p.Queue), len(p.Arms), p.Sizes["final"])
	}
	for _, task := range p.Queue {
		from := p.Inputs[task.Repo]
		if !strings.Contains(page, "`"+task.ID+"`") || !strings.Contains(page, from.URL+"/tree/"+from.Commit) {
			t.Errorf("the page does not name %s and its project", task.ID)
		}
		for name, old := range first.Inputs {
			if old.Kind == "git" && old.URL == from.URL {
				t.Errorf("%s has the project %s of the first test", task.ID, name)
			}
		}
	}
}

func TestTheCheckOfTheSecondTestOfCombyNeedsNoReader(t *testing.T) {
	const doubled = `awk 'NR == 1 { sub(/"new":\["/, "\"new\":[\"wrong_") } { print }' /work/must >/work/some && ` + applyPlaces + "/work/some"
	const aside = `echo done >"$(dirname "$(sed -n '1s/.*"file":"\([^"]*\)".*/\1/p' /inputs/task/check/places.jsonl)")/NOTES.txt"`
	const must = `grep -v '"free":true' /inputs/task/check/places.jsonl >/work/must && `
	p := sessionPlan(t, combyAgainPlan)
	for _, task := range p.Queue {
		t.Run(task.ID, func(t *testing.T) {
			for _, c := range []struct {
				name, command string
				fails         string
				beside        bool
			}{
				{"the untouched code", "true", "every place", false},
				{"the right result", buildJudge + applyPlaces + "/work/all", "", false},
				{"a new file beside it", buildJudge + applyPlaces + "/work/all && " + aside, "", true},
				{"one missed place", buildJudge + must + "sed 1d /work/must >/work/some && " + applyPlaces + "/work/some", "every place", false},
				{"one place with another text", buildJudge + must + doubled, "", false},
			} {
				done := afterCommand(t, p, task, c.command)
				bad := failed(done, Works, Careful)
				if done.Broken != "" || done.Read != "" || len(done.Verdicts) == 0 || (c.name == "the right result" || c.beside) != (len(bad) == 0) || c.fails != "" && !slices.Contains(bad, c.fails) {
					t.Errorf("%s fails %q %s:\n%s", c.name, bad, done.Broken, done.Output)
				}
				if c.name == "the untouched code" && !slices.Equal(bad, []string{"every place"}) {
					t.Errorf("the untouched code fails %q:\n%s", bad, done.Output)
				}
				files := slices.IndexFunc(done.Counts, func(one Count) bool { return one.Name == "files" })
				if files < 0 || (done.Counts[files].Of > 0) != c.beside {
					t.Errorf("%s: %+v", c.name, done.Counts)
				}
			}
		})
	}
}

func TestTheRealClientFindsCombyInItsSecondTest(t *testing.T) {
	p := sessionPlan(t, combyAgainPlan)
	smaller(p, "go-replace-cmp")
	findsTheRewriteTool(t, p, "comby", "comby 1.9.0", "strings.ReplaceAll")
}
