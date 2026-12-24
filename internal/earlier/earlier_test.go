package earlier

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	three = "[[request]]\ntext = 'one, and call it blue'\n[[request]]\ntext = 'two'\n[[request]]\ntext = 'three'\n"
	fact  = "place = 1\nsaid = ['call it blue']\n"
)

func TestATalkIsReadAndAVagueOneIsRefused(t *testing.T) {
	for name, one := range map[string]struct {
		text, group, problem string
	}{
		"a fact in the first request":          {fact + three, "said", ""},
		"nothing that a job needs":             {three, Nothing, ""},
		"it may write a method":                {"changes = ['*.go']\nwrote = ['TryDiv(']\n" + fact + three, "said", ""},
		"two requests":                         {fact + strings.Replace(three, "[[request]]\ntext = 'two'\n", "", 1), "said", "has 3 requests"},
		"an empty request":                     {fact + strings.Replace(three, "'two'", "' '", 1), "said", "has 3 requests"},
		"no place":                             {three, "said", "belongs to every job that needs something"},
		"a place without a fact":               {"place = 1\n" + three, "said", "belongs to every job that needs something"},
		"a fact that nobody needs":             {fact + three, Nothing, "and to no other"},
		"a place behind the end":               {"place = 4\nfound = ['x']\n" + three, "found", "belongs to every job"},
		"the words stand in another request":   {"place = 2\nsaid = ['call it blue']\n" + three, "said", `"call it blue" must stand in request 2`},
		"the words stand in two requests":      {fact + strings.Replace(three, "'two'", "'call it blue, please'", 1), "said", `"call it blue" must stand in request 1 and in no other`},
		"it writes and may change nothing":     {"wrote = ['TryDiv(']\n" + fact + three, "said", "wrote needs changes"},
		"a word that is no part of the format": {"hurry = true\n" + fact + three, "said", "unknown field hurry"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, File), []byte(one.text), 0o600); err != nil {
				t.Fatal(err)
			}
			talk, err := Load(dir, one.group)
			if one.problem == "" {
				if err != nil || len(talk.Asked) != Requests || talk.Asked[1].Text != "two" {
					t.Errorf("read %+v, %v", talk, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), one.problem) {
				t.Errorf("the problem is %v, not %q", err, one.problem)
			}
		})
	}
}

func TestTheDrawIsTheSameEveryTimeAndUsesEveryPlaceBeforeOneTwice(t *testing.T) {
	jobs := []string{}
	for n := range 7 {
		jobs = append(jobs, fmt.Sprint("job-", n))
		drawn, turned := Places("a seed", "said", jobs), slices.Clone(jobs)
		slices.Reverse(turned)
		if again := Places("a seed", "said", turned); !maps.Equal(drawn, again) {
			t.Errorf("another order of the jobs draws %v, not %v", again, drawn)
		}
		count := map[int]int{}
		for _, job := range jobs {
			count[drawn[job]]++
		}
		for place, times := range count {
			if place < 1 || place > Requests || times < len(jobs)/Requests || times > (len(jobs)+Requests-1)/Requests {
				t.Errorf("%d jobs: request %d comes up %d times", len(jobs), place, times)
			}
		}
	}
	first := Places("a seed", "said", jobs)
	if maps.Equal(first, Places("another seed", "said", jobs)) || maps.Equal(first, Places("a seed", "found", jobs)) {
		t.Error("the seed or the group changes nothing")
	}
}
