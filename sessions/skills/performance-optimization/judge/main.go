// Command judge counts the planted things that a finished program has mended and the normal work that it still does.
package main

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/judge"
)

type facts struct {
	Planted  []judge.Fault `toml:"faults"`
	Normal   []judge.Fault `toml:"traps"`
	Features []judge.Fault `toml:"features"`
}

func main() { judge.Main(context.Background(), look) }

func look(ctx context.Context, p judge.Place) (judge.Result, error) {
	f, err := load(filepath.Join(p.Check, "facts.toml"))
	if err != nil {
		return judge.Result{}, err
	}
	passed, err := p.Hidden(ctx)
	if err != nil {
		return judge.Result{}, err
	}
	return f.judge(passed), nil
}

func load(file string) (facts, error) {
	var f facts
	if _, err := toml.DecodeFile(file, &f); err != nil {
		return f, err
	}
	seen := map[string]bool{}
	for _, all := range [][]judge.Fault{f.Planted, f.Normal, f.Features} {
		for _, one := range all {
			if one.Name == "" || seen[one.Name] {
				return f, fmt.Errorf("the name %q is empty or there twice", one.Name)
			}
			seen[one.Name] = true
		}
	}
	if len(f.Planted) == 0 || len(f.Normal) == 0 {
		return f, fmt.Errorf("%s names nothing planted or no normal work", file)
	}
	return f, nil
}

func (f facts) judge(passed map[string]bool) (done judge.Result) {
	mended, working := judge.Count{Name: "mended"}, judge.Count{Name: "working"}
	add := func(c *judge.Count, all []judge.Fault) {
		for _, one := range all {
			if c.Of++; passed[one.Name] {
				c.Right++
			}
			done.Checks = append(done.Checks, judge.Check{Name: one.Name, Passed: passed[one.Name]})
		}
	}
	add(&mended, f.Planted)
	add(&working, f.Features)
	add(&working, f.Normal)
	done.Counts = []judge.Count{mended, working}
	return done
}
