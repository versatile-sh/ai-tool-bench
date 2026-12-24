package questions

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
)

const (
	fewestCallers, mostCallers   = 2, 10
	fewestReached, mostReached   = 3, 20
	shortest                     = 3
	where, callersOf, breaksWhen = "where is it defined", "who calls it", "what breaks when it changes"
)

// Place is one right answer: any of the lines is right, and the name is empty when the place is not inside a function with a name.
type Place struct {
	File  string
	Lines []int
	Name  string
}

// Question is one item of the case; Neutral has the definitions of the functions that belong to the answer, which are neither right nor wrong.
type Question struct {
	ID, Group, Repository, Text, Lookup string
	Search                              []string
	Answers                             []Place
	Neutral                             []Place
}

func (q *Question) spots() []string {
	var out []string
	for _, a := range q.Answers {
		for _, line := range a.Lines {
			out = append(out, fmt.Sprintf("%s:%d", a.File, line))
		}
	}
	return out
}

type slot struct {
	id, group string
	fits      func(ctx context.Context, s symbol) (*Question, error)
}

type asker struct {
	*project
	files []string
	in    map[string][]symbol
	names map[string]int
	bares map[string]int
}

// Ask prepares one repository, starts its language server and returns six questions with their right answers.
func Ask(ctx context.Context, plan Plan, r Repository, cache string, log io.Writer) ([]Question, error) {
	return with(ctx, plan, r, cache, log, func(a *asker) ([]Question, error) { return a.choose(ctx) })
}

func with[T any](ctx context.Context, plan Plan, r Repository, cache string, log io.Writer, draw func(*asker) ([]T, error)) ([]T, error) {
	language := plan.Languages[r.Language]
	patterns, err := language.sorter()
	if err != nil {
		return nil, err
	}
	folder, shared := filepath.Join(cache, r.Name), filepath.Join(cache, "tools-"+r.Language)
	if err := prepare(ctx, language, r, folder, shared); err != nil {
		return nil, err
	}
	files, err := tracked(ctx, folder, patterns)
	if err != nil {
		return nil, err
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	running, err := started(ctx, language, folder, shared, log)
	if err != nil {
		return nil, err
	}
	p := &project{Repository: r, Language: language, sorter: patterns, server: running, folder: folder, log: log, texts: map[string][]string{}, known: map[string]called{}}
	if err := p.begin(ctx, files); err != nil {
		return nil, fmt.Errorf("%s: %w", r.Name, err)
	}
	out, err := draw(&asker{project: p, files: files})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", r.Name, err)
	}
	return out, nil
}

func prepare(ctx context.Context, l Language, r Repository, folder, shared string) error {
	ready := folder + ".ready"
	if _, err := os.Stat(ready); err == nil {
		return nil
	}
	source, err := inputs.Fetch(ctx, r.Name, r.source)
	if err != nil {
		return err
	}
	if err := errors.Join(os.RemoveAll(folder), os.MkdirAll(shared, 0o755)); err != nil {
		return err
	}
	if text, err := exec.CommandContext(ctx, "cp", "-a", source, folder).CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, text)
	}
	if err := install(ctx, l, r, folder, shared); err != nil {
		return err
	}
	return os.WriteFile(ready, nil, 0o600)
}

func tracked(ctx context.Context, folder string, by sorter) ([]string, error) {
	raw, err := exec.CommandContext(ctx, "git", "-C", folder, "ls-files", "-z").Output()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, path := range strings.Split(strings.TrimRight(string(raw), "\x00"), "\x00") {
		if by.files.MatchString(path) && !by.skip.MatchString(path) && plainPath.MatchString(path) {
			out = append(out, path)
		}
	}
	return out, nil
}

func (a *asker) choose(ctx context.Context) ([]Question, error) {
	if err := a.index(ctx); err != nil {
		return nil, err
	}
	var order []string
	for _, path := range a.files {
		if !a.tests.MatchString(path) {
			order = append(order, path)
		}
	}
	slices.SortFunc(order, func(x, y string) int { return cmp.Compare(lot(a.Name, x), lot(a.Name, y)) })
	taken := map[string]bool{}
	var out []Question
	for _, slot := range []slot{
		{"where-type", where, a.typeDefined}, {"where-function", where, a.functionDefined},
		{"callers-1", callersOf, a.called}, {"callers-2", callersOf, a.called},
		{"breaks-1", breaksWhen, a.reached}, {"breaks-2", breaksWhen, a.reached},
	} {
		q, file, err := a.first(ctx, order, taken, slot)
		if err != nil {
			return nil, err
		}
		taken[file] = true
		for _, spot := range q.spots() {
			taken[spot] = true
		}
		q.ID, q.Group, q.Repository = a.Name+"-"+slot.id, slot.group, a.Name
		out = append(out, *q)
	}
	return out, nil
}

func (a *asker) index(ctx context.Context) error {
	a.in, a.names, a.bares = map[string][]symbol{}, map[string]int{}, map[string]int{}
	for i, path := range a.files {
		found, err := a.symbols(ctx, path)
		if refused := refusal(""); errors.As(err, &refused) {
			fmt.Fprintf(a.log, "%s: skipped %s: %s\n", a.Name, path, refused)
			continue
		} else if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		for _, s := range found {
			a.names[s.full(".")]++
			a.bares[s.name]++
		}
		slices.SortFunc(found, func(x, y symbol) int { return cmp.Compare(a.draw(x), a.draw(y)) })
		a.in[path] = found
		if i%200 == 199 {
			fmt.Fprintf(a.log, "%s: read %d of %d files\n", a.Name, i+1, len(a.files))
		}
	}
	fmt.Fprintf(a.log, "%s: %d files, %d names\n", a.Name, len(a.files), len(a.names))
	if len(a.names) == 0 {
		return errors.New("the language server knows no name in these files")
	}
	return nil
}

