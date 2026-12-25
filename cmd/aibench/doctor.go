package main

import (
	"context"
	"errors"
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

const copiesOfATest = 2

func looked(ctx context.Context, root string, ids []string, plan string) error {
	lists := []result.Ordered[result.Input]{}
	if plan == "" || len(ids) > 0 {
		_, chosen, err := choose(root, ids)
		if err != nil {
			return err
		}
		for _, c := range chosen {
			lists = append(lists, c.Inputs)
		}
	}
	host := doctor.OnThisComputer()
	host.Lookup = os.LookupEnv
	var err, unknown error
	host.Cache, err = inputs.Folder()
	host.Needs, unknown = inputs.Needed(copiesOfATest, lists...)
	if err := errors.Join(err, unknown); err != nil {
		return err
	}
	if plan != "" {
		list, err := toRecord(ctx, &host, root, plan)
		if err != nil {
			return err
		}
		lists = append(lists, list)
	}
	host.Missing = missing(slices.Concat(lists...))

	tests, recordings := host.Look(ctx, plan != "")
	doctor.Print(os.Stdout, "Repeat a result, or test a tool without a model:", tests)
	if plan != "" {
		doctor.Print(os.Stdout, "Record "+plan+" with Claude Code:", recordings)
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

func toRecord(ctx context.Context, host *doctor.Host, root, path string) (result.Ordered[result.Input], error) {
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	plan, err := session.Load(ctx, path, inputs.Fetch)
	if err != nil {
		return nil, err
	}
	host.Licence, host.Key, host.Sides = plan.SignIn.Licence, plan.SignIn.Key, len(plan.Arms)
	list := result.Ordered[result.Input]{}
	for _, name := range slices.Sorted(maps.Keys(plan.Inputs)) {
		list.Set(name, plan.Inputs[name].Pin())
	}
	recording, err := inputs.Needed(1, list)
	host.Needs = host.Needs.And(recording)
	return list, err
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
