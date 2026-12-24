package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/versatile-sh/ai-tool-bench/internal/derive"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
)

func derived(ctx context.Context, root string, write bool) (err error) {
	fresh, err := os.MkdirTemp("", "aibench-derive-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(fresh)) }()
	inputs.UseCache(fresh)
	files, err := derive.All(ctx, root)
	if err != nil {
		return err
	}
	expected := published{}
	for _, f := range files {
		expected[f.Path] = f.Content
		fmt.Printf("%s: %d rows\n", f.Path, f.Rows)
	}
	if write {
		return expected.write(root, nil)
	}
	return expected.compare(root, nil)
}
