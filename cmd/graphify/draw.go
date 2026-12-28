package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/questions"
)

const (
	spares       = 4
	callerSpares = 60
	fewPaths     = 10
)

func draw(ctx context.Context, folder, into, cache string, names []string) error {
	plan, err := questions.Read(folder)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(into, 0o755); err != nil {
		return err
	}
	var failed []error
	for _, r := range plan.Repositories {
		if !slices.Contains(names, r.Name) {
			continue
		}
		found, err := questions.More(ctx, plan, r, cache, spares, callerSpares, fewPaths, os.Stderr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: failed: %v\n", r.Name, err)
			failed = append(failed, fmt.Errorf("%s: %w", r.Name, err))
			continue
		}
		var items strings.Builder
		if err := questions.Print(&items, found.Questions); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(into, r.Name+".toml"), []byte(items.String()), 0o644); err != nil {
			return err
		}
		for i, one := range found.Paths {
			job := strings.ReplaceAll(r.Name, "_", "-") + "-path"
			if i > 0 {
				job += fmt.Sprintf("-%d", i+1)
			}
			if err := write(filepath.Join(into, "paths", job, "check"), *one); err != nil {
				return err
			}
		}
	}
	return errors.Join(failed...)
}
