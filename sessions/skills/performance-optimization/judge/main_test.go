package main

import (
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/judge"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const small = `
[[faults]]
name = "searching the whole list"

[[faults]]
name = "sorting again"

[[traps]]
name = "a small file"

[[features]]
name = "the new message"
`

func written(t *testing.T, text string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "facts.toml")
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestTheJudgeCountsWhatIsMendedAndWhatStillWorks(t *testing.T) {
	f, err := load(written(t, small))
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		passed          []string
		mended, working int
	}{
		"everything":            {[]string{"searching the whole list", "sorting again", "a small file", "the new message"}, 2, 2},
		"as the agent found it": {[]string{"a small file"}, 0, 1},
		"one of two":            {[]string{"sorting again", "a small file", "the new message"}, 1, 2},
		"fast and wrong":        {[]string{"another one"}, 0, 0},
	} {
		passed := map[string]bool{}
		for _, one := range c.passed {
			passed[one] = true
		}
		got := f.judge(passed)
		if want := []judge.Count{{Name: "mended", Right: c.mended, Of: 2}, {Name: "working", Right: c.working, Of: 2}}; !slices.Equal(got.Counts, want) {
			t.Errorf("%s: got %v, want %v", name, got.Counts, want)
		}
		if len(got.Checks) != 4 {
			t.Errorf("%s: %v", name, got.Checks)
		}
	}
}

func TestFactsNameEachThingOnce(t *testing.T) {
	for name, text := range map[string]string{
		"twice":           strings.Replace(small, "sorting again", "a small file", 1),
		"no name":         strings.Replace(small, "sorting again", "", 1),
		"nothing planted": strings.ReplaceAll(small, "faults", "features"),
	} {
		if _, err := load(written(t, text)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := load(filepath.Join(t.TempDir(), "facts.toml")); err == nil {
		t.Error("a program without facts was accepted")
	}
}

type told struct {
	Name, Kind, File, Why string
	New                   bool
}

func TestThePagesHaveARowForEachProgram(t *testing.T) {
	for skill, planted := range map[string]int{"performance-optimization": 4, "typescript-best-practices": 8} {
		page, err := os.ReadFile(filepath.Join("../..", skill, "README.md"))
		if err != nil {
			t.Fatal(err)
		}
		files, err := filepath.Glob(filepath.Join("../..", skill, "tasks/*/check/facts.toml"))
		if err != nil || len(files) != 16 {
			t.Fatalf("%s: %d programs, %v", skill, len(files), err)
		}
		for _, file := range files {
			var s struct{ Faults, Traps, Features []told }
			if read, err := toml.DecodeFile(file, &s); err != nil || len(read.Undecoded()) > 0 {
				t.Fatalf("%s: %v, %v", file, read.Undecoded(), err)
			}
			dir := filepath.Dir(filepath.Dir(file))
			id := filepath.Base(dir)
			row := regexp.MustCompile("(?m)^\\| `" + id + "` .*$").FindString(string(page))
			lines, language := size(t, filepath.Join(dir, "start.patch"))
			cells := strings.Split(strings.Trim(row, "| "), " | ")
			if len(s.Faults) != planted || len(cells) < 4 || cells[2] != language || cells[3] != strconv.Itoa(lines) {
				t.Errorf("%s: %d planted things, %d lines of %s, and the row says %q", id, len(s.Faults), lines, language, row)
			}
			for _, one := range slices.Concat(s.Faults, s.Traps, s.Features) {
				if one.Why == "" {
					t.Errorf("%s: %q has no reason", id, one.Name)
				}
				if skill == "performance-optimization" && one.Kind != "" && !strings.Contains(row, one.Name) {
					t.Errorf("%s: the row does not name %q", id, one.Name)
				}
			}
		}
	}
}

func size(t *testing.T, patch string) (n int, language string) {
	t.Helper()
	raw, err := os.ReadFile(patch)
	if err != nil {
		t.Fatal(err)
	}
	at := ""
	for line := range strings.Lines(string(raw)) {
		if file, found := strings.CutPrefix(line, "+++ b/"); found {
			at = strings.TrimSpace(file)
			continue
		}
		if !strings.HasPrefix(line, "+") || strings.HasSuffix(at, "_test.go") || strings.HasSuffix(at, ".test.ts") {
			continue
		}
		switch filepath.Ext(at) {
		case ".go":
			n, language = n+1, "Go"
		case ".ts":
			n, language = n+1, "TypeScript"
		}
	}
	return n, language
}

// often says in how many of 100 made up recordings a side that mends half of what the other one leaves is proven better.
func often(planted int, right float64) float64 {
	const programs, runs, recordings, apart, eachLook = 16, 2, 4000, 2.0, 0.025
	dice := rand.New(rand.NewPCG(7, uint64(planted)))
	found, middle := 0, math.Log(right/(1-right))
	for range recordings {
		wins, losses := 0, 0
		for range programs {
			with, without := 0, 0
			for range planted {
				p := 1 / (1 + math.Exp(-middle-apart*dice.NormFloat64()))
				for range runs {
					if dice.Float64() < p {
						without++
					}
					if dice.Float64() < p+(1-p)/2 {
						with++
					}
				}
			}
			switch {
			case with > without:
				wins++
			case with < without:
				losses++
			}
		}
		if wins+losses >= 6 && wins > losses && stats.SignTest(wins, losses) < eachLook {
			found++
		}
	}
	return 100 * float64(found) / recordings
}

func TestHowOftenAGainWouldBeProven(t *testing.T) {
	for skill, planted := range map[string]int{"performance-optimization": 4, "typescript-best-practices": 8} {
		page, err := os.ReadFile(filepath.Join("../..", skill, "README.md"))
		if err != nil {
			t.Fatal(err)
		}
		rows := regexp.MustCompile(`(?m)^\| (\d+) of 100 \| (\d+) of 100 \|$`).FindAllStringSubmatch(string(page), -1)
		if len(rows) != 4 {
			t.Errorf("%s: the table of the chances has %d rows", skill, len(rows))
		}
		for _, row := range rows {
			right, _ := strconv.Atoi(row[1])
			says, _ := strconv.Atoi(row[2])
			if is := often(planted, float64(right)/100); math.Abs(is-float64(says)) > 2 {
				t.Errorf("%s: with %d of 100 the chance is %.1f, and the page says %d", skill, right, is, says)
			}
		}
	}
}
