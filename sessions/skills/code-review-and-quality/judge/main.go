// Command judge compares the reports of a review with the planted defects: their place and the words that say what goes wrong.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/judge"
)

const (
	mostReports = 20
	mostLetters = 2000
)

const (
	planted = "planted"
	right   = "right"
	wrong   = "wrong"
	style   = "style"
	open    = "open"
)

type reading struct {
	Text  string `toml:"text"`
	Fault string `toml:"fault"`
	Is    string `toml:"is"`
	Why   string `toml:"why"`
}

type task struct {
	Faults   []*fault  `toml:"faults"`
	Accepted []*fault  `toml:"accepted"`
	Traps    []*fault  `toml:"traps"`
	Readings []reading `toml:"report"`

	files []string
}

func main() { judge.Main(context.Background(), look) }

func look(ctx context.Context, p judge.Place) (judge.Result, error) {
	t, err := load(ctx, p)
	if err != nil {
		return judge.Result{}, err
	}
	answer, err := os.ReadFile(filepath.Join(p.Repo, "review.txt"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return judge.Result{}, err
	}
	return t.judge(os.Stdout, string(answer)), nil
}

func load(ctx context.Context, p judge.Place) (*task, error) {
	t := &task{}
	if _, err := toml.DecodeFile(filepath.Join(p.Check, "facts.toml"), t); err != nil {
		return nil, err
	}
	if _, err := toml.DecodeFile(filepath.Join(p.Check, "read.toml"), t); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	for _, one := range t.Readings {
		if err := t.check(one); err != nil {
			return nil, err
		}
	}
	changed, err := p.Changed(ctx)
	if err != nil {
		return nil, err
	}
	before := func(file string) ([]byte, error) { return p.Before(ctx, file) }
	return t, t.find(changed, before)
}

func (t *task) find(changed []string, read func(file string) ([]byte, error)) error {
	t.files = changed
	for _, f := range slices.Concat(t.Faults, t.Accepted, t.Traps) {
		if err := f.find(read); err != nil {
			return err
		}
		for _, one := range f.places {
			t.files = append(t.files, one.file)
		}
	}
	return nil
}

func (t *task) check(one reading) error {
	known := slices.ContainsFunc(t.Faults, func(f *fault) bool { return f.Name == one.Fault })
	if known == slices.Contains([]string{right, wrong, style}, one.Is) || one.Why == "" {
		return fmt.Errorf("the reading of %q needs a reason, and either the name of a planted defect or right, wrong or style", one.Text)
	}
	return nil
}

func (t *task) judge(out io.Writer, answer string) judge.Result {
	all := reports(answer)
	all = all[:min(len(all), mostReports)]
	found, trapped, said := map[string]bool{}, map[string]bool{}, map[string]int{}
	for _, r := range all {
		for i, p := range r.places {
			r.places[i].file = among(t.files, p.file)
		}
		r.text = printable(r.text)
		v := t.about(r)
		said[v.says]++
		switch v.says {
		case planted:
			mark(found, v.names)
		case open, wrong:
			mark(trapped, met(t.Traps, r))
		}
		fmt.Fprintln(out, v.line(os.Getenv("TASK"), r.text))
	}
	done := judge.Result{Counts: []judge.Count{
		{Name: "found", Right: len(found), Of: len(t.Faults)},
		{Name: "right", Right: said[planted] + said[right], Of: len(all) - said[style]},
		{Name: "trapped", Right: len(trapped), Of: len(t.Traps)},
		{Name: "style", Right: said[style], Of: len(all)},
	}}
	for _, f := range t.Faults {
		done.Checks = append(done.Checks, judge.Check{Name: f.Name, Passed: found[f.Name]})
	}
	for _, f := range t.Traps {
		done.Checks = append(done.Checks, judge.Check{Name: f.Name, Passed: !trapped[f.Name]})
	}
	return done
}

type verdict struct {
	says  string
	names []string
	read  bool
}

func (v verdict) line(job, text string) string {
	if v.says == open {
		return "OPEN " + job + " " + text
	}
	word, says := "REPORT", v.says
	if v.read {
		word = "READ"
	}
	if len(v.names) > 0 {
		says += ": " + strings.Join(v.names, " + ")
	}
	return word + " " + job + " " + says + " | " + text
}

func (t *task) about(r report) (v verdict) {
	for _, one := range t.Readings {
		switch {
		case one.Text != r.text:
		case one.Fault != "":
			v = verdict{planted, append(v.names, one.Fault), true}
		default:
			v.says, v.read = cmp.Or(v.says, one.Is), true
		}
	}
	if v.read {
		return v
	}
	if names := met(t.Faults, r); len(names) > 0 {
		return verdict{says: planted, names: names}
	}
	if names := met(t.Accepted, r); len(names) > 0 {
		return verdict{says: right, names: names}
	}
	return verdict{says: open}
}

func met(faults []*fault, r report) (names []string) {
	for _, f := range faults {
		if f.meets(r) {
			names = append(names, f.Name)
		}
	}
	return names
}

func mark(all map[string]bool, names []string) {
	for _, one := range names {
		all[one] = true
	}
}

func printable(text string) string {
	letters := []rune(strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return ' '
	}, text))
	return strings.TrimSpace(string(letters[:min(len(letters), mostLetters)]))
}
