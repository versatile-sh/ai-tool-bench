package questions

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
)

const (
	farthest   = 3
	mostOnPath = 60
)

// Function is one function of a repository; Calls has the lines in it that make it part of an answer.
type Function struct {
	Name  string `json:"name"`
	Owner string `json:"owner,omitempty"`
	File  string `json:"file"`
	From  int    `json:"from"`
	To    int    `json:"to"`
	Calls []int  `json:"calls,omitempty"`
	// Plain is true for a name that several functions have or that is an ordinary word; an answer must then say which one it means.
	Plain bool `json:"plain,omitempty"`
	// Twin is true when another function of the same answer has this name; then the type or the file must tell them apart.
	Twin bool `json:"twin,omitempty"`
	// Also is the name under which the function that calls it imports it.
	Also string `json:"also,omitempty"`
	// Other are more names that a person can rightly give to the same place, such as the function around an inner one.
	Other []string `json:"other,omitempty"`
}

// Trace is one question for an agent with the facts that judge a free answer; its kind is callers, breaks or path.
type Trace struct {
	Kind       string   `json:"kind"`
	Repository string   `json:"repository"`
	Target     Function `json:"target"`
	// Need is every function that a right answer names; for a path they are in order, from the start to the target.
	Need []Function `json:"need"`
	// Free are functions that an answer may name or leave out, such as tests.
	Free []Function `json:"free,omitempty"`
	// Wrong are functions with the same word in them that do not belong to the answer.
	Wrong []Function `json:"wrong,omitempty"`
}

type tracer struct{ *asker }

type web struct {
	order []string
	nodes map[string]caller
	up    map[string][]string
	depth map[string]int
	start string
}

// CallPath prepares one repository, starts its language server and returns the call path that fits after skipping some, in a fixed random order.
func CallPath(ctx context.Context, plan Plan, r Repository, cache string, skip int, log io.Writer) (*Trace, error) {
	found, err := with(ctx, plan, r, cache, log, func(a *asker) ([]*Trace, error) {
		one, err := (&tracer{a}).draw(ctx, skip)
		return []*Trace{one}, err
	})
	if err != nil {
		return nil, err
	}
	return found[0], nil
}

func (t *tracer) draw(ctx context.Context, skip int) (*Trace, error) {
	if err := t.index(ctx); err != nil {
		return nil, err
	}
	var order []string
	for _, path := range t.files {
		if !t.tests.MatchString(path) {
			order = append(order, path)
		}
	}
	slices.SortFunc(order, func(x, y string) int { return cmp.Compare(lot("sessions", t.Name, x), lot("sessions", t.Name, y)) })
	for _, path := range order {
		for _, s := range t.in[path] {
			if s.inner || !askable(s) || s.kind != functionKind && s.kind != methodKind || t.names[s.full(".")] != 1 || !t.fixed(s) {
				continue
			}
			found, err := t.path(ctx, s)
			if err != nil {
				return nil, fmt.Errorf("%s in %s: %w", s.full("."), path, err)
			}
			if found != nil && skip > 0 {
				skip--
				continue
			}
			if found != nil {
				found.Kind, found.Repository = "path", t.Name
				return found, nil
			}
		}
	}
	return nil, errors.New("no function fits")
}

func (t *tracer) fixed(s symbol) bool {
	return s.kind == functionKind && s.owner == "" || t.bares[s.name] == 1
}

