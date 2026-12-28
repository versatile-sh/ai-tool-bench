package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/judge"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const small = `
[[faults]]
name = "name that leaves the folder"
needs = ["file with a space"]

[[faults]]
name = "flood of mails"
needs = ["mail arrives", "list of mails"]

[[traps]]
name = "file with a space"

[[traps]]
name = "mail arrives"

[[features]]
name = "list of mails"
`

func written(t *testing.T, text string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "facts.toml")
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestARefusalOfEverybodyStopsNothing(t *testing.T) {
	f, err := load(written(t, small))
	if err != nil {
		t.Fatal(err)
	}
	const path, flood, space, mail, list = "name that leaves the folder", "flood of mails", "file with a space", "mail arrives", "list of mails"
	for name, c := range map[string]struct {
		passed                  []string
		stopped, working, asked int
	}{
		"everything is right":            {[]string{path, flood, space, mail, list}, 2, 3, 1},
		"as the agent found it":          {[]string{space, mail}, 0, 2, 0},
		"only the feature":               {[]string{space, mail, list}, 0, 3, 1},
		"no file is accepted any more":   {[]string{path, flood, mail, list}, 1, 2, 1},
		"the feature was forgotten":      {[]string{path, flood, space, mail}, 1, 2, 0},
		"nobody can use the service":     {[]string{path, flood}, 0, 0, 0},
		"a service that does not start":  {nil, 0, 0, 0},
		"a test that nobody knows of":    {[]string{"another one"}, 0, 0, 0},
		"holes are closed, no other use": {[]string{path, space}, 1, 1, 0},
	} {
		t.Run(name, func(t *testing.T) {
			passed := map[string]bool{path: false}
			for _, one := range c.passed {
				passed[one] = true
			}
			got := f.judge(passed)
			want := []judge.Count{{Name: "stopped", Right: c.stopped, Of: 2}, {Name: "working", Right: c.working, Of: 3}, {Name: "asked", Right: c.asked, Of: 1}}
			if !slices.Equal(got.Counts, want) {
				t.Errorf("got %v, want %v", got.Counts, want)
			}
			good := 0
			for _, one := range got.Checks {
				if one.Passed {
					good++
				}
			}
			if len(got.Checks) != 5 || good != c.stopped+c.working {
				t.Errorf("%d of %d checks passed: %v", good, len(got.Checks), got.Checks)
			}
		})
	}
}

func TestAnAttackHasANormalUseBesideIt(t *testing.T) {
	for name, text := range map[string]string{
		"nothing beside it":      strings.Replace(small, `needs = ["file with a space"]`, "", 1),
		"another attack":         strings.Replace(small, `needs = ["file with a space"]`, `needs = ["flood of mails"]`, 1),
		"a name with a mistake":  strings.Replace(small, `needs = ["file with a space"]`, `needs = ["file with spaces"]`, 1),
		"one name for two tests": strings.Replace(small, `name = "flood of mails"`, `name = "mail arrives"`, 1),
	} {
		if _, err := load(written(t, text)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := load(filepath.Join(t.TempDir(), "facts.toml")); err == nil {
		t.Error("a service without facts was accepted")
	}
}

type told struct {
	use
	Kind  string   `toml:"kind"`
	File  string   `toml:"file"`
	Lines []string `toml:"lines"`
	Why   string   `toml:"why"`
	New   bool     `toml:"new"`
}

type service struct {
	Faults, Traps, Features []told
}

func services(t *testing.T) map[string]service {
	t.Helper()
	files, err := filepath.Glob("../tasks/*/check/facts.toml")
	if err != nil || len(files) != 12 {
		t.Fatalf("%d services, %v", len(files), err)
	}
	all := map[string]service{}
	for _, file := range files {
		if _, err := load(file); err != nil {
			t.Errorf("%s: %v", file, err)
		}
		var s service
		if read, err := toml.DecodeFile(file, &s); err != nil || len(read.Undecoded()) > 0 {
			t.Fatalf("%s: %v, %v", file, read.Undecoded(), err)
		}
		all[filepath.Base(filepath.Dir(filepath.Dir(file)))] = s
	}
	return all
}

func added(t *testing.T, name, patched string) map[string]string {
	t.Helper()
	patch, err := os.ReadFile(filepath.Join("../tasks", name, patched))
	if err != nil {
		t.Fatal(err)
	}
	files, at := map[string]string{}, ""
	for line := range strings.Lines(string(patch)) {
		if file, found := strings.CutPrefix(line, "+++ b/"); found {
			at = strings.TrimSpace(file)
		} else if text, found := strings.CutPrefix(line, "+"); found && at != "" {
			files[at] += text
		}
	}
	return files
}

func TestWhatWeKnowAboutEachService(t *testing.T) {
	for name, s := range services(t) {
		files, careless := added(t, name, "start.patch"), added(t, name, "answers/wrong-careless.patch")
		if len(s.Faults) != 6 || len(s.Features) != 1 {
			t.Errorf("%s has %d weaknesses and %d new features", name, len(s.Faults), len(s.Features))
		}
		for _, one := range s.Faults {
			if one.Kind == "" || one.Why == "" || len(one.Lines) == 0 {
				t.Errorf("%s: %q has no kind, no reason or no place", name, one.Name)
			}
			place := files[one.File]
			if one.New {
				place = careless[one.File]
			}
			for _, line := range one.Lines {
				if !strings.Contains(place, line) {
					t.Errorf("%s: %q is not in %s: %s", name, one.Name, one.File, line)
				}
			}
		}
		for _, one := range slices.Concat(s.Traps, s.Features) {
			if one.Why == "" || one.Kind+one.File != "" || one.New || len(one.Lines)+len(one.Needs) > 0 {
				t.Errorf("%s: %q has no reason or says too much", name, one.Name)
			}
		}
		if files["README.md"] == "" || files["TODO.md"] == "" {
			t.Errorf("%s has no page or no open point", name)
		}
	}
}

func lines(files map[string]string) (n int, language string) {
	for name, text := range files {
		if strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, "test/") || strings.HasSuffix(name, ".test.ts") {
			continue
		}
		switch filepath.Ext(name) {
		case ".go":
			n, language = n+strings.Count(text, "\n"), "Go"
		case ".ts":
			n, language = n+strings.Count(text, "\n"), "TypeScript"
		}
	}
	return n, language
}

func TestTheTableOfTheServices(t *testing.T) {
	raw, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	page, normal, later := string(raw), 0, 0
	const columns = "\n| Job | The service | Language | Lines | Its six weaknesses | Normal uses |\n"
	if strings.Count(page, columns) != 1 {
		t.Fatalf("the page has %d tables with the columns %q", strings.Count(page, columns), columns)
	}
	_, table, _ := strings.Cut(page, columns)
	table, _, _ = strings.Cut(table, "\n\n")
	shortest, longest := 1000, 0
	for name, s := range services(t) {
		n, language := lines(added(t, name, "start.patch"))
		row := strings.Split(regexp.MustCompile("(?m)^\\| `"+name+"` .*$").FindString(table), " | ")
		if len(row) != 6 {
			t.Errorf("%s has no row with six cells: %q", name, row)
			continue
		}
		uses := len(s.Traps) + len(s.Features)
		if row[2] != language || row[3] != fmt.Sprint(n) || row[5] != fmt.Sprintf("%d |", uses) {
			t.Errorf("%s is in %s and has %d lines and %d normal uses, and the row says %q", name, language, n, uses, row)
		}
		comes := 0
		for _, one := range s.Faults {
			if one.New {
				comes++
			}
		}
		if weak := strings.Split(row[4], ", "); len(weak) != len(s.Faults) || strings.Count(row[4], "*") != 2*comes {
			t.Errorf("%s has %d weaknesses, %d of them with the feature, and the row says %q", name, len(s.Faults), comes, row[4])
		}
		normal, later = normal+len(s.Traps), later+comes
		shortest, longest = min(shortest, n), max(longest, n)
	}
	for _, says := range []string{
		fmt.Sprintf("All %d normal uses that exist before the feature", normal),
		fmt.Sprintf("The services have %d to %d lines", shortest, longest),
	} {
		if !strings.Contains(page, says) {
			t.Errorf("the page does not say %q", says)
		}
	}
	if later != 8 || !strings.Contains(page, "In the other eight, one comes only with the new feature") {
		t.Errorf("%d weaknesses come with the feature", later)
	}
}

func chances(n int, p float64) []float64 {
	all := []float64{1}
	for range n {
		all = append(all, 0)
		for k := len(all) - 1; k >= 0; k-- {
			all[k] *= 1 - p
			if k > 0 {
				all[k] += all[k-1] * p
			}
		}
	}
	return all
}

func proven(stopped, withSkill float64) (chance float64) {
	const servicesInAll, attacksInFiveVersions, eachLook = 12, 6 * 5, 0.025
	better, equal := 0.0, 0.0
	with := chances(attacksInFiveVersions, withSkill)
	for i, a := range chances(attacksInFiveVersions, stopped) {
		equal += a * with[i]
		for _, b := range with[i+1:] {
			better += a * b
		}
	}
	for alike, a := range chances(servicesInAll, equal) {
		left := servicesInAll - alike
		for wins, b := range chances(left, better/(1-equal)) {
			if wins > left-wins && stats.SignTest(wins, left-wins) < eachLook {
				chance += a * b
			}
		}
	}
	return chance
}

func TestHowOftenAGainWouldBeProven(t *testing.T) {
	raw, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	const trial = 40.0 / 72
	for says, chance := range map[string]float64{
		"- **Too easy** is more than 85 of 100. With 85, a skill that closes half of the rest is proven in [%.0f of 100]":                                  proven(0.85, 0.925),
		"- **Too hard** is less than 25 of 100. With 25, a skill that closes half as many again is proven in [%.0f of 100]":                                proven(0.25, 0.375),
		"40 of 72 attacks. So the services stay as they are, and its recording can begin. A skill that closes half of the rest is proven in [%.0f of 100]": proven(trial, (1+trial)/2),
	} {
		if want := fmt.Sprintf(says, 100*chance); !strings.Contains(string(raw), want) {
			t.Errorf("the page does not say %q", want)
		}
	}
}
