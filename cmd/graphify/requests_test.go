package main

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/wording"
)

func TestTheQuestionsAreAskedAsPeopleAsk(t *testing.T) {
	t.Parallel()
	jobs, err := wording.Load(filepath.Join("..", "..", "sessions", "graphify"))
	if err != nil {
		t.Fatal(err)
	}
	const runs = 2
	sets := map[string][]wording.Request{}
	for job, requests := range jobs {
		if len(requests) != runs {
			t.Errorf("%s has %d wordings", job, len(requests))
		}
		for i, r := range requests {
			r.ID = job + "-" + r.ID
			sets["both runs"] = append(sets["both runs"], r)
			sets[fmt.Sprintf("run %d", i+1)] = append(sets[fmt.Sprintf("run %d", i+1)], r)
		}
	}
	for name, set := range sets {
		bad, notes := wording.Check(map[string][]wording.Request{name: set}, wording.Fewest)
		if err := wording.Problem(bad); err != nil {
			t.Errorf("%s of %d requests:\n%v", name, len(set), err)
		}
		t.Logf("%s, traits that follow from the topic: %v", name, notes)
	}
}
