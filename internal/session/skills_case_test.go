package session

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/engine"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func withCounts(t *testing.T, p *Plan, size Size, declared string) *Recording {
	t.Helper()
	var c struct {
		Metrics []struct{ Field, Better string }
	}
	if _, err := toml.DecodeFile(declared, &c); err != nil {
		t.Fatal(err)
	}
	rec, known := madeUp(t, p, size), asJSON(t, Measures{})
	for i := range rec.Sessions {
		row := &rec.Sessions[i]
		side := slices.IndexFunc(p.Arms, func(a Arm) bool { return a.Name == row.Arm })
		if p.Arms[side].Skill != "" {
			row.Started = new(row.Run != 2)
		}
		for _, metric := range c.Metrics {
			if strings.Contains(known, `"`+metric.Field+`":`) {
				continue
			}
			right := len(p.Arms) - side
			if metric.Better == "higher" {
				right = side + 1
			}
			row.Counts = append(row.Counts, Count{Name: strings.TrimSuffix(metric.Field, "_pct"), Right: right, Of: len(p.Arms) + 1})
		}
	}
	return rec
}

func publishMadeUp(t *testing.T, p *Plan, size Size, prepare func(*Publication, *Recording)) (manifest.Case, result.Result) {
	t.Helper()
	return publishFrom(t, p, "plan.toml", size, prepare)
}

func publishFrom(t *testing.T, p *Plan, file string, size Size, prepare func(*Publication, *Recording)) (manifest.Case, result.Result) {
	t.Helper()
	declared, cases := Declared(filepath.Join(p.Dir, file), p.Part), t.TempDir()
	publication, rec := Publication{Plan: p, Size: size, Declared: declared, Cases: cases}, withCounts(t, p, size, declared)
	prepare(&publication, rec)
	id, err := publication.Write(rec)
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
	if err := Recount(filepath.Join(cases, id)); err != nil {
		t.Error(err)
	}
	for _, one := range out.Comparisons {
		for _, metric := range c.Metrics {
			numbers, counted := one.Metrics.Get(metric.Name)
			answers, answered := one.Outcomes.Get(metric.Name)
			if jobs := numbers.N + answers.Better + answers.Worse + answers.Equal; counted == answered || jobs != len(p.Queue) {
				t.Errorf("%s against %s: %s compares %d jobs", one.Arm, one.Against, metric.Name, jobs)
			}
		}
	}
	return c, out
}

func asItIs(*Publication, *Recording) {}

func everyPartOfASkill(t *testing.T) map[string]*Plan {
	t.Helper()
	paths, err := filepath.Glob("../../sessions/skills/*/plan.toml")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no test of a skill was found: %v", err)
	}
	all := map[string]*Plan{}
	for _, path := range paths {
		read := func() *Plan {
			p, err := Load(t.Context(), path, nil)
			if err != nil {
				t.Fatal(err)
			}
			return p
		}
		whole := read()
		if len(whole.Parts) == 0 {
			all[path] = whole
		}
		for _, part := range whole.Parts {
			p := read()
			if err := p.Choose(part.Name); err != nil {
				t.Fatal(err)
			}
			all[path+" "+part.Name] = p
		}
	}
	return all
}

func TestTheCaseOfASkillCanBePublishedBeforeAnythingIsRecorded(t *testing.T) {
	for name, p := range everyPartOfASkill(t) {
		t.Run(strings.TrimPrefix(name, "../../sessions/skills/"), func(t *testing.T) {
			jobs := len(p.Queue)
			c, _ := publishMadeUp(t, p, p.Sizes["first"], asItIs)
			if want := fmt.Sprintf("first part, %d of %d pairs", jobs, 5*jobs); c.Harness.Provisional != want {
				t.Errorf("the first part says %q", c.Harness.Provisional)
			}
			c, out := publishMadeUp(t, p, p.Sizes["final"], asItIs)
			if c.Harness.Provisional != "" || len(c.Arms) != len(p.Arms) {
				t.Errorf("%q, with the sides %+v", c.Harness.Provisional, c.Arms)
			}
			for i, side := range c.Arms {
				if role := map[string]string{"tool": "candidate"}[p.Arms[i].Role]; side.Name != p.Arms[i].Name || side.Role != role && side.Role != p.Arms[i].Role {
					t.Errorf("the plan has %s as %s, and the case has %s as %s", p.Arms[i].Name, p.Arms[i].Role, side.Name, side.Role)
				}
				if used := side.ToolRuns; (used != nil) != (p.Arms[i].Skill != "") || used != nil && (used.Used != 4*jobs || used.Of != 5*jobs) {
					t.Errorf("%s: the case says %+v about the skill", side.Name, used)
				}
			}
			for _, one := range out.Comparisons {
				if decides := one.Metrics[0].Value.Verdict; decides != "improves" {
					t.Errorf("%s against %s: %s", one.Arm, one.Against, decides)
				}
			}
		})
	}
}
