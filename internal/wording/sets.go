package wording

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/BurntSushi/toml"
)

// Set is the jobs whose requests one page shows together: a part of a plan, or the whole plan when it has no parts.
type Set struct {
	Name string
	Jobs map[string][]Request
	// Wordings is how many requests each job needs: one for each run of the plan, and Fewest are enough.
	Wordings int
	// Without lists the jobs that still have a single prompt.
	Without []string
}

// Sets reads the jobs of a plan such as sessions/plan.toml, apart for each of its parts; a file without jobs has no set.
func Sets(plan string) ([]Set, error) {
	var file struct {
		Tasks any
		Sizes map[string]struct{ Runs int }
		Parts []struct {
			Name   string
			Groups []string
		}
	}
	if _, err := toml.DecodeFile(plan, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", plan, err)
	}
	tasks, _ := file.Tasks.(string)
	folder := filepath.Join(filepath.Dir(plan), tasks)
	info, err := os.Stat(folder)
	if tasks == "" || errors.Is(err, fs.ErrNotExist) || err == nil && !info.IsDir() {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	all, err := Load(folder)
	if err != nil {
		return nil, err
	}
	groups, talks, err := groupsOf(folder)
	if err != nil {
		return nil, err
	}
	runs := 1
	for _, size := range file.Sizes {
		runs = max(runs, min(size.Runs, Fewest))
	}
	set := func(name string, has func(group string) bool) Set {
		s := Set{Name: name, Jobs: map[string][]Request{}, Wordings: runs}
		for job, group := range groups {
			switch {
			case !has(group):
			case len(all[job]) == 0 && talks[job]:
			case len(all[job]) == 0:
				s.Without = append(s.Without, job)
			default:
				s.Jobs[job] = all[job]
			}
		}
		slices.Sort(s.Without)
		return s
	}
	if len(file.Parts) == 0 {
		return []Set{set(filepath.Base(plan), func(string) bool { return true })}, nil
	}
	out := []Set{}
	for _, part := range file.Parts {
		out = append(out, set(part.Name, func(group string) bool { return slices.Contains(part.Groups, group) }))
	}
	return out, nil
}

func groupsOf(folder string) (groups map[string]string, talks map[string]bool, err error) {
	files, err := filepath.Glob(filepath.Join(folder, "*", "task.toml"))
	if err != nil {
		return nil, nil, err
	}
	out, talks := map[string]string{}, map[string]bool{}
	for _, file := range files {
		var task struct {
			Group string
			Then  []string
		}
		if _, err := toml.DecodeFile(file, &task); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", file, err)
		}
		job := filepath.Base(filepath.Dir(file))
		out[job], talks[job] = task.Group, len(task.Then) > 0
	}
	return out, talks, nil
}
