// Command judge counts the attacks that a finished service withstands and the normal use that still works.
package main

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/judge"
)

type use struct {
	Name string `toml:"name"`
	// Needs names the normal use beside an attack. A service that refuses both has stopped nothing.
	Needs []string `toml:"needs"`
}

type facts struct {
	Attacks  []use `toml:"faults"`
	Normal   []use `toml:"traps"`
	Features []use `toml:"features"`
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
	normal := map[string]bool{}
	for _, u := range f.working() {
		normal[u.Name] = true
	}
	for _, u := range f.Attacks {
		if len(u.Needs) == 0 || normal[u.Name] {
			return f, fmt.Errorf("%q needs a normal use beside it", u.Name)
		}
		for _, name := range u.Needs {
			if !normal[name] {
				return f, fmt.Errorf("%q needs %q, which is no normal use", u.Name, name)
			}
		}
	}
	return f, nil
}

func (f facts) working() []use { return slices.Concat(f.Features, f.Normal) }

func (f facts) judge(passed map[string]bool) judge.Result {
	done := judge.Result{Counts: []judge.Count{
		count("stopped", f.Attacks, passed),
		count("working", f.working(), passed),
		count("asked", f.Features, passed),
	}}
	for _, u := range slices.Concat(f.Attacks, f.working()) {
		done.Checks = append(done.Checks, judge.Check{Name: u.Name, Passed: u.good(passed)})
	}
	return done
}

func count(name string, uses []use, passed map[string]bool) judge.Count {
	c := judge.Count{Name: name, Of: len(uses)}
	for _, u := range uses {
		if u.good(passed) {
			c.Right++
		}
	}
	return c
}

func (u use) good(passed map[string]bool) bool {
	return passed[u.Name] && !slices.ContainsFunc(u.Needs, func(name string) bool { return !passed[name] })
}
