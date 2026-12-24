package main

import (
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"

	"github.com/versatile-sh/ai-tool-bench/internal/wording"
)

func draws(args []string) error {
	flags := flag.NewFlagSet("draws", flag.ContinueOnError)
	sample := flags.String("sample", "", "a file with one request on each line, as {\"text\": ...}; without it the pinned files of AgentLogs are read")
	times := flags.Int("times", 150, "how many sets are drawn for each number of jobs")
	if err := flags.Parse(args); err != nil {
		return err
	}
	raw, _, err := requests(*sample)
	if err != nil {
		return err
	}
	texts := english(raw)
	random := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // The draws must repeat on every run; they protect nothing.
	if len(texts) < 27*wording.Fewest {
		return errors.New("the sample is too small")
	}
	all, refused := 0, 0
	for _, jobs := range []int{4, 10, 27} {
		bad := 0
		for range *times {
			if problems, _ := wording.Check(drawn(texts, random.Perm(len(texts))[:jobs*wording.Fewest]), wording.Fewest); len(problems) > 0 {
				bad++
			}
		}
		fmt.Printf("%d jobs with %d requests each: %d of %d random sets of real requests are refused\n", jobs, wording.Fewest, bad, *times)
		all, refused = all+*times, refused+bad
	}
	fmt.Printf("together: %d of %d\n", refused, all)
	return nil
}

func drawn(texts []wording.Text, picks []int) map[string][]wording.Request {
	jobs := map[string][]wording.Request{}
	for i, at := range picks {
		job := fmt.Sprintf("job%02d", i/wording.Fewest)
		jobs[job] = append(jobs[job], wording.Request{ID: fmt.Sprint(i), Style: string(texts[at].Size()), Text: texts[at].Raw})
	}
	return jobs
}
