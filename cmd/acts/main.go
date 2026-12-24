// Command acts counts in how many published sessions without a tool the wrapper would have changed what a command printed.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/ceiling"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const usage = "usage: acts <case> <side without a tool> <folder with its streams> [more folders]"

func main() {
	root, err := repo.Root()
	if err == nil {
		err = run(root, os.Args[1:])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "stopped:", err)
		os.Exit(1)
	}
}

func run(root string, args []string) error {
	if len(args) < 3 {
		return errors.New(usage)
	}
	var rec session.Recording
	if err := load(filepath.Join(root, "cases", args[0], "recording.json"), &rec); err != nil {
		return err
	}
	counted := ceiling.NewActing(args[0], args[1])
	for _, row := range rec.Comparable() {
		if row.Arm != args[1] {
			continue
		}
		var problems error
		if !slices.ContainsFunc(args[2:], func(folder string) bool {
			err := counted.Add(folder, row.Stream, row.StreamSHA256)
			problems = errors.Join(problems, err)
			return err == nil
		}) {
			return problems
		}
	}
	if counted.Sessions == 0 {
		return fmt.Errorf("%s has no side %q", args[0], args[1])
	}
	path, all := filepath.Join(root, ceiling.ActsFile), []ceiling.Acting{}
	if err := load(path, &all); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	all = append(slices.DeleteFunc(all, func(one ceiling.Acting) bool { return one.Case == counted.Case }), counted)
	slices.SortFunc(all, func(a, b ceiling.Acting) int { return strings.Compare(a.Case, b.Case) })
	raw, err := json.MarshalIndent(all, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

func load(path string, into any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, into)
}
