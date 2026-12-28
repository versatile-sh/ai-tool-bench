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

const jobsFolder = "../short-outputs-again"

type asked struct {
	Name       string `json:"name"`
	Command    string `json:"command"`
	Characters int    `json:"characters"`
	Questions  []struct {
		Ask, Kind, Form, Answer string
		FromOutput              string `json:"from_output"`
		FromProject             string `json:"from_project"`
	} `json:"questions"`
}

func loaded(t *testing.T) *session.Plan {
	t.Helper()
	p, err := session.Load(t.Context(), "../short-outputs-again.toml", nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func fromJSON(t *testing.T, name string, into any) {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		t.Fatal(err)
	}
}

func TestThePlanHasTheChosenProjects(t *testing.T) {
	var chosen []struct{ Name, Input, Commit, Use string }
	fromJSON(t, filepath.Join(jobsFolder, "chosen.json"), &chosen)
	p, want := loaded(t), map[string][]string{}
	for _, one := range chosen {
		in := p.Inputs[one.Input]
		if in.URL != "https://github.com/"+one.Name || in.Commit != one.Commit || in.Depth != 201 || !slices.Contains(p.CheckInputs, one.Input) {
			t.Errorf("%s: the plan has %+v", one.Name, in)
		}
		id := strings.ReplaceAll(one.Input, "_", "-")
		want[one.Use] = append(want[one.Use], id)
	}
	if len(want["test"]) != 34 || len(want["pilot"]) != 1 || len(p.Queue) != 35 {
		t.Errorf("%d jobs in the test, %d in the pilot, %d in the plan", len(want["test"]), len(want["pilot"]), len(p.Queue))
	}
	if !slices.Equal(p.Sizes[size].Tasks, want["test"]) || !slices.Equal(p.Sizes["pilot"].Tasks, want["pilot"]) {
		t.Error("the sizes have other jobs than chosen.json")
	}
	if p.Sizes[size].MaxTotalUSD != 28 || p.Sizes["pilot"].MaxTotalUSD != 3 || p.Sizes[size].Runs != 1 {
		t.Error("the size of the test is another one than the page says")
	}
}

func TestEveryQuestionHasOneAnswerAndNoEarlierOneGivesItAway(t *testing.T) {
	quoted, seen := regexp.MustCompile("`([^`]+)`"), map[string]int{}
	for _, task := range loaded(t).Queue {
		var outputs []asked
		fromJSON(t, filepath.Join(task.Dir, "check", "facts.json"), &outputs)
		messages := append([]string{task.Prompt}, task.Then...)
		if len(messages) != len(outputs) {
			t.Fatalf("%s: %d messages about %d commands", task.ID, len(messages), len(outputs))
		}
		for n, one := range outputs {
			seen[kind(one.Name)]++
			if one.Characters > 28_000 || one.Characters < 500 || !strings.Contains(messages[n], "\n"+one.Command+"\n") || len(one.Questions) != 3 {
				t.Errorf("%s %s: %d characters, %d questions, or the message has another command", task.ID, one.Name, one.Characters, len(one.Questions))
			}
			changes := one.Name == "git diff" || one.Name == "git show"
			if changes != (n > 1) {
				t.Errorf("%s: %s is output %d", task.ID, one.Name, n+1)
			}
			before := ""
			for i, q := range one.Questions {
				if !strings.Contains(messages[n], fmt.Sprintf("\n%d. %s\n", i+1, q.Ask)) || !regexp.MustCompile(q.Form).MatchString(q.Answer) || q.FromOutput == "" || q.FromProject == "" {
					t.Errorf("%s %s %d: %+v", task.ID, one.Name, i+1, q)
				}
				for _, text := range quoted.FindAllStringSubmatch(q.Ask, -1) {
					if changes && len(text[1]) >= 12 && strings.Contains(text[1], " ") && strings.Contains(before, "`"+text[1]+"`") {
						t.Errorf("%s %s %d names a line again: %s", task.ID, one.Name, i+1, text[1])
					}
				}
				before += q.Ask
			}
		}
	}
	for _, name := range commands {
		if seen[name] != 35 {
			t.Errorf("%s has %d outputs", name, seen[name])
		}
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

func TestThePageSaysHowOftenACommandPasses(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(jobsFolder, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(raw)
	for _, loss := range []int{0, 1, 2, 3, 5, 10} {
		if row := fmt.Sprintf("| %d%% | %.0f |", loss, 100*atMost(mostLost, 102, float64(loss)/100)); !strings.Contains(page, row) {
			t.Errorf("the page has no row %s", row)
		}
	}
	for _, words := range []string{
		fmt.Sprintf("in **%.0f of 100** such tests", 100*atMost(mostLost, 102, 0.05)),
		fmt.Sprintf("all four commands pass in %.0f of 100 tests", 100*math.Pow(atMost(mostLost, 102, 0.01), 4)),
		fmt.Sprintf("**At most %d** questions", mostLost), fmt.Sprintf("at least **%d of the 34** sessions", leastShort),
		"It never means that work gets cheaper or that money is saved",
	} {
		if !strings.Contains(page, words) {
			t.Errorf("the page does not say %q", words)
		}
	}
}

// Everything that can change a verdict is frozen; a new hash needs a new hour and a line in docs/CHANGES.md.
func TestNothingChangedSinceTheHourOfThePage(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(jobsFolder, "FROZEN.txt"))
	if err != nil {
		t.Fatal(err)
	}
	head, list, _ := strings.Cut(string(raw), "\n")
	if !regexp.MustCompile(`^Fixed on \d{4}-\d\d-\d\d at \d\d:\d\d UTC, before any session\.$`).MatchString(head) {
		t.Errorf("the first line is %q", head)
	}
	names := []string{}
	for line := range strings.Lines(list) {
		sum, name, _ := strings.Cut(strings.TrimSpace(line), "  ")
		file, err := os.ReadFile(filepath.Join("..", name))
		if got := sha256.Sum256(file); err != nil || hex.EncodeToString(got[:]) != sum {
			t.Errorf("%s changed: %v", name, err)
		}
		names = append(names, name)
	}
	needed := []string{"short-outputs-again.toml", "short-outputs-judge/main.go", "short-outputs-again-table/main.go"}
	for _, folder := range []string{"short-outputs-again", "short-outputs-again-side"} {
		err = fs.WalkDir(os.DirFS(".."), folder, func(name string, entry fs.DirEntry, err error) error {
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
