package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	recordingFile = "recording.json"
	readingsFile  = "readings.json"
)

func sheet(args []string) error {
	set := flag.NewFlagSet("sheet", flag.ContinueOnError)
	truths := set.String("truths", truthFolder, "the folder with what is true for each job")
	tasks := set.String("tasks", taskFolder, "the folder with the jobs of the answers from outside")
	sets := set.String("outside", "", "folders of our own sets, whose verdicts are known, with commas between them")
	jobs := set.Int("jobs", 8, "how many jobs")
	each := set.Int("each", 5, "how many answers to each job")
	most := set.Int("words", 160, "the most words that a request and its answer have together")
	seed := set.String("seed", "people judge 1", "the text that fixes the draw")
	out := set.String("out", "", "the folder for sheet.html and key.json")
	if err := set.Parse(args); err != nil {
		return err
	}
	if *out == "" || set.NArg() == 0 {
		return errors.New("use: evals sheet -out <folder> [-outside <folder of a set>,...] <folder with recording.json and readings.json>")
	}
	pools, err := pooled(set.Args(), strings.FieldsFunc(*sets, func(r rune) bool { return r == ',' }), *truths, *tasks)
	if err != nil {
		return err
	}
	all := 0
	for i, pool := range pools {
		all += len(pool)
		pools[i] = slices.DeleteFunc(pool, func(a blind.Answer) bool { return a.Words() > *most })
	}
	drawn, err := blind.Draw(pools, *jobs, *each, *seed)
	if err != nil {
		return err
	}
	if len(drawn) == 0 {
		return errors.New("no job has enough short answers")
	}
	page, key, err := blind.Sheet(drawn)
	if err != nil {
		return err
	}
	raw, err := result.JSON(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	for name, text := range map[string][]byte{"sheet.html": page, "key.json": raw} {
		if err := os.WriteFile(filepath.Join(*out, name), text, 0o600); err != nil {
			return err
		}
	}
	fmt.Printf("%d of %d answers are on the sheet, about %d minutes; keep key.json away from whoever judges\n", len(drawn), all, blind.Minutes(drawn))
	fmt.Printf("%d come from recordings, and %d were written on purpose\n", len(key.Verdicts(false)), len(key.Verdicts(true)))
	return nil
}

func pooled(folders, sets []string, truths, tasks string) (pools [][]blind.Answer, err error) {
	known := map[string][]blind.Answer{}
	if len(sets) > 0 {
		found, err := load(sets, freeAnswers, truths, tasks)
		if err != nil {
			return nil, err
		}
		for _, a := range found.all {
			a.Outside, a.Passed = true, found.known[a.ID()].Right
			known[a.Job] = append(known[a.Job], a)
		}
	}
	for _, folder := range folders {
		said, err := blind.LoadReadings(filepath.Join(folder, readingsFile))
		if err != nil {
			return nil, err
		}
		recorded, err := blind.FromSessions(filepath.Join(folder, recordingFile), truths)
		if err != nil {
			return nil, err
		}
		pool := []blind.Answer{}
		for job := range said.Truths {
			pool = append(pool, known[job]...)
		}
		for _, a := range recorded {
			if decided, ok := said.Of(a.Job, a.Asked, a.Text); ok {
				a.Passed = decided.Right
				pool = append(pool, a)
			}
		}
		pools = append(pools, pool)
	}
	return pools, nil
}

func agree(args []string) error {
	set := flag.NewFlagSet("agree", flag.ContinueOnError)
	file := set.String("key", "", "the key.json of the sheet")
	if err := set.Parse(args); err != nil {
		return err
	}
	if set.NArg() == 0 {
		return errors.New("use: evals agree -key key.json <what one person copied from the sheet>")
	}
	raw, err := os.ReadFile(*file)
	if err != nil {
		return err
	}
	var key blind.Key
	if err := json.Unmarshal(raw, &key); err != nil {
		return err
	}
	people := []map[int]bool{}
	for _, name := range set.Args() {
		raw, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		marks, err := blind.Marks(string(raw))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		people = append(people, marks)
	}
	for i, one := range people {
		person := fmt.Sprintf("person %d", i+1)
		compared(person+" and the readers, recorded answers", one, key.Verdicts(false))
		compared(person+" and the known verdict, answers written on purpose", one, key.Verdicts(true))
		for j := range i {
			compared(fmt.Sprintf("person %d and %s", j+1, person), people[j], one)
		}
	}
	return nil
}

func compared(who string, first, second map[int]bool) {
	a, err := blind.Compare(first, second)
	if err != nil {
		fmt.Printf("%s: %v\n", who, err)
		return
	}
	fmt.Printf("%s: the same for %d of %d (95%% range %.1f%% to %.1f%%), kappa %.2f\n", who, a.Same, a.Of, a.Low, a.High, a.Kappa)
	fmt.Printf("  only the first says right: %v\n  only the second says right: %v\n", a.OnlyFirst, a.OnlySecond)
}
