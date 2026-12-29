package engine

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/sync/errgroup"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/measure"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

type row struct {
	result.Item
	texts    result.Ordered[string]
	returned result.Ordered[string]
	closed   bool
}

func (r *Bench) executed(ctx context.Context) ([]row, error) {
	return each(ctx, r.Items, func(ctx context.Context, item manifest.Item) (row, error) {
		commands, answers, err := r.Commands(ctx, item)
		if err != nil {
			return row{}, fmt.Errorf("%s: %w", item.ID, err)
		}
		outputs, err := r.outputs(ctx, commands, item.SortLines)
		if err != nil {
			return row{}, fmt.Errorf("%s: %w", item.ID, err)
		}
		out := row{Item: result.Item{ID: item.ID, Group: item.Group, Family: item.Family, Commands: commands, HookAnswers: answers}, closed: item.Closed}
		for _, command := range commands {
			out.texts.Set(command.Key, outputs[command.Value].text)
			out.ExitCodes.Set(command.Key, outputs[command.Value].code)
		}
		if err := r.trust(out); err != nil {
			return row{}, fmt.Errorf("%s: %w", item.ID, err)
		}
		if err := r.measureTexts(&out); err != nil {
			return row{}, err
		}
		if item.Facts != nil {
			if err := r.countFacts(item, &out); err != nil {
				return row{}, fmt.Errorf("%s: %w", item.ID, err)
			}
		}
		if err := r.countAnswers(item, &out); err != nil {
			return row{}, fmt.Errorf("%s: %w", item.ID, err)
		}
		if err := r.keepPromises(ctx, item, &out); err != nil {
			return row{}, fmt.Errorf("%s: %w", item.ID, err)
		}
		return out, nil
	})
}

type output struct {
	text string
	code int
}

func (r *Bench) outputs(ctx context.Context, commands result.Ordered[string], sorted bool) (map[string]output, error) {
	different := map[string]*output{}
	all, ctx := errgroup.WithContext(ctx)
	for _, command := range commands {
		if different[command.Value] != nil {
			continue
		}
		out := &output{}
		different[command.Value] = out
		all.Go(func() (err error) {
			out.text, out.code, err = r.stable(ctx, job{command: command.Value, sorted: sorted})
			return err
		})
	}
	if err := all.Wait(); err != nil {
		return nil, err
	}
	found := make(map[string]output, len(different))
	for command, out := range different {
		found[command] = *out
	}
	return found, nil
}

func (r *Bench) trust(out row) error {
	base := r.Baseline()
	original, _ := out.texts.Get(base)
	if size := utf8.RuneCountInString(original); size > measure.HostLimit && !r.Source.AllowOversize {
		return fmt.Errorf("the baseline has %d characters, over %d", size, measure.HostLimit)
	}
	expected, _ := out.ExitCodes.Get(base)
	for _, e := range out.ExitCodes {
		if e.Value != 0 && expected == 0 && !r.MayFail(e.Key) {
			text, _ := out.texts.Get(e.Key)
			return fmt.Errorf("%s failed (exit %d): %.200s", e.Key, e.Value, text)
		}
	}
	return nil
}

func (r *Bench) countFacts(item manifest.Item, out *row) error {
	original, _ := out.texts.Get(r.Baseline())
	for _, kind := range item.Facts {
		wanted := extract(kind.Pattern, original)
		if len(wanted) == 0 {
			return fmt.Errorf("the facts pattern %s matches nothing in the baseline", kind.Pattern)
		}
		counts, shared := visibleIn(r, wanted, out.texts, whole)
		out.Facts = plus(out.Facts, counts)
		out.share(everything, shared)
		if kind.Name != "" {
			out.FactsByKind.Set(kind.Name, counts)
		}
		for _, spec := range r.Metrics {
			if _, cuts := measure.HostView(spec.Name, ""); !cuts {
				continue
			}
			before, _ := out.FactsAfterCut.Get(spec.Name)
			counts, shared := visibleIn(r, wanted, out.texts, func(text string) string {
				seen, _ := measure.HostText(spec.Name, text)
				return seen
			})
			out.FactsAfterCut.Set(spec.Name, plus(before, counts))
			out.share(spec.Name, shared)
		}
	}
	return nil
}

func plus(sum, more result.Ordered[int]) result.Ordered[int] {
	for _, e := range more {
		before, _ := sum.Get(e.Key)
		sum.Set(e.Key, before+e.Value)
	}
	return sum
}

const everything = "all"

func (out *row) share(view string, more result.Ordered[int]) {
	before, _ := out.FactsShared.Get(view)
	out.FactsShared.Set(view, plus(before, more))
}

func whole(text string) string { return text }

func visibleIn[T interface{ visible(text string) bool }](r *Bench, wanted []T, texts result.Ordered[string], view func(string) string) (counts, shared result.Ordered[int]) {
	counts = result.Ordered[int]{{Key: "wanted", Value: len(wanted)}}
	seen := map[string][]bool{}
	for _, e := range texts {
		text, kept := view(e.Value), 0
		for _, f := range wanted {
			found := f.visible(text)
			seen[e.Key] = append(seen[e.Key], found)
			if found {
				kept++
			}
		}
		counts.Set(e.Key, kept)
	}
	for _, p := range r.Comparisons {
		both := 0
		for i := range wanted {
			if seen[p.Arm][i] && seen[p.Against][i] {
				both++
			}
		}
		shared.Set(versus(p), both)
	}
	return counts, shared
}

func versus(p manifest.Pair) string { return p.Arm + " vs " + p.Against }

func (r *Bench) measureTexts(out *row) error {
	for _, e := range out.texts {
		if len(r.Promises) == 0 && blank(e.Value) {
			return fmt.Errorf("%s: %s produced no text", out.ID, e.Key)
		}
	}
	for _, spec := range r.Metrics {
		var values result.Ordered[*float64]
		for _, e := range out.texts {
			if r.crashed(out, e.Key) {
				values.Set(e.Key, nil)
				continue
			}
			value, known := measure.Builtin(spec.Name, e.Value)
			if !known {
				return fmt.Errorf("%s: metric %q is not built in", out.ID, spec.Name)
			}
			values.Set(e.Key, &value)
		}
		out.Metrics.Set(spec.Name, values)
	}
	return nil
}

func publish(rows []row) ([]result.Item, Evidence) {
	items, evidence := make([]result.Item, len(rows)), Evidence{}
	for i, out := range rows {
		for _, e := range out.texts {
			out.Texts.Set(e.Key, []result.Text{evidence.add(out.ID+"."+e.Key+".txt", e.Value, out.closed)})
		}
		for i, e := range out.returned {
			out.Returned.Set(e.Key, evidence.add(fmt.Sprintf("%s.returned-%d.txt", out.ID, i+1), e.Value, out.closed))
		}
		items[i] = out.Item
	}
	return items, evidence
}

func each[In, Out any](ctx context.Context, all []In, do func(context.Context, In) (Out, error)) ([]Out, error) {
	done := make([]Out, len(all))
	group, ctx := errgroup.WithContext(ctx)
	for i, one := range all {
		group.Go(func() (err error) {
			done[i], err = do(ctx, one)
			return err
		})
	}
	return done, group.Wait()
}

func key(a result.Arm) string {
	if a.Key != "" {
		return a.Key
	}
	return a.Name
}

func blank(text string) bool { return strings.TrimSpace(text) == "" }

func sortLines(text string) string {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	slices.Sort(lines)
	return strings.Join(lines, "\n")
}
