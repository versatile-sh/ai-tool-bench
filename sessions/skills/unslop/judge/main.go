// Command judge counts how many overused words an edited text has lost, and whether it still says everything that it said before.
// A word only counts as cut in a text that kept every fact.
package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/judge"
)

//go:embed marks.txt
var list string

var overused = func() map[string]bool {
	words := map[string]bool{}
	for line := range strings.Lines(list) {
		if name := strings.TrimSpace(line); name != "" && !strings.HasPrefix(name, "#") {
			words[name] = true
		}
	}
	return words
}()

func main() { judge.Main(context.Background(), look) }

func look(ctx context.Context, p judge.Place) (judge.Result, error) {
	texts, err := load(filepath.Join(p.Check, "facts.toml"))
	if err != nil {
		return judge.Result{}, err
	}
	before, after := map[string]string{}, map[string]string{}
	for _, t := range texts {
		old, err := p.Before(ctx, t.File)
		if err != nil {
			return judge.Result{}, fmt.Errorf("%s: %w", t.File, err)
		}
		now, err := os.ReadFile(filepath.Join(p.Repo, t.File))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return judge.Result{}, err
		}
		before[t.File], after[t.File] = string(old), string(now)
	}
	s, err := grade(texts, before, after)
	if err != nil {
		return judge.Result{}, err
	}
	fmt.Fprintln(os.Stderr, strings.Join(s.notes, "\n"))
	return s.result(), nil
}

func load(path string) ([]Text, error) {
	var facts struct {
		Texts []Text `toml:"texts"`
	}
	meta, err := toml.DecodeFile(path, &facts)
	if err != nil {
		return nil, err
	}
	if extra := meta.Undecoded(); len(extra) > 0 {
		return nil, fmt.Errorf("unknown field %s", extra[0])
	}
	return facts.Texts, nil
}
