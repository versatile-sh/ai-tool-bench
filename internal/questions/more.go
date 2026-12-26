package questions

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// Drawn has the questions of one repository, with spares, and its call paths in the order of the draw.
type Drawn struct {
	Questions []Question
	Paths     []*Trace
}

// More draws what Ask draws, then spare questions about callers and about what breaks, and several call paths.
func More(ctx context.Context, plan Plan, r Repository, cache string, spares, callers, paths int, log io.Writer) (Drawn, error) {
	found, err := with(ctx, plan, r, cache, log, func(a *asker) ([]Drawn, error) {
		out, err := a.spared(ctx, spares, callers, paths, log)
		return []Drawn{out}, err
	})
	if err != nil {
		return Drawn{}, err
	}
	return found[0], nil
}

func (a *asker) spared(ctx context.Context, spares, callers, paths int, log io.Writer) (Drawn, error) {
	var out Drawn
	if err := a.index(ctx); err != nil {
		return out, err
	}
	var order []string
	for _, path := range a.files {
		if !a.tests.MatchString(path) {
			order = append(order, path)
		}
	}
	slices.SortFunc(order, func(x, y string) int { return cmp.Compare(lot(a.Name, x), lot(a.Name, y)) })
	slots := []slot{
		{"where-type", where, a.typeDefined}, {"where-function", where, a.functionDefined},
		{"callers-1", callersOf, a.called}, {"callers-2", callersOf, a.called},
		{"breaks-1", breaksWhen, a.reached}, {"breaks-2", breaksWhen, a.reached},
	}
	for n := range spares {
		slots = append(slots, slot{fmt.Sprintf("breaks-%d", n+3), breaksWhen, a.reached})
	}
	for n := range callers {
		slots = append(slots, slot{fmt.Sprintf("callers-%d", n+3), callersOf, a.called})
	}
	taken, spots := map[string]bool{}, map[string]bool{}
	for _, want := range slots {
		q, file, err := a.first(ctx, order, taken, want)
		if err != nil && strings.HasPrefix(want.id, "callers") {
			q, file, err = a.first(ctx, order, maps.Clone(spots), want)
		}
		if err != nil {
			fmt.Fprintf(log, "%s: %s: %v\n", a.Name, want.id, err)
			continue
		}
		taken[file] = true
		for _, spot := range q.spots() {
			taken[spot], spots[spot] = true, true
		}
		q.ID, q.Group, q.Repository = a.Name+"-"+want.id, want.group, a.Name
		out.Questions = append(out.Questions, *q)
		fmt.Fprintf(log, "%s: drew %s\n", a.Name, q.ID)
	}
	var err error
	out.Paths, err = (&tracer{a}).several(ctx, paths, log)
	return out, err
}

func (t *tracer) several(ctx context.Context, count int, log io.Writer) ([]*Trace, error) {
	var order []string
	for _, path := range t.files {
		if !t.tests.MatchString(path) {
			order = append(order, path)
		}
	}
	slices.SortFunc(order, func(x, y string) int { return cmp.Compare(lot("sessions", t.Name, x), lot("sessions", t.Name, y)) })
	var out []*Trace
	for _, path := range order {
		for _, s := range t.in[path] {
			if len(out) == count {
				return out, nil
			}
			if s.inner || !askable(s) || s.kind != functionKind && s.kind != methodKind || t.names[s.full(".")] != 1 || !t.fixed(s) {
				continue
			}
			found, err := t.path(ctx, s)
			if err != nil {
				return out, fmt.Errorf("%s in %s: %w", s.full("."), path, err)
			}
			if found != nil {
				found.Kind, found.Repository = "path", t.Name
				out = append(out, found)
				fmt.Fprintf(log, "%s: drew path %d\n", t.Name, len(out))
			}
		}
	}
	return out, nil
}

// Source is the pinned input of a repository, as Read found it in case.toml.
func (r Repository) Source() result.Input { return r.source }
