package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/questions"
	"github.com/versatile-sh/ai-tool-bench/sessions/graphify-lib/source"
)

const (
	longestWay = 6
	mostWays   = 12
)

var (
	errUnproven = errors.New("the source does not agree with the facts")
	testFolder  = regexp.MustCompile(`(?i)(^|/)(tests?|__tests__|testing|testdata|testutils?|e2e|benches|benchmarks?|examples?)/|_test\.go$|\.(spec|test|bench)\.\w+$|(^|/)test_[^/]*\.py$`)
)

func readFacts(file string) (questions.Trace, error) {
	var out questions.Trace
	raw, err := os.ReadFile(file)
	if err != nil {
		return out, err
	}
	return out, json.Unmarshal(raw, &out)
}

type call struct {
	goal, file string
	at         int
	text       string
}

func (c call) String() string { return fmt.Sprintf("%s: %s:%d: %s", c.goal, c.file, c.at, c.text) }

func inside(list []questions.Function, file string, line int) bool {
	return slices.ContainsFunc(list, func(f questions.Function) bool { return f.File == file && f.From <= line && line <= f.To })
}

func called(name string) *regexp.Regexp {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b(?:::)?(?:<[^()]*>|\[[^()]*\])?\s*\(`)
}

func contradictions(t source.Text, f questions.Trace) []string {
	var out []string
	goals := []questions.Function{f.Target}
	if f.Kind == "breaks" {
		goals = append(goals, f.Need...)
	}
	for i, one := range f.Need {
		lines := t[one.File]
		if one.From < 1 || one.To > len(lines) {
			out = append(out, fmt.Sprintf("%s has no lines %d to %d", one.File, one.From, one.To))
			continue
		}
		body := strings.Join(lines[one.From-1:one.To], "\n")
		next := goals
		if f.Kind == "path" {
			if !regexp.MustCompile(`\b` + one.Name + `\b`).MatchString(body) {
				out = append(out, fmt.Sprintf("%s:%d does not define %s", one.File, one.From, one.Name))
			}
			if i == len(f.Need)-1 {
				continue
			}
			next = f.Need[i+1 : i+2]
		}
		if !slices.ContainsFunc(next, func(goal questions.Function) bool {
			return called(goal.Name).MatchString(body) || goal.Also != "" && called(goal.Also).MatchString(body)
		}) {
			out = append(out, fmt.Sprintf("%s in %s calls nothing of the answer", one.Name, one.File))
		}
	}
	return out
}

func unexplained(t source.Text, f questions.Trace) []call {
	goals := []questions.Function{f.Target}
	if f.Kind == "path" {
		goals = f.Need[1:]
	}
	return mentions(t, f, goals, called)
}

func mentions(t source.Text, f questions.Trace, goals []questions.Function, use func(string) *regexp.Regexp) []call {
	var out []call
	known := slices.Concat(f.Need, f.Free, f.Wrong, []questions.Function{f.Target})
	for _, goal := range goals {
		look := use(goal.Name)
		for _, file := range sorted(t) {
			for i, line := range t[file] {
				if !source.Long(line) && strings.Contains(line, goal.Name) && look.MatchString(line) && !inside(known, file, i+1) {
					out = append(out, call{goal.Name, file, i + 1, strings.TrimSpace(line)})
				}
			}
		}
	}
	return out
}

func sorted(t source.Text) []string {
	files := make([]string, 0, len(t))
	for file := range t {
		files = append(files, file)
	}
	slices.Sort(files)
	return files
}

func product(t source.Text) source.Text {
	out := source.Text{}
	for file, lines := range t {
		if !testFolder.MatchString(file) {
			out[file] = lines
		}
	}
	return out
}

func otherPlaces(t source.Text, x source.Index, f questions.Trace) []call {
	goals := []questions.Function{f.Target}
	for _, one := range f.Need {
		if f.Kind == "breaks" && one.Name != "" && x.Mentions(one.Name, f.Target.Name) && x.Defined[one.Name] < 2 {
			goals = append(goals, one)
		}
	}
	return mentions(product(t), f, goals, func(name string) *regexp.Regexp { return regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`) })
}

type walk struct {
	source.Index
	near  map[string]int
	start string
	found [][]string
}

func otherWays(t source.Text, f questions.Trace) [][]string {
	x := product(t).Index()
	first, last := f.Need[0], f.Need[len(f.Need)-1]
	w := walk{x, map[string]int{}, full(first), nil}
	names := []string{full(first)}
	for steps := 0; steps <= longestWay && len(names) > 0; steps++ {
		var next []string
		for _, name := range names {
			if _, seen := w.near[name]; seen {
				continue
			}
			w.near[name] = steps
			next = append(next, x.Uses(name)...)
		}
		names = next
	}
	w.up([]string{full(last)})
	usual := make([]string, 0, len(f.Need))
	for _, one := range f.Need {
		usual = append(usual, full(one))
	}
	return slices.DeleteFunc(w.found, func(way []string) bool { return slices.Equal(way, usual) })
}

func full(f questions.Function) string {
	if f.Owner == "" {
		return f.Name
	}
	return f.Owner + "." + f.Name
}

func (w *walk) up(way []string) {
	if way[0] == w.start {
		w.found = append(w.found, way)
		return
	}
	for _, user := range w.Users(source.Bare(way[0])) {
		steps, near := w.near[user]
		if near && steps+len(way) <= longestWay && !slices.Contains(way, user) && len(w.found) < mostWays {
			w.up(append([]string{user}, way...))
		}
	}
}

func facts(out io.Writer, folder string, fetched func(name string) (string, error)) error {
	files, err := filepath.Glob(filepath.Join(folder, "*", "check", "facts.json"))
	if err != nil {
		return err
	}
	texts, indexes, bad := map[string]source.Text{}, map[string]source.Index{}, 0
	for _, file := range files {
		f, err := readFacts(file)
		if err != nil {
			return err
		}
		if texts[f.Repository] == nil {
			dir, err := fetched(f.Repository)
			if err != nil {
				return err
			}
			if texts[f.Repository], err = source.Load(dir); err != nil {
				return err
			}
			indexes[f.Repository] = texts[f.Repository].Index()
		}
		t := texts[f.Repository]
		wrong := contradictions(t, f)
		bad += len(wrong)
		fmt.Fprintf(out, "%s: %d functions in the answer, %d contradictions\n", filepath.Base(filepath.Dir(filepath.Dir(file))), len(f.Need), len(wrong))
		for _, one := range wrong {
			fmt.Fprintln(out, "  wrong:", one)
		}
		if f.Kind == "path" {
			for _, way := range otherWays(t, f) {
				fmt.Fprintln(out, "  another way?", strings.Join(way, " > "))
			}
			continue
		}
		for _, one := range otherPlaces(t, indexes[f.Repository], f) {
			fmt.Fprintln(out, "  another place?", one)
		}
	}
	if bad > 0 {
		return errUnproven
	}
	return nil
}
