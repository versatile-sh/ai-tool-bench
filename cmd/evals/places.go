package main

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/earlier"
)

func places(args []string) error {
	flags := flag.NewFlagSet("places", flag.ContinueOnError)
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("use: evals places <plan.toml>")
	}
	var plan struct {
		Seed  string `toml:"order_seed"`
		Tasks string
	}
	if _, err := toml.DecodeFile(flags.Arg(0), &plan); err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(filepath.Dir(flags.Arg(0)), plan.Tasks, "*", "task.toml"))
	if err != nil {
		return err
	}
	groups := map[string][]string{}
	for _, file := range files {
		var job struct{ ID, Group string }
		if _, err := toml.DecodeFile(file, &job); err != nil {
			return err
		}
		if job.Group != earlier.Nothing {
			groups[job.Group] = append(groups[job.Group], job.ID)
		}
	}
	for _, group := range slices.Sorted(maps.Keys(groups)) {
		drawn := earlier.Places(plan.Seed, group, groups[group])
		for _, id := range slices.Sorted(maps.Keys(drawn)) {
			fmt.Printf("%s %s: request %d of %d\n", group, id, drawn[id], earlier.Requests)
		}
	}
	return nil
}
