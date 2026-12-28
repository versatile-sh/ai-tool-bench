package questions

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	classKind     = 5
	methodKind    = 6
	enumKind      = 10
	interfaceKind = 11
	functionKind  = 12
	variableKind  = 13
	constantKind  = 14
	structKind    = 23
)

var (
	identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	receiver   = regexp.MustCompile(`^\(\*?([A-Za-z_]\w*)(?:\[.*\])?\)\.(\w+)$`)
	implements = regexp.MustCompile(`^impl(?:<.*?>)? (?:.* for )?(.+)$`)
	typeName   = regexp.MustCompile(`^&?(?:'\w+ )?(?:mut )?(?:dyn )?(?:\w+::)*(\w+)`)
	plainPath  = regexp.MustCompile(`^[\w./@+-]+$`)
	arrow      = regexp.MustCompile(`^[^=]*=\s*(?:async\s+)?(?:function\b|\([^()]*\)[^=]*=>|\w+\s*=>)`)
	plainCall  = regexp.MustCompile(`^\s*(?:::)?(?:<[^()]*>|\[[^()]*\])?\s*\(`)
)

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type span struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type place struct {
	URI   string `json:"uri"`
	Range span   `json:"range"`
}

type outline struct {
	Name      string    `json:"name"`
	Kind      int       `json:"kind"`
	Range     span      `json:"range"`
	Selection span      `json:"selectionRange"`
	Children  []outline `json:"children"`
}

type node struct {
	Name      string          `json:"name"`
	Kind      int             `json:"kind"`
	URI       string          `json:"uri"`
	Range     span            `json:"range"`
	Selection span            `json:"selectionRange"`
	Data      json.RawMessage `json:"data,omitempty"`
}

type symbol struct {
	path, owner, name string
	kind              int
	whole, at         span
	inner             bool
}

func (s symbol) full(joined string) string {
	if s.owner == "" {
		return s.name
	}
	return s.owner + joined + s.name
}

type caller struct {
	path, name string
	lines      []int
	from       node
}

func (c caller) key() string {
	return fmt.Sprintf("%s:%d:%d", c.path, c.from.Selection.Start.Line, c.from.Selection.Start.Character)
}

type project struct {
	Repository
	Language
	sorter
	*server
	folder string
	log    io.Writer
	texts  map[string][]string
	known  map[string]called
}

type called struct {
	by   []caller
	sure bool
}

func address(path string) string {
	return (&url.URL{Scheme: "file", Path: work + "/" + path}).String()
}

func (p *project) inside(uri string) (string, bool) {
	parsed, err := url.Parse(uri)
	if err != nil {
		return "", false
	}
	return strings.CutPrefix(parsed.Path, work+"/")
}

func (p *project) lines(path string) ([]string, error) {
	if lines, known := p.texts[path]; known {
		return lines, nil
	}
	raw, err := os.ReadFile(filepath.Join(p.folder, path))
	if err != nil {
		return nil, err
	}
	p.texts[path] = strings.Split(string(raw), "\n")
	return p.texts[path], nil
}

