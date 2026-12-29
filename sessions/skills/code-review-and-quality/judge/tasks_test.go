package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

type known struct {
	fault
	Kind string `toml:"kind"`
	Why  string `toml:"why"`
	From string `toml:"from"`
}

type facts struct{ Faults, Traps, Accepted []known }

func jobs(t *testing.T) map[string]facts {
	t.Helper()
	files, err := filepath.Glob("../tasks/*/check/facts.toml")
	if err != nil || len(files) != 12 {
		t.Fatalf("%d jobs, %v", len(files), err)
	}
	all := map[string]facts{}
	for _, file := range files {
		var f facts
		if read, err := toml.DecodeFile(file, &f); err != nil || len(read.Undecoded()) > 0 {
			t.Fatalf("%s: %v, %v", file, read.Undecoded(), err)
		}
		all[filepath.Base(filepath.Dir(filepath.Dir(file)))] = f
	}
	return all
}

func added(t *testing.T, job string) (n int) {
	t.Helper()
	patch, err := os.ReadFile(filepath.Join("../tasks", job, "start.patch"))
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(patch)) {
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++ ") {
			n++
		}
	}
	return n
}

func TestWhatWeKnowAboutEachJob(t *testing.T) {
	address := regexp.MustCompile(`^https://github\.com/\S+/\S+$`)
	for job, f := range jobs(t) {
		if len(f.Faults) != 6 || len(f.Traps) != 4 {
			t.Errorf("%s has %d planted defects and %d right places", job, len(f.Faults), len(f.Traps))
		}
		names := map[string]bool{}
		for i, one := range slices.Concat(f.Faults, f.Traps, f.Accepted) {
			if planted := i < len(f.Faults); names[one.Name] || one.Why == "" || len(one.Lines) == 0 || planted != (one.Kind != "") || !planted && one.From != "" {
				t.Errorf("%s: %q is there twice, has no reason or no place, or says too much", job, one.Name)
			}
			if one.From != "" && !address.MatchString(one.From) {
				t.Errorf("%s: %q comes from %q", job, one.Name, one.From)
			}
			names[one.Name] = true
		}
	}
}

func TestTheTableOfTheJobs(t *testing.T) {
	page, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	real, all := 0, 0
	for job, f := range jobs(t) {
		kinds, from := map[string]int{}, 0
		for _, one := range f.Faults {
			kinds[one.Kind]++
			if one.From != "" {
				from++
			}
		}
		names := slices.SortedFunc(maps.Keys(kinds), func(a, b string) int {
			return cmp.Or(kinds[b]-kinds[a], strings.Compare(a, b))
		})
		for i, name := range names {
			names[i] = fmt.Sprintf("%d %s", kinds[name], name)
		}
		want := fmt.Sprintf(" | %d | %s | %d |", added(t, job), strings.Join(names, ", "), from)
		if row := regexp.MustCompile("(?m)^\\| `" + job + "` .*$").FindString(string(page)); !strings.HasSuffix(row, want) {
			t.Errorf("%s: the row has to end with %s", job, want)
		}
		real, all = real+from, all+len(f.Faults)
	}
	if want := fmt.Sprintf("%d of the %d planted defects", real, all); !strings.Contains(string(page), want) {
		t.Errorf("the page does not say %q", want)
	}
}

func draws(n int, p float64) []float64 {
	all := []float64{1}
	for range n {
		next := make([]float64, len(all)+1)
		for k, chance := range all {
			next[k] += chance * (1 - p)
			next[k+1] += chance * p
		}
		all = next
	}
	return all
}

const (
	changes  = 12
	eachLook = 0.025
)

func decided(better, worse int) bool {
	return better > worse && stats.SignTest(better, worse) < eachLook
}

func proven(jobs int, better, equal float64) (chance float64) {
	for ties, alike := range draws(jobs, equal) {
		left := jobs - ties
		for wins, chanceOf := range draws(left, better/(1-equal)) {
			if decided(wins, left-wins) {
				chance += alike * chanceOf
			}
		}
	}
	return chance
}

func TestHowManyChangesMustAgree(t *testing.T) {
	page, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	fewest := map[int]int{}
	for left := range changes + 1 {
		for wins := left; decided(wins, left-wins); wins-- {
			fewest[left] = wins
		}
	}
	if want := map[int]int{12: 11, 11: 10, 10: 9, 9: 9, 8: 8, 7: 7}; !maps.Equal(fewest, want) {
		t.Errorf("the coin test asks for %v", fewest)
	}
	for _, says := range []string{"more in at least 11 of the 12 changes", "Then 10 of 11, 9 of 10, or all of 7, 8 or 9 are enough. With fewer than 7 nothing can be proven."} {
		if !strings.Contains(string(page), says) {
			t.Errorf("the page does not say %q", says)
		}
	}
}

func TestHowOftenAGainWouldBeProven(t *testing.T) {
	page, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	const (
		defectsInFiveReviews = 6 * 5
		haiku, sonnet        = 136.0 / 216, 66.0 / 72
	)
	for _, c := range []struct {
		found, skill float64
		says         string
	}{
		{0.85, half(0.85), "- **Too easy** is more than 85 of 100. With 85, a skill that finds half of the rest is proven in [%.0f of 100]"},
		{0.25, 0.375, "- **Too hard** is less than 25 of 100. With 25, a skill that finds half as many again is proven in [%.0f of 100]"},
		{haiku, half(haiku), fmt.Sprintf("- **Haiku named %.0f of 100.** So the jobs stay as they are, and its recording can begin. A skill that finds half of the rest is proven in [%%.0f of 100]", 100*haiku)},
		{sonnet, half(sonnet), fmt.Sprintf("- **Sonnet named %.0f of 100.** That is too easy. A skill that finds half of the rest is proven in only [%%.0f of 100]", 100*sonnet)},
	} {
		if want := fmt.Sprintf(c.says, 100*chance(changes, defectsInFiveReviews, c.found, c.skill)); !strings.Contains(string(page), want) {
			t.Errorf("the page does not say %q", want)
		}
	}
}

func chance(jobs, of int, without, with float64) float64 {
	better, equal := 0.0, 0.0
	helped := draws(of, with)
	for i, a := range draws(of, without) {
		equal += a * helped[i]
		for _, b := range helped[i+1:] {
			better += a * b
		}
	}
	return proven(jobs, better, equal)
}

func TestHowOftenTheSentencesAboutDefectsWouldBeProven(t *testing.T) {
	page, err := os.ReadFile("../../../defects/README.md")
	if err != nil {
		t.Fatal(err)
	}
	const programs, reportsInFiveReviews = 24, 4 * 5
	for _, want := range []string{
		fmt.Sprintf("Suppose 86 of 100 reports are right without help and 95 with it, and each review has four reports. Then a test of this size proves it in [%.0f of 100]", 100*chance(programs, reportsInFiveReviews, 0.86, 0.95)),
		fmt.Sprintf("When Claude is right in 95 of 100 without help, and in 98 with it, that falls to %.0f of 100.", 100*chance(programs, reportsInFiveReviews, 0.95, 0.98)),
	} {
		if !strings.Contains(string(page), want) {
			t.Errorf("the page does not say %q", want)
		}
	}
}

func half(found float64) (more float64) { return found + (1-found)/2 }
