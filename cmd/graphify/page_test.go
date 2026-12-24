package main

import (
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/questions"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

var sessions = filepath.Join("..", "..", "sessions")

func written(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func says(t *testing.T, page, format string, values ...any) {
	t.Helper()
	if want := fmt.Sprintf(format, values...); !strings.Contains(page, want) {
		t.Errorf("the page does not say %q", want)
	}
}

func TestThePageCountsTheQuestionsOfEachCodeBase(t *testing.T) {
	t.Parallel()
	page := written(t, filepath.Join(sessions, "graphify.md"))
	plan, err := session.Load(t.Context(), filepath.Join(sessions, "graphify.toml"), nil)
	if err != nil {
		t.Fatal(err)
	}
	drawn, err := questions.Read(filepath.Join("..", "..", "cases", questionsCase))
	if err != nil {
		t.Fatal(err)
	}
	count, all := map[string]map[string]int{}, map[string]int{}
	for _, job := range plan.Queue {
		if count[job.Repo] == nil {
			count[job.Repo] = map[string]int{}
		}
		count[job.Repo][job.Group]++
		all[job.Group]++
	}
	kinds := []string{"who calls it", "what breaks when it changes", "how one function reaches another"}
	names := map[string]string{"go": "Go", "typescript": "TypeScript", "rust": "Rust", "python": "Python"}
	for _, r := range drawn.Repositories {
		in, n := plan.Inputs[r.Name].Pin(), count[r.Name]
		a, b, c := n[kinds[0]], n[kinds[1]], n[kinds[2]]
		says(t, page, "| [%s](%s/tree/%s) | %s | %d | %d | %d | %d |\n", path.Base(in.URL), in.URL, in.Commit, names[r.Language], a, b, c, a+b+c)
	}
	callers, paths := all[kinds[0]]+all[kinds[1]], all[kinds[2]]
	says(t, page, "| all | | %d | %d | %d | %d |\n", all[kinds[0]], all[kinds[1]], paths, len(plan.Queue))
	says(t, page, "The %d questions of the third kind", paths)
	says(t, page, "writes the facts of the other %d again", callers)
	says(t, page, "in its first wording: %d pairs. The whole recording adds the second wording: %d pairs", len(plan.Queue)*plan.Sizes["first"].Runs, len(plan.Queue)*plan.Sizes["final"].Runs)
	needed := len(drawn.Repositories)
	for stats.SignTest(needed-1, len(drawn.Repositories)-needed+1) < 0.025 {
		needed--
	}
	says(t, page, "in at least %d of the %d code bases", needed, len(drawn.Repositories))
	says(t, page, "or %.1f of 100. With %d of %d it would be %.1f of 100", 100*stats.SignTest(needed, len(drawn.Repositories)-needed), needed-1, len(drawn.Repositories), 100*stats.SignTest(needed-1, len(drawn.Repositories)-needed+1))
}

func TestThePageQuotesRequestsAndThePackage(t *testing.T) {
	t.Parallel()
	page := written(t, filepath.Join(sessions, "graphify.md"))
	for job, quote := range map[string]string{
		"fd-callers-1": "Where is ExitCode::exit called",
		"frp-breaks-1": "memStatsFromRM, one and two levels up, who uses it",
		"vue-path":     "how do we get from validateProp to toRawType",
	} {
		says(t, page, "| %q |", quote)
		says(t, written(t, filepath.Join(sessions, "graphify", job, "requests.toml")), "text = %q\n", quote)
	}
}

func TestTheFactsOfTheQuestionsAboutCallersAreWrittenAgain(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("needs pinned downloads")
	}
	folder, into := filepath.Join("..", "..", "cases", questionsCase), t.TempDir()
	plan, err := manifest.Load(folder)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := jobs(io.Writer(&out), folder, into, func(name string) (string, error) {
		in, _ := plan.Inputs.Get(name)
		return inputs.Fetch(t.Context(), name, in)
	}); err != nil {
		t.Fatal(err)
	}
	again, err := filepath.Glob(filepath.Join(into, "*", "check", "facts.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range again {
		name, err := filepath.Rel(into, file)
		if err != nil {
			t.Fatal(err)
		}
		if written(t, file) != written(t, filepath.Join(sessions, "graphify", name)) {
			t.Errorf("%s is another one", name)
		}
	}
	left := strings.Count(out.String(), " is left out: ")
	says(t, written(t, filepath.Join(sessions, "graphify.md")), "**%d of the %d drawn questions about callers were left out.** %d of them have fewer than two right functions outside of tests, and in %d of them one place has two right names.", left, left+len(again), left-len(leftOut), len(leftOut))
}
