package session

import (
	"os"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const onePart = `
[[parts]]
name = "short-text"
groups = ["g"]
arms = ["none"]
max_total_usd = { big = 4 }
[parts.estimate]
input = 7
group_time = "1m"
spreads = [{ runs = 0.2, libraries = 0.1 }]
`

func TestAPartHasItsOwnJobsSidesAndLimits(t *testing.T) {
	task := strings.Replace(smallTask, `group = "`+groupOf(t)+`"`, `group = "g"`, 1)
	p, err := load(t, written(t, smallPlan+onePart, task))
	if err != nil {
		t.Fatal(err)
	}
	whole, err := p.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	if p.Choose("") == nil || p.Choose("other") == nil {
		t.Error("a part that is not there was chosen")
	}
	if err := p.Choose("short-text"); err != nil {
		t.Fatal(err)
	}
	if err := p.Use("big"); err != nil {
		t.Fatal(err)
	}
	if len(p.Arms) != 1 || len(p.Queue) != 1 || p.Sizes["big"].MaxTotalUSD != 8 || p.Sizes["small"].MaxTotalUSD != 10 || p.Estimate.Input != 7 {
		t.Errorf("%d arms, %d tasks, %+v, %+v", len(p.Arms), len(p.Queue), p.Sizes, p.Estimate)
	}
	if part, err := p.Fingerprint(); err != nil || part == whole {
		t.Errorf("a part with fewer sides has the fingerprint of the whole plan: %v", err)
	}
	if p.Choose("") != nil || p.Choose("short-text") == nil {
		t.Error("a plan without parts takes a name")
	}
	for _, c := range [][2]string{
		{`"short-text"`, `"../x"`}, {`["g"]`, `["h"]`}, {`["none"]`, `["tool"]`}, {`["none"]`, `["none", "none"]`}, {`["none"]`, `["none", "other"]`},
		{`big = 4`, `huge = 4`}, {`group_time = "1m"`, ""}, {`groups = ["g"]`, "groups = []"},
	} {
		if _, err := load(t, written(t, smallPlan+strings.Replace(onePart, c[0], c[1], 1), task)); err == nil {
			t.Errorf("%s was accepted", c[1])
		}
	}
	p, err = load(t, written(t, smallPlan+onePart, task))
	if err != nil {
		t.Fatal(err)
	}
	p.Queue = append(p.Queue, Task{ID: "left", Group: "nobody"})
	if err := p.validateParts(); err == nil {
		t.Error("a group without a part was accepted")
	}
}

func TestTwoPartsWithTheSameSidesAreTwoRecordings(t *testing.T) {
	dir := written(t, smallPlan+onePart+strings.Replace(onePart, "short-text", "long-text", 1), strings.Replace(smallTask, `group = "`+groupOf(t)+`"`, `group = "g"`, 1))
	prints, settings := map[string]bool{}, map[string]bool{}
	for _, name := range []string{"short-text", "long-text"} {
		p, err := load(t, dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := p.Choose(name); err != nil {
			t.Fatal(err)
		}
		whole, err := p.Fingerprint()
		if err != nil {
			t.Fatal(err)
		}
		jobs, err := p.Settings()
		if err != nil {
			t.Fatal(err)
		}
		prints[whole], settings[jobs[p.Queue[0].ID]] = true, true
	}
	if len(prints) != 2 || len(settings) != 2 {
		t.Errorf("two parts have %d fingerprints and %d settings of the same job", len(prints), len(settings))
	}
}

func TestAPartCanHaveAModelOfItsOwn(t *testing.T) {
	task := strings.Replace(smallTask, `group = "`+groupOf(t)+`"`, `group = "g"`, 1)
	other := strings.Replace(onePart, `name = "short-text"`, "name = \"other-model\"\nmodel = \"big\"", 1)
	dir := written(t, smallPlan+onePart+other, task)
	for _, c := range []struct {
		part, model, refused string
		session, big, small  float64
	}{
		{"short-text", "m", "", 1, 4, 5},
		{"other-model", "big", "m", 2, 4, 10},
	} {
		p, err := load(t, dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := p.Choose(c.part); err != nil {
			t.Fatal(err)
		}
		if p.Model != c.model || p.MaxSessionUSD != c.session || p.Sizes["big"].MaxTotalUSD != c.big || p.Sizes["small"].MaxTotalUSD != c.small {
			t.Errorf("%s runs with %s, $%v a session and %+v", c.part, p.Model, p.MaxSessionUSD, p.Sizes)
		}
		if c.refused != "" && p.Use(c.refused) == nil {
			t.Errorf("%s was recorded with %s", c.part, c.refused)
		}
	}
	if _, err := load(t, written(t, smallPlan+strings.Replace(other, `"big"`, `"unknown"`, 1), task)); err == nil {
		t.Error("a part with a model that the plan does not have was accepted")
	}
}

func TestEveryPartHasACaseOfItsOwn(t *testing.T) {
	for _, c := range []struct{ plan, part, want string }{
		{"sessions/plan.toml", "", "sessions/case.toml"},
		{"sessions/rewrite-comby.toml", "", "sessions/rewrite-comby-case.toml"},
		{"sessions/reading.toml", "toon", "sessions/reading/cases/toon.toml"},
		{"sessions/skills/a/plan.toml", "", "sessions/skills/a/case.toml"},
		{"sessions/skills/a/plan.toml", "haiku", "sessions/skills/a/cases/haiku.toml"},
	} {
		if got := Declared(c.plan, c.part); got != c.want {
			t.Errorf("the part %q of %s is declared in %s, not in %s", c.part, c.plan, got, c.want)
		}
	}
}

func TestAFolderOfAnotherPartIsRefused(t *testing.T) {
	r := recorder(t, newStage(), 1, 100)
	r.Plan.Part = "one"
	if rec := record(t, r); rec.Part != "one" {
		t.Errorf("the recording holds the part %q", rec.Part)
	}
	raw, err := os.ReadFile(r.file())
	if err != nil || !strings.Contains(string(raw), `"part": "one"`) {
		t.Errorf("sessions.json does not name the part: %v", err)
	}
	for _, other := range []string{"two", ""} {
		r.Plan.Part = other
		if _, err := r.Record(t.Context()); err == nil || !strings.Contains(err.Error(), "another folder") {
			t.Errorf("the part %q gave %v", other, err)
		}
		if _, err := r.Plan.Read(r.Out); err == nil || !strings.Contains(err.Error(), "another folder") {
			t.Errorf("the part %q was read: %v", other, err)
		}
	}
	if now, err := os.ReadFile(r.file()); err != nil || string(now) != string(raw) {
		t.Errorf("the refused recorder changed the file: %v", err)
	}
}

func groupOf(t *testing.T) string {
	t.Helper()
	p, err := load(t, written(t, smallPlan, smallTask))
	if err != nil {
		t.Fatal(err)
	}
	return p.Queue[0].Group
}

func TestTheVariablesOfAJobReachOnlyTheInstallation(t *testing.T) {
	s := newStage()
	s.say = func(_ string, box sandbox.Box) ([]string, int) {
		if box.Env["FILES"] != "" {
			t.Error("the agent sees a variable of the installation")
		}
		return []string{goodEnd}, 0
	}
	r := recorder(t, s, 1, 100)
	r.Plan.Queue[0].Env = map[string]string{"FILES": "a.js"}
	record(t, r)
	seen := 0
	for _, boxes := range s.boxes {
		for _, box := range boxes {
			if box.Env["FILES"] == "a.js" {
				seen++
			}
		}
	}
	if seen != 3 {
		t.Errorf("%d of 3 installations have the variable", seen)
	}
	for _, name := range []string{"ARM", "KEY", "OTHER", "PATH"} {
		if r.Plan.validateEnv(Task{Env: map[string]string{name: "x"}}) == nil {
			t.Errorf("a job may replace %s", name)
		}
	}
}
