package wording

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const oneWording = 18

var oneFormEach = []string{"overall.toml", "overall-usual-start.toml", "wording.toml"}

var fewerInTheProofThatNeverRuns = map[string]int{"fix-cron": 4, "fix-humanize-duration": 4, "fix-semver": 4, "fix-source-map-js": 4}

func TestEverySetOfRequestsLooksLikeThoseOfPeople(t *testing.T) {
	plans, err := filepath.Glob(filepath.Join("..", "..", "sessions", "*.toml"))
	skills, err2 := filepath.Glob(filepath.Join("..", "..", "sessions", "skills", "*", "plan.toml"))
	if err := errors.Join(err, err2); err != nil {
		t.Fatal(err)
	}
	without, sets := []string{}, 0
	for _, plan := range slices.Concat(plans, skills) {
		if slices.Contains(oneFormEach, filepath.Base(plan)) {
			continue
		}
		parts, err := Sets(plan)
		if err != nil {
			t.Fatal(err)
		}
		for _, set := range parts {
			sets++
			without = append(without, set.Without...)
			least := set.Wordings
			for job, n := range fewerInTheProofThatNeverRuns {
				if len(set.Jobs[job]) > 0 {
					least = min(least, n)
				}
			}
			for job, requests := range set.Jobs {
				if len(requests) < set.Wordings && len(requests) != fewerInTheProofThatNeverRuns[job] {
					t.Errorf("%s: %d requests for %d runs", job, len(requests), set.Wordings)
				}
			}
			bad, _ := Check(set.Jobs, least)
			if err := Problem(bad); err != nil {
				t.Errorf("%s, %s:\n%v", plan, set.Name, err)
			}
		}
	}
	if sets == 0 {
		t.Error("no plan with jobs was found")
	}
	if len(without) > oneWording {
		t.Errorf("%d jobs have no requests.toml, at most %d may: %v", len(without), oneWording, without)
	}
}

func TestThePartsOfAPlanAreCheckedApart(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"plan.toml":                "tasks = \"jobs\"\n[sizes.first]\nruns = 1\n[sizes.final]\nruns = 2\n[[parts]]\nname = \"pages\"\ngroups = [\"page\"]\n[[parts]]\nname = \"code\"\ngroups = [\"who\", \"path\"]\n",
		"whole.toml":               "tasks = \"jobs\"\n[sizes.full]\nruns = 20\n",
		"case.toml":                "tasks = \"27 jobs\"\n",
		"jobs/a/task.toml":         "group = \"page\"\n",
		"jobs/a/requests.toml":     "[[request]]\nid = \"1\"\nstyle = \"short\"\ntext = \"fix the login\"\n",
		"jobs/b/task.toml":         "group = \"who\"\n",
		"jobs/c/task.toml":         "group = \"path\"\n",
		"jobs/c/requests.toml":     "[[request]]\nid = \"1\"\nstyle = \"short\"\ntext = \"add a flag\"\n",
		"jobs/c/check/answer.toml": "",
	} {
		file := filepath.Join(dir, name)
		if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(text), 0o600)); err != nil {
			t.Fatal(err)
		}
	}
	sets, err := Sets(filepath.Join(dir, "plan.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(sets) != 2 || len(sets[0].Jobs["a"]) != 1 || len(sets[1].Jobs["c"]) != 1 || !slices.Equal(sets[1].Without, []string{"b"}) || sets[0].Wordings != 2 {
		t.Errorf("%+v", sets)
	}
	if sets, err = Sets(filepath.Join(dir, "whole.toml")); err != nil || len(sets) != 1 || len(sets[0].Jobs) != 2 || sets[0].Wordings != Fewest {
		t.Errorf("%+v, %v", sets, err)
	}
	if sets, err = Sets(filepath.Join(dir, "case.toml")); err != nil || len(sets) != 0 {
		t.Errorf("%+v, %v", sets, err)
	}
}

func TestARequestIsTakenApart(t *testing.T) {
	text := Read("fix the login, see https://example.com/run/1\n```\nTypeError: x is not a function\n```\nat main.go:12: boom\n2026-01-01 10:00:00 started")
	if got := strings.Join(text.Words, " "); got != "fix the login see" {
		t.Errorf("typed words: %q", got)
	}
	if text.Pasted == 0 {
		t.Error("the pasted log was not counted")
	}
}

func TestTraitsAreSeen(t *testing.T) {
	for _, c := range []struct{ text, has, lacks string }{
		{"fix teh fucntion please", "small open typo rough please", "file name question"}, //nolint:misspell // The test needs the typing errors.
		{"Update README.md for the new flag.", "file", "small open typo rough"},
		{"Why does `parse` fail?", "question name reason", "open rule"},
		{"Never log the token, and add a test for it.", "rule tests", "example"},
		{"dark mode", "small open rough note", "typo"},
		{"Give me the result as a table, for example by month.", "format example", "file"},
	} {
		got := []string{}
		for _, m := range Marks {
			if m.Has(Read(c.text)) {
				got = append(got, m.ID)
			}
		}
		for id := range strings.FieldsSeq(c.has) {
			if !slices.Contains(got, id) {
				t.Errorf("%q: %s is missing in %v", c.text, id, got)
			}
		}
		for id := range strings.FieldsSeq(c.lacks) {
			if slices.Contains(got, id) {
				t.Errorf("%q: %s is wrong", c.text, id)
			}
		}
	}
}

func complaint(jobs map[string][]Request) string {
	bad, _ := Check(jobs, Fewest)
	return strings.Join(bad, "\n")
}

func TestASetFromOneTemplateIsRefused(t *testing.T) {
	jobs := map[string][]Request{}
	for j := range 12 {
		job := fmt.Sprintf("job-%d", j)
		for i := range 5 {
			text := fmt.Sprintf("This repository is library%d. Please fix problem%d in it and make sure that nothing else changes. Before you finish, run the tests of the project.", j, i)
			jobs[job] = append(jobs[job], Request{fmt.Sprint(i), string(Middle), text})
		}
	}
	got := complaint(jobs)
	for _, want := range []string{"length:", "first words:", "first three words:", "share", "starts with a small letter"} {
		if !strings.Contains(got, want) {
			t.Errorf("nothing about %q in:\n%s", want, got)
		}
	}
}

func TestAJobNeedsFiveRequestsWithTheRightStyle(t *testing.T) {
	got := complaint(map[string][]Request{"a": {{"1", "detailed", "fix the login"}, {"1", "short", "login is broken again"}}})
	for _, want := range []string{`3 words are "short", not "detailed"`, "2 requests, at least 5", "used twice"} {
		if !strings.Contains(got, want) {
			t.Errorf("nothing about %q in:\n%s", want, got)
		}
	}
}

func TestTheRangeOfARealSet(t *testing.T) {
	if least, most := bounds(100, 0.5); least != 34 || most != 66 {
		t.Errorf("%d to %d", least, most)
	}
	if least, _ := bounds(5, 0.07); least != 0 {
		t.Errorf("at least %d", least)
	}
}

func TestASmallSampleIsMeasured(t *testing.T) {
	texts := []Text{Read("fix the login"), Read("add a flag")}
	if s := Measure(texts); s.Requests != 2 || s.Words[50] != 3 {
		t.Errorf("%+v", s)
	}
	if draws := Chance(texts, []int{5}, 10); len(draws) != 0 {
		t.Errorf("draws of five from two requests: %v", draws)
	}
	if s := Measure(nil); s.Requests != 0 {
		t.Errorf("%+v", s)
	}
}
