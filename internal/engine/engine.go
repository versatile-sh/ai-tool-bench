// Package engine measures one case; the same case gives the same bytes on every machine.
package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/measure"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

// Evidence holds every measured text by file name; the name of one that is not published starts with Withheld.
type Evidence map[string]string

// Bench is a case whose inputs are on this machine, in two copies that differ only in the order of their files.
type Bench struct {
	manifest.Case
	folders map[string]string
	made    result.Ordered[result.Made]
	boxes   [2]sandbox.Box
}

// Run measures one case and returns the result with every text it was computed from.
func Run(ctx context.Context, c manifest.Case) (result.Result, Evidence, error) {
	out, evidence, err := measured(ctx, c)
	if err != nil {
		return result.Result{}, nil, fmt.Errorf("%s: %w", c.ID, err)
	}
	return out, evidence, nil
}

func measured(ctx context.Context, c manifest.Case) (result.Result, Evidence, error) {
	r, err := Open(ctx, c)
	if err != nil {
		return result.Result{}, nil, err
	}
	rows, err := r.rows(ctx)
	if err != nil {
		return result.Result{}, nil, err
	}
	if len(rows) != c.ExpectItems {
		return result.Result{}, nil, fmt.Errorf("read %d items, expected %d", len(rows), c.ExpectItems)
	}
	if c.Independent == "" && !slices.ContainsFunc(rows, func(one row) bool { return one.Family != "" }) {
		return result.Result{}, nil, errors.New("no item has a family, although the case names a place for it")
	}
	if err := r.examples(rows); err != nil {
		return result.Result{}, nil, err
	}
	overhead, err := r.overhead(ctx)
	if err != nil {
		return result.Result{}, nil, err
	}
	items, evidence := publish(rows)
	exhibits, err := r.exhibits(ctx, evidence)
	if err != nil {
		return result.Result{}, nil, err
	}
	out, err := r.settle(result.Result{Items: items, Exhibits: exhibits, Overhead: overhead, Made: r.made})
	return out, evidence, err
}

// Settle computes everything again that follows from the stored measurements of a case, without a container.
// Facts are counted again where the texts are stored. It refuses a result that was measured with other sides, metrics or inputs than the case names now.
func Settle(c manifest.Case, stored result.Result, texts Evidence) (result.Result, error) {
	now := result.Result{Arms: unexplained(c.Arms), MetricSpecs: c.Metrics, Inputs: c.Inputs, Promises: withoutCounts((&Bench{Case: c}).promised(nil))}
	before := result.Result{Arms: unexplained(stored.Arms), MetricSpecs: stored.MetricSpecs, Inputs: stored.Inputs, Promises: withoutCounts(stored.Promises)}
	same, err := equal(now, before)
	if err != nil {
		return result.Result{}, fmt.Errorf("%s: %w", c.ID, err)
	}
	if !same || len(stored.Items) != c.ExpectItems {
		return result.Result{}, fmt.Errorf("%s: the case changed after it was measured; run it again", c.ID)
	}
	bench := &Bench{Case: c}
	if err := bench.recount(stored.Items, texts); err != nil {
		return result.Result{}, fmt.Errorf("%s: %w", c.ID, err)
	}
	for i := range stored.Items {
		bench.average(&stored.Items[i])
	}
	for i := range stored.Exhibits {
		if _, _, err := texts.read(&stored.Exhibits[i].Text, false); err != nil {
			return result.Result{}, fmt.Errorf("%s: %w", c.ID, err)
		}
	}
	out, err := bench.settle(stored)
	if err != nil {
		return result.Result{}, fmt.Errorf("%s: %w", c.ID, err)
	}
	return out, nil
}

func (r *Bench) recount(items []result.Item, texts Evidence) error {
	for _, asked := range r.Items {
		at := slices.IndexFunc(items, func(i result.Item) bool { return i.ID == asked.ID })
		if at < 0 {
			return fmt.Errorf("%s was not measured; run the case again", asked.ID)
		}
		out := row{Item: items[at], closed: asked.Closed}
		out.Family, out.Group = asked.Family, asked.Group
		if !sameAnswers(asked.Answers, out.Answers) || !sameAnswers(asked.Neutral, out.Neutral) {
			return fmt.Errorf("%s: its right answers changed; run the case again", asked.ID)
		}
		commands, whole := r.Case.Commands(asked), true
		for _, arm := range r.Arms {
			want, _ := commands.Get(arm.Name)
			if ran, _ := out.Commands.Get(arm.Name); arm.Hook == "" && ran != want {
				return fmt.Errorf("%s: the command of %s changed; run the case again", asked.ID, arm.Name)
			}
			files, _ := out.Texts.Get(arm.Name)
			for i := range files {
				text, known, err := texts.read(&files[i], asked.Closed)
				if err != nil {
					return fmt.Errorf("%s: %w", asked.ID, err)
				}
				out.texts.Set(arm.Name, text)
				whole = whole && known
			}
		}
		returned, err := out.readReturned(texts)
		if err != nil {
			return fmt.Errorf("%s: %w", asked.ID, err)
		}
		if whole && returned {
			if err := r.countAgain(asked, &out); err != nil {
				return fmt.Errorf("%s: %w", asked.ID, err)
			}
		}
		items[at] = out.Item
	}
	return nil
}