func (p *project) begin(ctx context.Context, files []string) error {
	capabilities := map[string]any{
		"textDocument": map[string]any{
			"documentSymbol": map[string]any{"hierarchicalDocumentSymbolSupport": true},
			"callHierarchy":  map[string]any{},
		},
		"workspace":    map[string]any{"configuration": true, "workspaceFolders": true},
		"window":       map[string]any{"workDoneProgress": true},
		"experimental": map[string]any{"serverStatusNotification": true},
	}
	root := "file://" + work
	if err := p.ask(ctx, "initialize", map[string]any{
		"processId": nil, "rootUri": root, "capabilities": capabilities, "initializationOptions": p.Settings,
		"workspaceFolders": []map[string]string{{"uri": root, "name": p.Name}},
	}, nil); err != nil {
		return err
	}
	if err := p.tell("initialized", struct{}{}); err != nil {
		return err
	}
	if p.Ready != "" {
		select {
		case <-p.calm:
		case <-p.ended:
			return fmt.Errorf("the language server ended: %w", p.failure)
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if !p.Open {
		return nil
	}
	for i, file := range files {
		lines, err := p.lines(file)
		if err != nil {
			return err
		}
		if err := p.tell("textDocument/didOpen", map[string]any{"textDocument": map[string]any{
			"uri": address(file), "languageId": p.Language.ID, "version": 1, "text": strings.Join(lines, "\n"),
		}}); err != nil {
			return err
		}
		if i%100 == 99 {
			fmt.Fprintf(p.log, "%s: opened %d of %d files\n", p.Name, i+1, len(files))
		}
	}
	return nil
}

func (p *project) symbols(ctx context.Context, path string) ([]symbol, error) {
	var top []outline
	if err := p.ask(ctx, "textDocument/documentSymbol", map[string]any{"textDocument": map[string]string{"uri": address(path)}}, &top); err != nil {
		return nil, err
	}
	var out []symbol
	var walk func(list []outline, owner string, inner bool)
	walk = func(list []outline, owner string, inner bool) {
		for _, o := range list {
			s := symbol{path: path, owner: owner, name: o.Name, kind: o.Kind, whole: o.Range, at: o.Selection, inner: inner}
			if parts := receiver.FindStringSubmatch(o.Name); parts != nil {
				s.owner, s.name = parts[1], parts[2]
			}
			out = append(out, s)
			below, hidden := owner, inner
			switch owner := implementer(o.Name); {
			case owner != "":
				below = owner
			case slices.Contains([]int{classKind, interfaceKind, structKind, enumKind}, o.Kind):
				below = o.Name
			case o.Kind == functionKind || o.Kind == methodKind:
				hidden = true
			case strings.HasPrefix(strings.ToLower(o.Name), "test"):
				hidden = true
			}
			walk(o.Children, below, hidden)
		}
	}
	walk(top, "", false)
	return out, nil
}

func implementer(head string) string {
	parts := implements.FindStringSubmatch(strings.ReplaceAll(head, "->", ""))
	if parts == nil {
		return ""
	}
	if name := typeName.FindStringSubmatch(parts[1]); name != nil {
		return name[1]
	}
	return parts[1]
}

func (p *project) callers(ctx context.Context, s symbol) (called, error) {
	var found []node
	err := p.ask(ctx, "textDocument/prepareCallHierarchy", map[string]any{
		"textDocument": map[string]string{"uri": address(s.path)}, "position": s.at.Start,
	}, &found)
	if refused := refusal(""); errors.As(err, &refused) {
		fmt.Fprintf(p.log, "%s: skipped %s in %s: %s\n", p.Name, s.full("."), s.path, refused)
		return called{}, nil
	}
	if err != nil || len(found) != 1 {
		return called{}, err
	}
	return p.incoming(ctx, found[0])
}

func (p *project) incoming(ctx context.Context, target node) (called, error) {
	key := fmt.Sprintf("%s:%v", target.URI, target.Selection)
	if known, asked := p.known[key]; asked {
		return known, nil
	}
	var calls []struct {
		From   node   `json:"from"`
		Ranges []span `json:"fromRanges"`
	}
	if err := p.ask(ctx, "callHierarchy/incomingCalls", map[string]any{"item": target}, &calls); err != nil {
		return called{}, err
	}
	if len(calls) > mostReached+1 {
		return called{}, nil
	}
	merged, met := map[string]caller{}, map[place]bool{}
	add := func(from node, ranges []span) (bool, error) {
		path, own := p.inside(from.URI)
		if !own || !plainPath.MatchString(path) {
			return false, nil
		}
		c := caller{path: path, name: bare(from.Name), from: from}
		if from.Kind != functionKind && from.Kind != methodKind {
			c.name = ""
		}
		c.lines = merged[c.key()].lines
		for _, r := range ranges {
			met[place{from.URI, r}] = true
			certain, err := p.certain(ctx, from.URI, path, r, target)
			if err != nil || !certain {
				return false, err
			}
			at, err := p.chain(path, r.Start.Line)
			if err != nil {
				return false, err
			}
			c.lines = append(c.lines, at...)
		}
		if len(c.lines) > 0 {
			merged[c.key()] = c
		}
		return true, nil
	}
	for _, call := range calls {
		if call.From.URI == target.URI && call.From.Selection == target.Selection {
			continue
		}
		if sure, err := add(call.From, call.Ranges); err != nil || !sure {
			return called{}, err
		}
	}
	others, err := p.others(ctx, target)
	if err != nil {
		return called{}, err
	}
	for _, other := range others {
		if met[other] {
			continue
		}
		from, err := p.around(ctx, other)
		if err != nil {
			return called{}, err
		}
		if from.URI == target.URI && from.Selection == target.Selection {
			continue
		}
		if sure, err := add(from, []span{other.Range}); err != nil || !sure {
			return called{}, err
		}
	}
	p.known[key] = called{by: inOrder(merged), sure: true}
	return p.known[key], nil
}

func (p *project) others(ctx context.Context, target node) ([]place, error) {
	var found []place
	if err := p.ask(ctx, "textDocument/references", map[string]any{
		"textDocument": map[string]string{"uri": target.URI}, "position": target.Selection.Start, "context": map[string]bool{"includeDeclaration": false},
	}, &found); err != nil {
		return nil, err
	}
	var out []place
	for _, one := range found {
		path, own := p.inside(one.URI)
		if !own {
			continue
		}
		if called, err := p.calling(path, one.Range); err != nil {
			return nil, err
		} else if called {
			out = append(out, one)
		}
	}
	return out, nil
}

func (p *project) around(ctx context.Context, at place) (node, error) {
	out := node{URI: at.URI}
	path, _ := p.inside(at.URI)
	found, err := p.symbols(ctx, path)
	if err != nil {
		return out, err
	}
	lines, err := p.lines(path)
	if err != nil {
		return out, err
	}
	var inner symbol
	for _, s := range found {
		function := s.kind == functionKind || s.kind == methodKind ||
			(s.kind == constantKind || s.kind == variableKind) && arrow.MatchString(lines[s.at.End.Line][s.at.End.Character:])
		if function && identifier.MatchString(s.name) && s.whole.holds(at.Range.Start) && (inner.name == "" || inner.whole.holds(s.whole.Start)) {
			inner = s
		}
	}
	if inner.name == "" {
		return out, nil
	}
	var items []node
	if err := p.ask(ctx, "textDocument/prepareCallHierarchy", map[string]any{
		"textDocument": map[string]string{"uri": at.URI}, "position": inner.at.Start,
	}, &items); err != nil || len(items) != 1 {
		return out, err
	}
	return items[0], nil
}

func (s span) holds(at position) bool {
	after := at.Line > s.Start.Line || at.Line == s.Start.Line && at.Character >= s.Start.Character
	before := at.Line < s.End.Line || at.Line == s.End.Line && at.Character <= s.End.Character
	return after && before
}

func (p *project) calling(path string, at span) (bool, error) {
	lines, err := p.lines(path)
	if err != nil {
		return false, err
	}
	return at.End.Line < len(lines) && at.End.Character <= len(lines[at.End.Line]) && plainCall.MatchString(lines[at.End.Line][at.End.Character:]), nil
}

func (p *project) certain(ctx context.Context, uri, path string, at span, target node) (bool, error) {
	if plain, err := p.calling(path, at); err != nil || !plain {
		return false, err
	}
	var found json.RawMessage
	if err := p.ask(ctx, "textDocument/definition", map[string]any{"textDocument": map[string]string{"uri": uri}, "position": at.Start}, &found); err != nil {
		return false, err
	}
	var places []struct {
		URI       string `json:"uri"`
		Range     span   `json:"range"`
		TargetURI string `json:"targetUri"`
		Target    span   `json:"targetSelectionRange"`
	}
	if len(found) > 0 && found[0] == '{' {
		found = slices.Concat([]byte("["), found, []byte("]"))
	}
	if err := json.Unmarshal(found, &places); err != nil {
		return false, err
	}
	if len(places) != 1 {
		return false, nil
	}
	one := places[0]
	return cmp.Or(one.URI, one.TargetURI) == target.URI && max(one.Range.Start.Line, one.Target.Start.Line) == target.Selection.Start.Line, nil
}

func inOrder(callers map[string]caller) []caller {
	out := make([]caller, 0, len(callers))
	for _, c := range callers {
		slices.Sort(c.lines)
		c.lines = slices.Compact(c.lines)
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b caller) int {
		return cmp.Or(cmp.Compare(a.path, b.path), cmp.Compare(a.lines[0], b.lines[0]), cmp.Compare(a.key(), b.key()))
	})
	return out
}

func bare(name string) string {
	if parts := receiver.FindStringSubmatch(name); parts != nil {
		return parts[2]
	}
	name = name[strings.LastIndex(name, ".")+1:]
	if !identifier.MatchString(name) {
		return ""
	}
	return name
}

func (p *project) chain(path string, line int) ([]int, error) {
	lines, err := p.lines(path)
	if err != nil {
		return nil, err
	}
	if line >= len(lines) {
		return nil, fmt.Errorf("%s has no line %d", path, line+1)
	}
	out := []int{line + 1}
	for line > 0 && (strings.HasPrefix(strings.TrimSpace(lines[line]), ".") || strings.HasPrefix(strings.TrimSpace(lines[line]), "?.")) {
		line--
		out = append(out, line+1)
	}
	return out, nil
}

func (p *project) definition(s symbol) ([]int, error) {
	lines, err := p.lines(s.path)
	if err != nil {
		return nil, err
	}
	name := s.at.Start.Line
	first := min(s.whole.Start.Line, name)
	for first < name && comment(strings.TrimSpace(lines[first])) {
		first++
	}
	out := make([]int, 0, name-first+1)
	for line := first; line <= name; line++ {
		out = append(out, line+1)
	}
	return out, nil
}

func comment(line string) bool {
	if line == "" || strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "#[") {
		return true
	}
	return slices.ContainsFunc([]string{"//", "/*", "*"}, func(mark string) bool { return strings.HasPrefix(line, mark) })
}
