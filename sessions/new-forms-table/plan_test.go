package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	planFile   = "../new-forms.toml"
	jobsFolder = "../new-forms"
	projects   = 34
)

type asked struct {
	Name       string `json:"name"`
	Command    string `json:"command"`
	Characters int    `json:"characters"`
	SHA256     string `json:"sha256"`
	Questions  []struct {
		Ask, Kind, Form, Answer, About string
		FromOutput                     string `json:"from_output"`
		FromProject                    string `json:"from_project"`
	} `json:"questions"`
}

func loaded(t *testing.T) *session.Plan {
	t.Helper()
	p, err := session.Load(t.Context(), planFile, nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func read(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func outputsOf(t *testing.T, task session.Task) (outputs []asked) {
	t.Helper()
	if err := json.Unmarshal([]byte(read(t, filepath.Join(task.Dir, "check", "facts.json"))), &outputs); err != nil {
		t.Fatal(err)
	}
	return outputs
}

func letters(name string) string {
	return regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(name), "")
}

func TestThePlanHasTheChosenProjectsAndNoneWasUsedBefore(t *testing.T) {
	var chosen []struct{ Name, Input, Commit, Use string }
	if err := json.Unmarshal([]byte(read(t, filepath.Join(jobsFolder, "chosen.json"))), &chosen); err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for name := range strings.Lines(read(t, filepath.Join(jobsFolder, "used.txt"))) {
		used[letters(name)] = true
	}
	p, want := loaded(t), map[string][]string{}
	for _, one := range chosen {
		in := p.Inputs[one.Input]
		if in.URL != "https://github.com/"+one.Name || in.Commit != one.Commit || in.Depth != 201 || !slices.Contains(p.CheckInputs, one.Input) {
			t.Errorf("%s: the plan has %+v", one.Name, in)
		}
		if _, short, _ := strings.Cut(one.Name, "/"); used[letters(short)] {
			t.Errorf("%s was used before", one.Name)
		}
		want[one.Use] = append(want[one.Use], strings.ReplaceAll(one.Input, "_", "-"))
	}
	if len(want["test"]) != projects || len(want["pilot"]) != 1 || len(p.Queue) != projects+1 {
		t.Errorf("%d jobs in the test, %d in the pilot, %d in the plan", len(want["test"]), len(want["pilot"]), len(p.Queue))
	}
	size, pilot := p.Sizes[test.Size], p.Sizes["pilot"]
	if !slices.Equal(size.Tasks, want["test"]) || !slices.Equal(pilot.Tasks, want["pilot"]) {
		t.Error("the sizes have other jobs than chosen.json")
	}
	if size.MaxTotalUSD != 14 || pilot.MaxTotalUSD != 2 || size.Runs != 1 || len(p.Arms) != 2 {
		t.Error("the size of the test is another one than the page says")
	}
}

func TestEveryQuestionHasOneAnswerAndNoEarlierOneGivesItAway(t *testing.T) {
	quoted, seen, about, commands := regexp.MustCompile("`([^`]+)`"), map[string]int{}, map[string]int{}, map[string]int{}
	for _, task := range loaded(t).Queue {
		outputs, messages := outputsOf(t, task), append([]string{task.Prompt}, task.Then...)
		if len(messages) != 4 || len(outputs) != 4 {
			t.Fatalf("%s: %d messages about %d commands", task.ID, len(messages), len(outputs))
		}
		for n, one := range outputs {
			seen[kind(one.Name)]++
			commands[one.Name]++
			if one.Characters > 28_000 || one.Characters < 800 || !strings.Contains(messages[n], "\n"+one.Command+"\n") || len(one.Questions) != 3 {
				t.Errorf("%s %s: %d characters, %d questions, or the message has another command", task.ID, one.Name, one.Characters, len(one.Questions))
			}
			if kind(one.Name) != test.Kinds[n] {
				t.Errorf("%s: %s is output %d", task.ID, one.Name, n+1)
			}
			before := ""
			for i, q := range one.Questions {
				about[q.About]++
				if (q.About == "words") != (i < 2) {
					t.Errorf("%s %s %d is about %q", task.ID, one.Name, i+1, q.About)
				}
				if !strings.Contains(messages[n], fmt.Sprintf("\n%d. %s\n", i+1, q.Ask)) || !regexp.MustCompile(q.Form).MatchString(q.Answer) || q.FromOutput == "" || q.FromProject == "" {
					t.Errorf("%s %s %d: %+v", task.ID, one.Name, i+1, q)
				}
				if strings.Contains(before, "`"+q.Answer+"`") || strings.Contains(q.Ask, "`"+q.Answer+"`") {
					t.Errorf("%s %s %d: a question says the answer %q", task.ID, one.Name, i+1, q.Answer)
				}
				for _, text := range quoted.FindAllStringSubmatch(q.Ask, -1) {
					if n < 2 && len(text[1]) > 9 && strings.Contains(before, "`"+text[1]+"`") {
						t.Errorf("%s %s %d asks about %s again", task.ID, one.Name, i+1, text[1])
					}
				}
				before += q.Ask
			}
		}
	}
	for _, name := range test.Kinds {
		if seen[name] != projects+1 {
			t.Errorf("%s has %d outputs", name, seen[name])
		}
	}
	if of := 12 * (projects + 1); 3*about["words"] != 2*of || about["words"]+about["number"]+about["whole path"] != of {
		t.Errorf("the questions are about %v", about)
	}
	t.Logf("questions %v, commands %v", about, commands)
}

func TestTheJoinedLinesHaveTheirThreeOrFourCommands(t *testing.T) {
	first := map[string]int{}
	for _, task := range loaded(t).Queue {
		line := outputsOf(t, task)[3].Command
		parts := strings.Split(strings.ReplaceAll(line, "; echo ---; ", " && "), " && ")
		has := func(start string) int {
			if slices.ContainsFunc(parts, func(one string) bool { return strings.HasPrefix(one, start) }) {
				return 1
			}
			return 0
		}
		first["status"] += has("git status --short")
		first["wc"] += has("wc -l ")
		if len(parts) < 3 || len(parts) > 4 || has("cat ")+has("sed ") != 1 || has("git status --short")+has("wc -l ") != 1 || has("grep ")+has("git log ") != 1 {
			t.Errorf("%s: %s", task.ID, line)
		}
	}
	if first["status"] != 18 || first["wc"] != 17 {
		t.Errorf("not in turn: %v", first)
	}
}

func atMost(k, n int, p float64) (sum float64) {
	term := math.Pow(1-p, float64(n))
	for i := range k + 1 {
		sum += term
		term *= float64(n-i) / float64(i+1) * p / (1 - p)
	}
	return sum
}

func TestThePageSaysWhatThePlanAndTheTableDo(t *testing.T) {
	page := read(t, filepath.Join(jobsFolder, "README.md"))
	for _, loss := range []int{0, 1, 2, 3, 5, 10} {
		if row := fmt.Sprintf("| %d%% | %.0f |", loss, 100*atMost(test.MostLost, 102, float64(loss)/100)); !strings.Contains(page, row) {
			t.Errorf("the page has no row %s", row)
		}
	}
	about := map[string]int{}
	commands := map[string]int{}
	for _, task := range loaded(t).Queue {
		if !slices.Contains(loaded(t).Sizes[test.Size].Tasks, task.ID) {
			continue
		}
		for _, one := range outputsOf(t, task) {
			commands[one.Name]++
			for _, q := range one.Questions {
				about[q.About]++
			}
		}
	}
	wanted := []string{
		fmt.Sprintf("in **%.0f of 100** such tests", 100*atMost(test.MostLost, 102, 0.05)),
		fmt.Sprintf("all four kinds pass in %.0f of 100 tests", 100*math.Pow(atMost(test.MostLost, 102, 0.01), 4)),
		fmt.Sprintf("**At most %d** questions", test.MostLost), fmt.Sprintf("at least **%d of the 34** sessions", test.LeastArrived),
		"It never means that work gets cheaper or that money is saved",
		fmt.Sprintf("**%d of the 408 questions, %.0f%%,**", about["words"], 100*float64(about["words"])/408),
		fmt.Sprintf("%d ask for a number", about["number"]), fmt.Sprintf("%d for a whole path", about["whole path"]),
	}
	for name, n := range commands {
		if name != "joined" {
			wanted = append(wanted, fmt.Sprintf("%d times `%s`", n, name))
		}
	}
	for _, words := range wanted {
		if !strings.Contains(page, words) {
			t.Errorf("the page does not say %q", words)
		}
	}
}

// Everything that can change a verdict is frozen; a new hash needs a new hour and a line in docs/CHANGES.md.
func TestNothingChangedSinceTheHourOfThePage(t *testing.T) {
	head, list, _ := strings.Cut(read(t, filepath.Join(jobsFolder, "FROZEN.txt")), "\n")
	if !regexp.MustCompile(`^Fixed on \d{4}-\d\d-\d\d at \d\d:\d\d UTC, before any session\.$`).MatchString(head) {
		t.Errorf("the first line is %q", head)
	}
	names := []string{}
	for line := range strings.Lines(list) {
		sum, name, _ := strings.Cut(strings.TrimSpace(line), "  ")
		if got := sha256.Sum256([]byte(read(t, filepath.Join("../..", name)))); hex.EncodeToString(got[:]) != sum {
			t.Errorf("%s changed", name)
		}
		names = append(names, name)
	}
	needed := []string{"internal/pairs/pairs.go", "sessions/new-forms.toml", "sessions/new-forms-table/main.go", "sessions/short-outputs-judge/main.go"}
	for _, folder := range []string{"sessions/new-forms", "sessions/new-forms-side"} {
		err := fs.WalkDir(os.DirFS("../.."), folder, func(name string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() && entry.Name() != "FROZEN.txt" {
				needed = append(needed, name)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	slices.Sort(needed)
	slices.Sort(names)
	if !slices.Equal(names, needed) {
		t.Errorf("%d files are frozen, and %d decide something", len(names), len(needed))
	}
}