func (r *Bench) countAgain(asked manifest.Item, out *row) error {
	out.Facts, out.FactsByKind, out.FactsAfterCut, out.FactsShared = nil, nil, nil, nil
	if asked.Facts != nil {
		if err := r.countFacts(asked, out); err != nil {
			return err
		}
	}
	if err := r.countAnswers(asked, out); err != nil {
		return err
	}
	r.judgePromises(asked, out)
	return nil
}

func unexplained(arms []result.Arm) []result.Arm {
	arms = slices.Clone(arms)
	for i := range arms {
		arms[i].Why, arms[i].ToolRuns, arms[i].Tool, arms[i].Plain, arms[i].Sentence, arms[i].Asks, arms[i].Pasted, arms[i].Ours, arms[i].Waits, arms[i].Pages = "", nil, nil, "", "", "", "", false, "", ""
	}
	return arms
}

func equal(a, b result.Result) (bool, error) {
	one, first := result.JSON(a)
	other, second := result.JSON(b)
	return bytes.Equal(one, other), errors.Join(first, second)
}

func (r *Bench) settle(stored result.Result) (result.Result, error) {
	c, items := r.Case, stored.Items
	comparisons := r.compare(items)
	claims, err := recompute(c.Claims, comparisons)
	if err != nil {
		return result.Result{}, err
	}
	out := result.Result{
		ID: c.ID, Title: c.Title, Short: c.Short, Note: c.Note, Question: c.Question, Limits: c.Limits, NoSaving: c.NoSaving, Apart: c.Apart, Function: c.Function, Order: c.Order, Pages: c.Pages, PublicWith: c.PublicWith, Evidence: c.Source.Evidence, FirstPart: c.Source.FirstPart, SmallestChange: c.SmallestChange,
		Harness: c.Harness, IndependentItems: c.Independent, Warnings: r.warnings(items), Exhibits: stored.Exhibits, Arms: c.Arms, MetricSpecs: c.Metrics, AnswerChecks: c.Answers, Inputs: c.Inputs, Made: stored.Made,
		Standings: r.standings(items), Comparisons: comparisons,
		Overhead: stored.Overhead, Claims: claims, Promises: r.promised(items), Items: items,
	}
	stats.Settle(&out)
	r.see(&out)
	r.weigh(&out)
	r.name(&out)
	return out, nil
}

func (r *Bench) name(out *result.Result) {
	for i := range out.Comparisons {
		c := &out.Comparisons[i]
		r.say(c.Metrics)
		for _, g := range c.Groups {
			r.say(g.Value.Metrics)
		}
	}
}

func (r *Bench) say(metrics result.Ordered[result.Paired]) {
	for i := range metrics {
		m := &metrics[i]
		at := slices.IndexFunc(r.Metrics, func(spec result.Metric) bool { return spec.Name == m.Key })
		good, bad := measure.Words(r.Harness.Board, m.Key)
		if at >= 0 && r.Metrics[at].Better == "higher" {
			good, bad = bad, good
		}
		m.Value.Says = stats.Said(m.Value.Verdict, good, bad)
	}
}

// Open downloads the inputs of a case and prepares the containers of its commands.
func Open(ctx context.Context, c manifest.Case) (*Bench, error) {
	copies, err := inputs.All(ctx, c.Inputs)
	if err != nil {
		return nil, err
	}
	return &Bench{
		Case: c, folders: copies.First, made: copies.Made,
		boxes: [2]sandbox.Box{box(c, copies.First), box(c, copies.Second)},
	}, nil
}

func box(c manifest.Case, folders map[string]string) sandbox.Box {
	b := sandbox.Box{Inputs: folders}
	for _, name := range c.Source.Path {
		b.Path = append(b.Path, "/inputs/"+name)
	}
	if c.Source.Cwd != "" {
		b.Workdir = "/inputs/" + c.Source.Cwd
	} else {
		b.Case = c.Dir
	}
	return b
}

// Box returns a container that sees the first copy of the inputs.
func (r *Bench) Box() sandbox.Box {
	b := r.boxes[0]
	b.Inputs = maps.Clone(b.Inputs)
	return b
}

type job struct {
	command, stdin string
	env            map[string]string
	sorted         bool
}

func (r *Bench) stable(ctx context.Context, j job) (string, int, error) {
	var texts [2]string
	var codes [2]int
	both, ctx := errgroup.WithContext(ctx)
	for i, b := range r.boxes {
		both.Go(func() (err error) {
			b.Env = j.env
			texts[i], codes[i], err = b.Run(ctx, j.command, j.stdin)
			if j.sorted {
				texts[i] = sortLines(texts[i])
			}
			return err
		})
	}
	if err := both.Wait(); err != nil {
		return "", 0, err
	}
	if texts[0] != texts[1] || codes[0] != codes[1] {
		return "", 0, fmt.Errorf("not deterministic: two copies of the same files gave different outputs: %s", j.command)
	}
	return texts[0], codes[0], nil
}

func (r *Bench) rows(ctx context.Context) ([]row, error) {
	switch {
	case r.Source.Evidence == manifest.Executed:
		return r.executed(ctx)
	default:
		return r.sessions()
	}
}

func (r *Bench) sourceFile() ([]byte, error) {
	folder, path := r.Dir, r.Source.File
	if input, rest, split := strings.Cut(path, ":"); split {
		dir, known := r.folders[input]
		if !known {
			return nil, fmt.Errorf("source.file names the unknown input %q", input)
		}
		folder, path = dir, rest
	}
	if !filepath.IsLocal(path) {
		return nil, fmt.Errorf("source.file %q leaves its folder", path)
	}
	return os.ReadFile(filepath.Join(folder, path))
}
