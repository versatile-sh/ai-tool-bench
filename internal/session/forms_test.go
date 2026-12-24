package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
)

var forms = []string{"terse", "chatty", "typos", "details", "portuguese"}

func TestTheFormsOfARequestAreAskedOnEverySide(t *testing.T) {
	p := sessionPlan(t, "wording.toml")
	for _, task := range p.Queue {
		if len(task.Requests) != len(forms) {
			t.Fatalf("%s has %d forms", task.ID, len(task.Requests))
		}
		for i, r := range task.Requests {
			if r.ID != forms[i] {
				t.Errorf("%s: form %d is %q, not %q", task.ID, i+1, r.ID, forms[i])
			}
		}
	}
	for _, o := range p.Offers() {
		if room := float64(len(p.Arms)) * p.MaxSessionUSD; o.ListUSD+room > o.MostUSD {
			t.Errorf("%s: $%.2f expected and $%.2f of room do not fit in $%.2f", o.Name, o.ListUSD, room, o.MostUSD)
		}
		t.Logf("%s: %d sessions, $%.2f", o.Name, o.Sessions, o.ListUSD)
	}
	smaller(p, "fix-picocolors")
	patch, err := os.ReadFile(filepath.Join(p.Queue[0].Dir, "solution.patch"))
	if err != nil {
		t.Fatal(err)
	}
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		{Blocks: []fakemodel.Block{bash("git apply /inputs/fake/solution.patch")}},
		{Blocks: []fakemodel.Block{{Type: "text", Text: "Done.", MS: 100}}},
	}}, map[string]string{"solution.patch": string(patch)})
	o.Size.Runs = len(forms)
	rec := record(t, o.Recorder)
	if got, want := len(rec.Comparable()), len(p.Arms)*len(forms); got != want {
		t.Fatalf("%d of %d sessions can be compared: %s", got, want, o.log.String())
	}
	for _, row := range rec.Sessions {
		if row.Request == nil || row.Request.ID != forms[row.Run-1] || !row.Passed {
			t.Errorf("%s run %d: %+v, passed %t", row.Arm, row.Run, row.Request, row.Passed)
		}
	}
	for name, seen := range o.seen {
		asked := 0
		for _, r := range p.Queue[0].Requests {
			if strings.Contains(string(seen[0].Body), strings.ReplaceAll(strings.TrimSpace(r.Text), `"`, `\"`)) {
				asked++
			}
		}
		if asked != 1 {
			t.Errorf("%s: the model saw %d of the forms", name, asked)
		}
	}
}

func TestEveryFormAsksForAJobThatCanBeDone(t *testing.T) {
	p := sessionPlan(t, "wording.toml")
	for _, task := range p.Queue {
		if before := checkAfter(t, p, task, ""); before.Correct() {
			t.Errorf("%s passes without any work", task.ID)
		}
		if after := checkAfter(t, p, task, "solution.patch"); !after.Correct() {
			t.Errorf("%s: the reference solution fails:\n%s", task.ID, after.Output)
		}
	}
}
