package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"golang.org/x/sync/errgroup"

	"github.com/versatile-sh/ai-tool-bench/internal/choice"
	"github.com/versatile-sh/ai-tool-bench/internal/engine"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/part"
	"github.com/versatile-sh/ai-tool-bench/internal/report"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

type published map[string][]byte

func measure(ctx context.Context, root string, write bool, ids []string, own part.Part) error {
	all, chosen, err := choose(root, ids)
	if err != nil {
		return err
	}
	if !write {
		if err := settle(root, chosen, false, len(ids) == 0); err != nil {
			return err
		}
	}
	chosen = part.Pick(own, chosen)
	whole := len(ids) == 0 && own.Whole()
	files, results, err := build(ctx, root, chosen, !write)
	if err != nil {
		return err
	}
	for _, r := range results {
		fmt.Println(report.Terminal(r))
	}
	missing := ""
	if len(ids) > 0 {
		results, missing, err = withPublished(root, all, results)
		if err != nil {
			return err
		}
	}
	if missing != "" {
		fmt.Printf("The pages about all cases stay as they are, because %s has no result yet.\n", missing)
	} else if write || whole {
		if err := files.summarize(root, results); err != nil {
			return err
		}
	}
	extra, err := leftovers(root, files, chosen, whole)
	if err != nil {
		return err
	}
	if write {
		return files.write(root, extra)
	}
	return files.compare(root, extra)
}

func choose(root string, ids []string) (all, chosen []manifest.Case, err error) {
	if all, err = cases(root); err != nil {
		return nil, nil, err
	}
	return pick(all, ids)
}

func pick(declared []manifest.Case, ids []string) (all, chosen []manifest.Case, err error) {
	for _, c := range declared {
		if !c.Draft {
			all = append(all, c)
		} else if slices.Contains(ids, c.ID) {
			return nil, nil, fmt.Errorf("%s is a draft without a result; take draft = true out of its case.toml before its first run", c.ID)
		}
	}
	if len(ids) == 0 {
		return all, all, nil
	}
	for _, id := range ids {
		at := slices.IndexFunc(all, func(c manifest.Case) bool { return c.ID == id })
		if at < 0 {
			return nil, nil, fmt.Errorf("there is no case %q", id)
		}
		chosen = append(chosen, all[at])
	}
	return all, chosen, nil
}

func withPublished(root string, all []manifest.Case, measured []result.Result) (results []result.Result, missing string, err error) {
	for _, c := range all {
		if at := slices.IndexFunc(measured, func(r result.Result) bool { return r.ID == c.ID }); at >= 0 {
			results = append(results, measured[at])
			continue
		}
		raw, err := os.ReadFile(filepath.Join(root, "results", c.ID+".json"))
		if errors.Is(err, fs.ErrNotExist) {
			return nil, c.ID, nil
		}
		if err != nil {
			return nil, "", err
		}
		var old result.Result
		if err := json.Unmarshal(raw, &old); err != nil {
			return nil, "", fmt.Errorf("results/%s.json: %w", c.ID, err)
		}
		results = append(results, old)
	}
	return results, "", nil
}

func settle(root string, chosen []manifest.Case, write, everything bool) error {
	results, evidence := make([]result.Result, len(chosen)), make([]engine.Evidence, len(chosen))
	refused := make([]error, len(chosen))
	var group sync.WaitGroup
	for i, c := range chosen {
		group.Go(func() { results[i], evidence[i], refused[i] = again(root, c) })
	}
	group.Wait()
	if err := errors.Join(refused...); err != nil {
		return err
	}
	files, err := pages(results, evidence)
	if err != nil {
		return err
	}
	if everything {
		if err := files.summarize(root, results); err != nil {
			return err
		}
	}
	fmt.Printf("%d results computed again from the stored items, without a container:\n", len(results))
	extra, err := leftovers(root, files, chosen, everything)
	if err != nil {
		return err
	}
	if write {
		return files.write(root, extra)
	}
	return files.compare(root, extra)
}

func again(root string, c manifest.Case) (result.Result, engine.Evidence, error) {
	raw, err := os.ReadFile(filepath.Join(root, "results", c.ID+".json"))
	if err != nil {
		return result.Result{}, nil, err
	}
	var stored result.Result
	if err := json.Unmarshal(raw, &stored); err != nil {
		return result.Result{}, nil, fmt.Errorf("results/%s.json: %w", c.ID, err)
	}
	evidence, err := texts(filepath.Join(root, "results/evidence", c.ID))
	if err != nil {
		return result.Result{}, nil, err
	}
	settled, err := engine.Settle(c, stored, evidence)
	return settled, evidence, err
}

func texts(folder string) (engine.Evidence, error) {
	entries, err := os.ReadDir(folder)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	out := engine.Evidence{}
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(folder, entry.Name()))
		if err != nil {
			return nil, err
		}
		out[entry.Name()] = string(raw)
	}
	return out, nil
}