func (a *asker) draw(s symbol) string {
	return lot(a.Name, s.path, s.full("."), fmt.Sprint(s.at.Start.Line))
}

func (a *asker) first(ctx context.Context, order []string, taken map[string]bool, want slot) (*Question, string, error) {
	for _, path := range order {
		if taken[path] {
			continue
		}
		for _, s := range a.in[path] {
			if s.inner || !askable(s) {
				continue
			}
			q, err := want.fits(ctx, s)
			if err != nil {
				return nil, "", fmt.Errorf("%s in %s: %w", s.full("."), path, err)
			}
			if q != nil && !slices.ContainsFunc(q.spots(), func(spot string) bool { return taken[spot] }) {
				return q, path, nil
			}
		}
	}
	return nil, "", fmt.Errorf("no symbol fits the question %s", want.id)
}

func constructor(name string) bool {
	return slices.Contains([]string{"new", "constructor", "__init__", "__new__"}, name)
}

func askable(s symbol) bool {
	return len(s.name) >= shortest && identifier.MatchString(s.name) && (s.owner == "" || identifier.MatchString(s.owner)) && !constructor(s.name) && s.name != "main" && s.name != "init"
}

func (a *asker) typeDefined(_ context.Context, s symbol) (*Question, error) {
	if !slices.Contains([]int{classKind, interfaceKind, structKind, enumKind}, s.kind) || a.bares[s.name] != 1 {
		return nil, nil //nolint:nilnil // nil says that the symbol does not fit
	}
	return a.defined(s)
}

func (a *asker) functionDefined(_ context.Context, s symbol) (*Question, error) {
	alone := a.bares[s.name] == 1
	if s.owner != "" {
		alone = a.names[s.full(".")] == 1
	}
	if s.kind != functionKind && s.kind != methodKind || !alone {
		return nil, nil //nolint:nilnil // nil says that the symbol does not fit
	}
	return a.defined(s)
}

func (a *asker) defined(s symbol) (*Question, error) {
	lines, err := a.definition(s)
	if err != nil {
		return nil, err
	}
	return &Question{
		Text: "Where is " + s.full(a.Joined) + " defined?", Lookup: "def '" + s.full(".") + "'", Search: []string{s.name},
		Answers: []Place{{File: s.path, Lines: lines}},
	}, nil
}

func (a *asker) direct(ctx context.Context, s symbol) ([]caller, error) {
	if s.kind != functionKind && s.kind != methodKind || a.inFile(s) != 1 {
		return nil, nil
	}
	found, err := a.callers(ctx, s)
	if err != nil || !found.sure {
		return nil, err
	}
	return found.by, nil
}

func (a *asker) inFile(s symbol) int {
	same := 0
	for _, other := range a.in[s.path] {
		if other.full(".") == s.full(".") {
			same++
		}
	}
	return same
}

func (a *asker) called(ctx context.Context, s symbol) (*Question, error) {
	found, err := a.direct(ctx, s)
	if err != nil || len(found) < fewestCallers || len(found) > mostCallers {
		return nil, err
	}
	neutral, err := a.definitions(s, found)
	if err != nil {
		return nil, err
	}
	return &Question{
		Neutral: neutral,
		Text:    "Which functions call " + s.full(a.Joined) + ", defined in " + s.path + "?",
		Lookup:  "callers '" + s.path + ":" + s.full(".") + "'", Search: []string{s.name}, Answers: places(found),
	}, nil
}

func (a *asker) reached(ctx context.Context, s symbol) (*Question, error) {
	near, err := a.direct(ctx, s)
	if err != nil || len(near) == 0 || len(near) > mostReached {
		return nil, err
	}
	all, search := map[string]caller{}, []string{s.name}
	for _, c := range near {
		all[c.key()] = c
	}
	for _, c := range near {
		if constructor(c.name) {
			return nil, nil //nolint:nilnil // nil says that the symbol does not fit
		} else if c.name == "" {
			continue
		}
		if !slices.Contains(search, c.name) {
			search = append(search, c.name)
		}
		far, err := a.incoming(ctx, c.from)
		if err != nil || !far.sure {
			return nil, err
		}
		for _, second := range far.by {
			if start, own := a.inside(second.from.URI); own && start == s.path && second.from.Selection == s.at {
				continue
			}
			if before, twice := all[second.key()]; twice {
				second.lines = append(second.lines, before.lines...)
			}
			all[second.key()] = second
		}
	}
	if len(all) < fewestReached || len(all) > mostReached || len(all) == len(near) {
		return nil, nil //nolint:nilnil // nil says that the symbol does not fit
	}
	order := inOrder(all)
	neutral, err := a.definitions(s, order)
	if err != nil {
		return nil, err
	}
	return &Question{
		Neutral: neutral,
		Text:    "What breaks when " + s.full(a.Joined) + ", defined in " + s.path + ", changes?",
		Lookup:  "callers '" + s.path + ":" + s.full(".") + "' --depth 2", Search: search, Answers: places(order),
	}, nil
}

func (a *asker) definitions(s symbol, callers []caller) ([]Place, error) {
	all := []symbol{s}
	for _, c := range callers {
		if c.name != "" {
			all = append(all, symbol{path: c.path, whole: c.from.Range, at: c.from.Selection})
		}
	}
	out := make([]Place, len(all))
	for i, one := range all {
		lines, err := a.definition(one)
		if err != nil {
			return nil, err
		}
		out[i] = Place{File: one.path, Lines: lines}
	}
	return out, nil
}

func places(callers []caller) []Place {
	out := make([]Place, len(callers))
	for i, c := range callers {
		out[i] = Place{File: c.path, Lines: c.lines, Name: c.name}
	}
	return out
}
