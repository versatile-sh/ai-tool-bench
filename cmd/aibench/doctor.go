package main

import (
	"context"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/doctor"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	planFile      = "sessions/plan.toml"
	copiesOfATest = 2
)

func looked(ctx context.Context, root string, ids []string, sessions bool) error {
	_, chosen, err := choose(root, ids)
	if err != nil {
		return err
	}
	host := doctor.OnThisComputer()
	host.Lookup = os.LookupEnv
	if host.Cache, err = inputs.Folder(); err != nil {
		return err
	}
	lists := []result.Ordered[result.Input]{}
	for _, c := range chosen {
		lists = append(lists, c.Inputs)
	}
	if host.Needs, err = inputs.Needed(copiesOfATest, lists...); err != nil {
		return err
	}
	if sessions {
		plan, err := session.Load(ctx, filepath.Join(root, planFile), inputs.Fetch)
		if err != nil {
			return err
		}
		host.Licence, host.Key = plan.SignIn.Licence, plan.SignIn.Key
		list := result.Ordered[result.Input]{}
		for name, in := range plan.Inputs {
			list.Set(name, in.Pin())
		}
		recording, err := inputs.Needed(1, list)
		if err != nil {
			return err
		}
		lists = append(lists, list)
		host.Needs = host.Needs.And(recording)
	}
	host.Missing = missing(slices.Concat(lists...))

	tests, recordings := host.Look(ctx, sessions)
	doctor.Print(os.Stdout, "Repeat a result, or test a tool without a model:", tests)
	if sessions {
		doctor.Print(os.Stdout, "Record sessions with Claude Code:", recordings)
	}
	found := append(tests, recordings...)
	if faults := doctor.Count(found, doctor.Fault); faults > 0 {
		return fmt.Errorf("faults on this computer: %d; do what stands behind \"repair\" and look again", faults)
	}
	if notes := doctor.Count(found, doctor.Note); notes > 0 {
		fmt.Printf("No fault. Notes to read first: %d\n", notes)
		return nil
	}
	fmt.Println("No fault. This computer is fit for it.")
	return nil
}

func missing(needed result.Ordered[result.Input]) []string {
	servers := map[string]bool{}
	for _, in := range needed {
		if inputs.Here(in.Key, in.Value) {
			continue
		}
		if at, err := url.Parse(in.Value.URL); err == nil && at.Host != "" {
			servers[at.Host] = true
		}
	}
	return slices.Sorted(maps.Keys(servers))
}
