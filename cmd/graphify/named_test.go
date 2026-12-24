package main

import (
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/questions"
	"github.com/versatile-sh/ai-tool-bench/internal/wording"
	"github.com/versatile-sh/ai-tool-bench/sessions/graphify-lib/source"
)

var folders = regexp.MustCompile(`[/@._-]+`)

func placed(request string, f questions.Function, others []questions.Function) bool {
	if f.Owner != "" && strings.Contains(request, f.Owner) || strings.Contains(request, path.Base(f.File)) {
		return true
	}
	return slices.ContainsFunc(folders.Split(f.File, -1), func(part string) bool {
		return part != "" && strings.Contains(strings.ToLower(request), strings.ToLower(part)) && !slices.ContainsFunc(others, func(o questions.Function) bool {
			return slices.Contains(folders.Split(o.File, -1), part)
		})
	})
}

func others(t source.Text, f questions.Function) []questions.Function {
	var out []questions.Function
	for _, file := range sorted(t) {
		for i, line := range t[file] {
			if !strings.Contains(line, f.Name) || source.Defined(line) != f.Name {
				continue
			}
			if one := (questions.Function{Name: f.Name, Owner: t.Owner(file, i+1), File: file}); file != f.File || one.Owner != f.Owner {
				out = append(out, one)
			}
		}
	}
	return out
}

func TestARequestSaysWhichFunctionItMeansWhenANameExistsTwice(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("needs pinned downloads")
	}
	folder := filepath.Join("..", "..", "sessions", "graphify")
	requests, err := wording.Load(folder)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := manifest.Load(filepath.Join("..", "..", "cases", questionsCase))
	if err != nil {
		t.Fatal(err)
	}
	texts := map[string]source.Text{}
	for job, all := range requests {
		f, err := readFacts(filepath.Join(folder, job, "check", "facts.json"))
		if err != nil {
			t.Fatal(err)
		}
		if texts[f.Repository] == nil {
			in, _ := plan.Inputs.Get(f.Repository)
			dir, err := inputs.Fetch(t.Context(), f.Repository, in)
			if err != nil {
				t.Fatal(err)
			}
			text, err := source.Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			texts[f.Repository] = product(text)
		}
		ends := []questions.Function{f.Target}
		if f.Kind == "path" {
			ends = append(ends, f.Need[0])
		}
		for _, one := range ends {
			for _, r := range all {
				if !strings.Contains(r.Text, one.Name) {
					t.Errorf("%s, request %s does not name %s", job, r.ID, one.Name)
				}
				if more := others(texts[f.Repository], one); len(more) > 0 && !placed(r.Text, one, more) {
					t.Errorf("%s, request %s: %s exists in %v too, and nothing says which one is meant:\n%s", job, r.ID, one.Name, more[0].File, r.Text)
				}
			}
		}
	}
}
