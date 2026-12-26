package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
)

const mostKnownVerdictsApart = 0.02

var elsewhere = map[string]struct {
	folder, sets, tasks string
	joined              bool
}{
	"understand": {folder: "understand", sets: "2", tasks: "sessions/tasks"},
	"passed":     {folder: "esbuild", sets: "[34]", tasks: taskFolder, joined: true},
	"coding":     {folder: "coding", sets: "1", tasks: "sessions/tasks", joined: true},
}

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
			what, truths, tasks := freeAnswers, truthFolder, taskFolder
			switch said.Guide.File {
			case guideFile:
			case changesGuide:
				what, truths, tasks = unclearChanges, changesFolder, changedTasks
			case passedGuide:
				what, truths = passedChanges, passedFolder
			default:
				t.Fatalf("%s is no guide of ours", said.Guide.File)
			}
			guide, err := written(said.Guide.File)
			if err != nil {
				t.Fatal(err)
			}
			if said.Guide != guide {
				t.Error("the guide is another one than the readers of this test had")
			}
			folder, held := tool, "*"
			other, ok := elsewhere[tool]
			if ok {
				folder, held, tasks = other.folder, other.sets, other.tasks
			}
			sets, err := filepath.Glob(filepath.Join("sessions", "held-out", folder, held))
			if err != nil {
				t.Fatal(err)
			}
			if own := filepath.Join(sets[0], "tasks"); exists(own) {
				truths, tasks = filepath.Join(sets[0], "truth"), own
			}
			known, err := load(sets, what, truths, tasks)
			if err != nil {
				t.Fatal(err)
			}
			for job, truth := range said.Truths {
				if now, err := written(truth.File); err != nil || now != truth {
					t.Errorf("%s: what is true is another text than the readers of this test had: %v", job, err)
				}
			}
			enoughAgree(t, said, known, other.joined)
		})
	}
}

func enoughAgree(t *testing.T, said blind.Readings, known answers, joined bool) {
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
		switch {
		case who != "all together" && joined:
			continue
		case joined:
			most = 0
		case who != "all together":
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
