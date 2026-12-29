// Package blind lets readers and people judge answers without seeing the side or a verdict, and compares what they say.
package blind

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const ended = "ended"

// Answer is one answer with a verdict that nobody sees who judges it; it never says which side gave it.
type Answer struct {
	Job string `json:"job"`
	// Request is the name of the request in its job, and Asked its text.
	Request string `json:"request,omitempty"`
	Asked   string `json:"asked"`
	Truth   string `json:"truth"`
	Text    string `json:"text"`
	Passed  bool   `json:"passed"`
	// Outside says that somebody wrote the answer on purpose, right or wrong. The others come from a recording.
	Outside bool `json:"outside,omitempty"`

	shown string
}

func (a Answer) read() string { return cmp.Or(a.shown, a.Text) }

// ID names an answer by its content.
func (a Answer) ID() string { return ID(a.Job, a.Asked, a.Text) }

type recorded struct {
	Task    string              `json:"task"`
	Status  string              `json:"status"`
	Request struct{ ID string } `json:"request"`
	Reply   string              `json:"reply"`
	Unclear string              `json:"unclear"`
	Diff    string              `json:"diff"`
	Correct bool                `json:"correct"`
}

func sessions(file string) (rows []recorded, asked map[string]string, err error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, err
	}
	var held struct {
		Tasks map[string]struct {
			Prompt   string                      `json:"prompt"`
			Requests []struct{ ID, Text string } `json:"requests"`
		} `json:"tasks"`
		Sessions []recorded `json:"sessions"`
	}
	if err := json.Unmarshal(raw, &held); err != nil {
		return nil, nil, err
	}
	asked = map[string]string{}
	for id, t := range held.Tasks {
		if len(t.Requests) == 0 {
			asked[id+"/"] = strings.TrimSpace(t.Prompt)
		}
		for _, r := range t.Requests {
			asked[id+"/"+r.ID] = strings.TrimSpace(r.Text)
		}
	}
	return held.Sessions, asked, nil
}

// FromSessions reads the free answers of a recording, for the jobs that have a text about what is true in the folder of truths.
func FromSessions(file, truths string) ([]Answer, error) {
	rows, asked, err := sessions(file)
	if err != nil {
		return nil, err
	}
	out := []Answer{}
	for _, s := range rows {
		truth, err := Truth(truths, s.Task)
		request := asked[s.Task+"/"+s.Request.ID]
		if errors.Is(err, os.ErrNotExist) || s.Status != ended || request == "" {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, Answer{Job: s.Task, Request: s.Request.ID, Asked: request, Truth: truth, Text: s.Reply, Passed: s.Correct})
	}
	return out, nil
}

// Changes reads what a check could not judge in a recording: the parts of the finished code that it shows to a reader.
func Changes(file, truths string) ([]Answer, error) {
	rows, asked, err := sessions(file)
	if err != nil {
		return nil, err
	}
	out := []Answer{}
	for _, s := range rows {
		if s.Unclear == "" {
			continue
		}
		request := asked[s.Task+"/"+s.Request.ID]
		if request == "" {
			return nil, fmt.Errorf("%s has an unclear change and no request %q", s.Task, s.Request.ID)
		}
		truth, err := Truth(truths, s.Task)
		if err != nil {
			return nil, fmt.Errorf("the readers of an unclear change need a text about its job: %w", err)
		}
		out = append(out, Answer{Job: s.Task, Request: s.Request.ID, Asked: request, Truth: truth, Text: s.Unclear})
	}
	return out, nil
}

// Passed reads the finished changes of a recording, for the jobs that have a text about what is true in the folder of truths.
// It also has those that the check refused, so that a reader cannot tell them from the others. An empty change has nothing to read.
func Passed(file, truths string) ([]Answer, error) {
	rows, asked, err := sessions(file)
	if err != nil {
		return nil, err
	}
	out := []Answer{}
	for _, s := range rows {
		truth, err := Truth(truths, s.Task)
		if errors.Is(err, os.ErrNotExist) || s.Diff == "" {
			continue
		}
		if err != nil {
			return nil, err
		}
		request := asked[s.Task+"/"+s.Request.ID]
		if request == "" {
			return nil, fmt.Errorf("%s has a change and no request %q", s.Task, s.Request.ID)
		}
		changes, err := os.ReadFile(filepath.Join(filepath.Dir(file), s.Diff))
		if err != nil {
			return nil, err
		}
		if len(changes) > 0 {
			out = append(out, Answer{Job: s.Task, Request: s.Request.ID, Asked: request, Truth: truth, Text: string(changes), Passed: s.Correct})
		}
	}
	return out, nil
}

// Truth reads what is true for a job.
func Truth(folder, job string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(folder, job+".md"))
	return strings.TrimSpace(string(raw)), err
}

// Marks reads what a person decided, as in "1 yes 2 no 3 skip".
func Marks(text string) (map[int]bool, error) {
	words, out := strings.Fields(strings.ToLower(text)), map[int]bool{}
	if len(words)%2 != 0 {
		return nil, errors.New("every number needs yes, no or skip after it")
	}
	for i := 0; i < len(words); i += 2 {
		n, err := strconv.Atoi(words[i])
		if err != nil {
			return nil, fmt.Errorf("%q is not a number", words[i])
		}
		if _, twice := out[n]; twice {
			return nil, fmt.Errorf("answer %d is there twice", n)
		}
		switch words[i+1] {
		case "yes", "no":
			out[n] = words[i+1] == "yes"
		case "skip":
		default:
			return nil, fmt.Errorf("answer %d has %q, not yes, no or skip", n, words[i+1])
		}
	}
	return out, nil
}

// Agreement compares two ways to judge the same answers.
type Agreement struct {
	Same, Of int
	// Low and High are the 95% range of the share of equal verdicts, in percent.
	Low, High float64
	// Kappa is the agreement beyond chance; 1 is perfect and 0 is chance.
	Kappa float64
	// OnlyFirst and OnlySecond are the numbers that only one of the two calls right.
	OnlyFirst, OnlySecond []int
}

// Compare counts where two sets of verdicts agree, over the answers that both have.
func Compare(first, second map[int]bool) (a Agreement, err error) {
	yes := [2]int{}
	for n, one := range first {
		two, both := second[n]
		if !both {
			continue
		}
		a.Of++
		for i, v := range []bool{one, two} {
			if v {
				yes[i]++
			}
		}
		switch {
		case one == two:
			a.Same++
		case one:
			a.OnlyFirst = append(a.OnlyFirst, n)
		default:
			a.OnlySecond = append(a.OnlySecond, n)
		}
	}
	if a.Of == 0 {
		return a, errors.New("the two have no answer in common")
	}
	slices.Sort(a.OnlyFirst)
	slices.Sort(a.OnlySecond)
	of := float64(a.Of)
	p, q := float64(yes[0])/of, float64(yes[1])/of
	chance := p*q + (1-p)*(1-q)
	if a.Kappa = 1; chance < 1 {
		a.Kappa = (float64(a.Same)/of - chance) / (1 - chance)
	}
	limits := stats.Wilson(result.Count{Passed: a.Same, Total: a.Of})
	a.Low, a.High = limits[0], limits[1]
	return a, nil
}
