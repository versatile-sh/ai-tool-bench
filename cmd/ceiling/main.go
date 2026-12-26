// Command ceiling counts what each command of the agent printed in the sessions without a tool, and what that cost.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/ceiling"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const usage = "usage: ceiling <case> <side without a tool> <folder of the recording with its streams>"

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
	if len(args) != 3 {
		return errors.New(usage)
	}
	rec, prices := session.Recording{}, struct{ Prices map[string]session.Price }{}
	if err := load(filepath.Join(root, "cases", args[0], "recording.json"), &rec); err != nil {
		return err
	}
	if _, err := toml.DecodeFile(filepath.Join(root, "sessions", "plan.toml"), &prices); err != nil {
		return err
	}
	price, ok := prices.Prices[rec.Model]
	if !ok {
		return fmt.Errorf("the plan has no price for %s", rec.Model)
	}
	counted := ceiling.Recording{Case: args[0], Side: args[1], Sessions: []ceiling.Session{}}
	for _, row := range rec.Comparable() {
		if row.Arm != args[1] {
			continue
		}
		if row.AloneUSD == nil || row.CostUSD == nil {
			return fmt.Errorf("%s has no price", row.Stream)
		}
		if row.SentLongPrompt() {
			return fmt.Errorf("%s has a request with a long prompt, which costs more than the price that this count uses", row.Stream)
		}
		one, err := ceiling.Count(args[2], row.Stream, row.StreamSHA256, price)
		if err != nil {
			return err
		}
		one.PriceUSD, one.GiftUSD = *row.AloneUSD, *row.CostUSD
		counted.Sessions = append(counted.Sessions, one)
	}
	if len(counted.Sessions) == 0 {
		return fmt.Errorf("%s has no side %q", args[0], args[1])
	}
	return store(filepath.Join(root, ceiling.File), counted)
}

func load(path string, into any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, into)
}

func store(path string, counted ceiling.Recording) error {
	all := []ceiling.Recording{}
	if err := load(path, &all); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	at := slices.IndexFunc(all, func(one ceiling.Recording) bool { return one.Case == counted.Case })
	if at < 0 {
		all = append(all, counted)
	} else {
		all[at] = counted
	}
	raw, err := json.MarshalIndent(all, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}