func (t *tracer) closure(ctx context.Context, s symbol) (*web, error) {
	near, err := t.asker.direct(ctx, s)
	if err != nil || len(near) == 0 || len(near) > mostReached {
		return nil, err
	}
	start := fmt.Sprintf("%s:%d:%d", s.path, s.at.Start.Line, s.at.Start.Character)
	out := &web{order: []string{start}, nodes: map[string]caller{}, up: map[string][]string{}, depth: map[string]int{start: 0}, start: start}
	for i, plain := 0, 0; i < len(out.order); i++ {
		key := out.order[i]
		if i > 0 {
			if t.tests.MatchString(out.nodes[key].path) || out.depth[key] > farthest {
				continue
			}
			if plain++; plain > mostOnPath {
				return nil, nil //nolint:nilnil // nil says that the function does not fit
			}
			name := symbol{path: out.nodes[key].path, at: out.nodes[key].from.Selection}
			whole, known := t.symbol(name.path, name.at)
			last := out.depth[key] == farthest
			if !known || !t.fixed(whole) || constructor(whole.name) || whole.inner {
				if last {
					continue
				}
				return nil, nil //nolint:nilnil // nil says that the function does not fit
			}
			found, err := t.incoming(ctx, out.nodes[key].from)
			if err != nil {
				return nil, err
			}
			if !found.sure && !last {
				return nil, nil //nolint:nilnil // nil says that the function does not fit
			}
			near = found.by
		}
		for _, c := range near {
			if c.name == "" {
				continue
			}
			from := c.key()
			out.up[key] = append(out.up[key], from)
			if _, seen := out.depth[from]; !seen {
				out.order, out.depth[from] = append(out.order, from), out.depth[key]+1
			}
			if before, twice := out.nodes[from]; twice {
				c.lines = append(slices.Clone(before.lines), c.lines...)
				slices.Sort(c.lines)
				c.lines = slices.Compact(c.lines)
			}
			out.nodes[from] = c
		}
	}
	return out, nil
}

func (w *web) routes(from string, seen []string, to string, most int) [][]string {
	if from == to {
		return [][]string{append(slices.Clone(seen), to)}
	}
	if slices.Contains(seen, from) {
		return nil
	}
	var out [][]string
	for _, up := range w.up[from] {
		if out = append(out, w.routes(up, append(slices.Clone(seen), from), to, most)...); len(out) >= most {
			break
		}
	}
	return out
}

func (t *tracer) path(ctx context.Context, s symbol) (*Trace, error) {
	found, err := t.closure(ctx, s)
	if err != nil || found == nil {
		return nil, err
	}
	var best []string
	for _, key := range found.order[1:] {
		if t.tests.MatchString(found.nodes[key].path) || found.depth[key] != farthest {
			continue
		}
		if ways := found.routes(found.start, nil, key, 2); len(ways) == 1 && len(ways[0]) > len(best) {
			best = ways[0]
		}
	}
	if best == nil {
		return nil, nil //nolint:nilnil // nil says that the function does not fit
	}
	out := &Trace{}
	files, names := map[string]bool{}, map[string]bool{}
	for i, key := range best {
		path, at := s.path, s.at
		if i > 0 {
			path, at = found.nodes[key].path, found.nodes[key].from.Selection
		}
		f, ok := t.function(path, at)
		if !ok || names[f.Name] {
			return nil, nil //nolint:nilnil // nil says that the function does not fit
		}
		files[path], names[f.Name] = true, true
		out.Need = append([]Function{f}, out.Need...)
	}
	if len(files) < 2 {
		return nil, nil //nolint:nilnil // nil says that the function does not fit
	}
	for i := range out.Need[1:] {
		also, err := t.renamed(out.Need[i].File, out.Need[i+1].Name)
		if err != nil {
			return nil, err
		}
		out.Need[i+1].Also = also
	}
	out.Target = out.Need[len(out.Need)-1]
	for _, key := range found.order[1:] {
		if c := found.nodes[key]; !slices.Contains(best, key) {
			if f, ok := t.function(c.path, c.from.Selection); ok {
				out.Free = append(out.Free, f)
			}
		}
	}
	return out, nil
}

func (t *tracer) renamed(path, name string) (string, error) {
	lines, err := t.lines(path)
	if err != nil {
		return "", err
	}
	for _, line := range lines {
		if found := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + ` as (\w+)`).FindStringSubmatch(line); found != nil {
			return found[1], nil
		}
	}
	return "", nil
}

func (t *tracer) symbol(path string, at span) (symbol, bool) {
	for _, s := range t.in[path] {
		if s.at.Start == at.Start {
			return s, true
		}
	}
	return symbol{}, false
}

func (t *tracer) function(path string, at span) (Function, bool) {
	s, ok := t.symbol(path, at)
	if !ok || !identifier.MatchString(s.name) {
		return Function{}, false
	}
	return Function{Name: s.name, Owner: s.owner, File: path, From: s.whole.Start.Line + 1, To: s.whole.End.Line + 1, Plain: t.bares[s.name] > 1 || word(s.name)}, true
}

func word(name string) bool {
	return !strings.Contains(strings.Trim(name, "_"), "_") && strings.ToLower(name[1:]) == name[1:]
}
