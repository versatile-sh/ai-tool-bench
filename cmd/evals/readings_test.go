package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
)

const mostKnownVerdictsApart = 0.02

var elsewhere = map[string]struct{ sets, tasks string }{"understand": {sets: "2", tasks: "sessions/tasks"}}

func TestEveryReaderFindsTheKnownVerdicts(t *testing.T) {
	t.Chdir(filepath.Join("..", ".."))
	files, err := filepath.Glob("sessions/readings/tests/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no readings of answers with a known verdict: %v", err)
	}
	for _, file := range files {
		tool := strings.TrimSuffix(filepath.Base(file), ".json")
		t.Run(tool, func(t *testing.T) {
			said, err := blind.LoadReadings(file)
			if err != nil {
				t.Fatal(err)
			}
			changes, truths, tasks := false, truthFolder, taskFolder
			if guideFile != said.Guide.File {
				changes, truths, tasks = true, changesFolder, changedTasks
			}
			guide, err := written(said.Guide.File)
			if err != nil {
				t.Fatal(err)
			}
			if said.Guide != guide || changes && said.Guide.File != changesGuide {
				t.Error("the guide is another one than the readers of this test had")
			}
			held := "*"
			if other, ok := elsewhere[tool]; ok {
				held, tasks = other.sets, other.tasks
			}
			sets, err := filepath.Glob(filepath.Join("sessions", "held-out", tool, held))
			if err != nil {
				t.Fatal(err)
			}
			if own := filepath.Join(sets[0], "tasks"); exists(own) {
				truths, tasks = filepath.Join(sets[0], "truth"), own
			}
			known, err := load(sets, changes, truths, tasks)
			if err != nil {
				t.Fatal(err)
			}
			for job, truth := range said.Truths {
				if now, err := written(truth.File); err != nil || now != truth {
					t.Errorf("%s: what is true is another text than the readers of this test had: %v", job, err)
				}
			}
			enoughAgree(t, said, known)
		})
	}
}

func enoughAgree(t *testing.T, said blind.Readings, known answers) {
	t.Helper()
	apart, all := map[string]int{}, 0
	for _, a := range known.all {
		label := known.known[a.ID()].Right
		one, ok := said.Of(a.Job, a.Asked, a.Text)
		if !ok {
			t.Errorf("%s/%s: nobody read this answer", a.Job, a.ID())
			continue
		}
		if all++; one.Right != label {
			apart["all together"]++
		}
		for _, r := range one.Readings {
			if r.Reader != blind.Third && r.Right != label {
				apart[r.Reader]++
			}
		}
	}
	for _, who := range []string{blind.First, blind.Second, "all together"} {
		t.Logf("%s: %d of %d answers get another verdict than the known one", who, apart[who], all)
		most := mostKnownVerdictsApart * float64(all)
		if who != "all together" {
			most = max(most, 1)
		}
		if float64(apart[who]) > most {
			t.Errorf("%s: %d of %d are too many", who, apart[who], all)
		}
	}
}

func exists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}
