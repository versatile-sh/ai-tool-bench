// Command graphify-lib judges the free answer of one agent session about a code base; it runs inside the container of the hidden check.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/sessions/graphify-lib/source"
)

const (
	repository = "/work/repo"
	original   = "/inputs/source"
	factsFile  = "/inputs/check/facts.json"
)

func main() {
	if err := run(os.Stdout, os.Getenv("REPLY")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out io.Writer, reply string) error {
	raw, err := os.ReadFile(factsFile)
	if err != nil {
		return err
	}
	var facts Facts
	if err := json.Unmarshal(raw, &facts); err != nil {
		return err
	}
	answer, err := os.ReadFile(reply)
	if err != nil {
		return err
	}
	changed, err := touched(original, repository)
	if err != nil {
		return err
	}
	code, err := source.Load(original)
	if err != nil {
		return err
	}
	report(out, facts, decide(facts, code.Index(), string(answer)), changed)
	return nil
}

func report(out io.Writer, facts Facts, got Judged, changed []string) {
	verdict := func(name string, good bool, about any) {
		if good {
			fmt.Fprintln(out, "PASS", name)
			return
		}
		fmt.Fprintf(out, "FAIL %s\n    %+v\n", name, about)
	}
	verdict("every function", len(got.Missing) == 0, got.Missing)
	verdict("right order", got.Ordered, "the steps come in another order")
	verdict("nothing false", len(got.Faults) == 0, got.Faults)
	verdict("code unchanged", len(changed) == 0, changed)
	fmt.Fprintf(out, "COUNT found %d %d\n", len(facts.Need)-len(got.Missing), len(facts.Need))
}

func touched(before, after string) ([]string, error) {
	var out []string
	installed := []string{"AGENTS.md", "CLAUDE.md", filepath.Join(".claude", "settings.json")}
	err := filepath.WalkDir(before, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		name, err := filepath.Rel(before, path)
		if err != nil || !entry.Type().IsRegular() || slices.Contains(installed, name) {
			return err
		}
		old, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if now, err := os.ReadFile(filepath.Join(after, name)); err != nil || !bytes.Equal(old, now) {
			out = append(out, name)
		}
		return nil
	})
	return out, err
}