func build(ctx context.Context, root string, chosen []manifest.Case, verifying bool) (published, []result.Result, error) {
	if err := sandbox.Prepare(ctx); err != nil {
		return nil, nil, err
	}
	results, evidence := make([]result.Result, len(chosen)), make([]engine.Evidence, len(chosen))
	group, inner := errgroup.WithContext(ctx)
	for i, c := range chosen {
		group.Go(func() (err error) {
			results[i], evidence[i], err = measured(inner, root, c, verifying)
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return nil, nil, err
	}
	files, err := pages(results, evidence)
	return files, results, err
}

func measured(ctx context.Context, root string, c manifest.Case, verifying bool) (result.Result, engine.Evidence, error) {
	if verifying && c.PublicWith != "" {
		return again(root, c)
	}
	return engine.Run(ctx, c)
}

func pages(results []result.Result, evidence []engine.Evidence) (published, error) {
	files := published{}
	for i, r := range results {
		raw, err := result.JSON(r)
		if err != nil {
			return nil, err
		}
		files["results/"+r.ID+".json"] = raw
		files["results/"+r.ID+".md"] = []byte(report.Page(r, evidence[i]))
		for name, text := range evidence[i] {
			files[place(r.ID, name)] = []byte(text)
		}
	}
	return files, nil
}

const localOnly = ".cache/"

func place(id, name string) string {
	if withheld, ok := strings.CutPrefix(name, engine.Withheld); ok {
		return localOnly + engine.Withheld + id + "/" + withheld
	}
	return "results/evidence/" + id + "/" + name
}

func (p published) summarize(root string, results []result.Result) error {
	results = slices.DeleteFunc(slices.Clone(results), func(r result.Result) bool { return r.Apart != "" })
	index := report.Index(results)
	raw, err := result.JSON(index)
	if err != nil {
		return err
	}
	p["results/index.json"] = raw
	best, err := choice.Make(results)
	if err != nil {
		return err
	}
	if raw, err = result.JSON(best); err != nil {
		return err
	}
	p["results/best.json"] = raw
	p["docs/results.svg"] = []byte(report.MainChart(index))
	p["docs/results-all.svg"] = []byte(report.Chart(results))
	for name, block := range map[string]string{"README.md": report.Summary(index), "docs/METHOD.md": report.Luck(index)} {
		document, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return err
		}
		spliced, err := report.Splice(string(document), block)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		p[name] = []byte(spliced)
	}
	return nil
}

const waysFolder = "results/ways/"

func leftovers(root string, files published, chosen []manifest.Case, everything bool) ([]string, error) {
	folders := []string{"results"}
	if !everything {
		folders = nil
		for _, c := range chosen {
			folders = append(folders, "results/evidence/"+c.ID)
		}
	}
	kept := map[string]bool{selftestFile: true}
	for _, c := range chosen {
		if c.Source.Evidence == manifest.Recorded {
			kept[place(c.ID, session.ExamplesFile)] = true
			kept[waysFolder+c.ID+".json"] = true
		}
	}
	var extra []string
	for _, folder := range folders {
		err := filepath.WalkDir(filepath.Join(root, folder), func(path string, entry fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil || entry.IsDir() {
				return err
			}
			name, err := filepath.Rel(root, path)
			if _, known := files[filepath.ToSlash(name)]; !known && !kept[filepath.ToSlash(name)] {
				extra = append(extra, filepath.ToSlash(name))
			}
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return extra, nil
}

func (p published) write(root string, extra []string) error {
	for name, content := range p {
		target := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, content, 0o644); err != nil {
			return err
		}
	}
	for _, name := range extra {
		if err := os.Remove(filepath.Join(root, name)); err != nil {
			return err
		}
	}
	return nil
}

func (p published) compare(root string, extra []string) error {
	maps.DeleteFunc(p, func(name string, _ []byte) bool { return strings.HasPrefix(name, localOnly) })
	different := 0
	for _, name := range slices.Sorted(maps.Keys(p)) {
		old, err := os.ReadFile(filepath.Join(root, name))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err == nil && bytes.Equal(old, p[name]) {
			continue
		}
		different++
		fmt.Printf("DIFFERENT: %s %s\n", name, firstDifference(old, p[name]))
	}
	for _, name := range extra {
		fmt.Printf("DIFFERENT: %s is published but no longer measured\n", name)
	}
	fmt.Printf("%d of %d files identical to the published ones\n", len(p)-different, len(p))
	if different+len(extra) > 0 {
		return errDifferent
	}
	return nil
}

func firstDifference(old, now []byte) string {
	if old == nil {
		return "is not published yet"
	}
	before, after := bytes.Split(old, []byte("\n")), bytes.Split(now, []byte("\n"))
	for i := range min(len(before), len(after)) {
		if !bytes.Equal(before[i], after[i]) {
			return fmt.Sprintf("line %d: published %.120q, measured %.120q", i+1, before[i], after[i])
		}
	}
	return fmt.Sprintf("has %d lines instead of %d", len(after), len(before))
}
