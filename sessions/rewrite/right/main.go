// Command right finds the places of the Go jobs with Go's own parser, so that no tool under test decides what is right.
package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type place struct {
	File string   `json:"file"`
	At   int      `json:"at"`
	Old  string   `json:"old"`
	New  []string `json:"new"`
	Free bool     `json:"free,omitempty"`
}

type source struct {
	name  string
	text  string
	files *token.FileSet
}

func (s source) at(pos token.Pos) int { return s.files.Position(pos).Offset }

func (s source) cut(node ast.Node) string {
	return s.text[s.at(node.Pos()):s.at(node.End())]
}

func (s source) list(args []ast.Expr, order ...int) string {
	parts := []string{}
	for _, i := range order {
		parts = append(parts, s.cut(args[i]))
	}
	return strings.Join(parts, ", ")
}

type finder func(s source, node ast.Node) (from ast.Node, text string, free bool)

var jobs = map[string]finder{
	"any":         emptyInterface,
	"replace-all": replaceAll,
	"all-replace-all": func(s source, node ast.Node) (from ast.Node, text string, free bool) {
		from, text, _ = replaceAll(s, node)
		return from, text, false
	},
	"ioutil":         ioutil,
	"ioutil-imports": ioutilImports,
	"test-first":     moved("DoTestCase", 2, 0, 1),
	"insert-route":   moved("InsertRoute", 1, 0, 2),
	"expected-first": moved("expectParseErrorTS", 0, 2, 1),
	"new-request":    moved("newRequest", 1, 0),
}

func emptyInterface(_ source, node ast.Node) (from ast.Node, text string, free bool) {
	if kind, ok := node.(*ast.InterfaceType); ok && len(kind.Methods.List) == 0 {
		return kind, "any", false
	}
	return nil, "", false
}

func inStrings(s source, node ast.Node, list func(place) error) error {
	text, ok := node.(*ast.BasicLit)
	if !ok || text.Kind != token.STRING {
		return nil
	}
	return inText(s.name, text.Value, s.at(text.Pos()), list)
}

func inText(name, text string, at int, list func(place) error) error {
	const old = "interface{}"
	for from := 0; ; from += len(old) {
		next := strings.Index(text[from:], old)
		if next < 0 {
			return nil
		}
		from += next
		if err := list(place{File: name, At: at + from, Old: old, New: []string{"any"}, Free: true}); err != nil {
			return err
		}
	}
}

func replaceAll(s source, node ast.Node) (from ast.Node, text string, free bool) {
	call, ok := node.(*ast.CallExpr)
	if !ok || len(call.Args) != 4 || s.cut(call.Args[3]) != "-1" {
		return nil, "", false
	}
	fun := s.cut(call.Fun)
	if fun != "strings.Replace" && fun != "bytes.Replace" {
		return nil, "", false
	}
	return call, fun + "All(" + s.list(call.Args, 0, 1, 2) + ")", fun == "bytes.Replace"
}

func ioutil(s source, node ast.Node) (from ast.Node, text string, free bool) {
	if use, ok := node.(*ast.SelectorExpr); ok && s.cut(use.X) == "ioutil" {
		return use, "io." + use.Sel.Name, false
	}
	return nil, "", false
}

type span struct{ from, to token.Pos }

func (s span) Pos() token.Pos { return s.from }

func (s span) End() token.Pos { return s.to }

func ioutilImports(s source, node ast.Node) (from ast.Node, text string, free bool) {
	line, ok := node.(*ast.ImportSpec)
	if !ok || line.Path.Value != `"io/ioutil"` {
		return nil, "", false
	}
	if strings.Contains(s.text, "\n\t\"io\"\n") {
		return span{line.Pos(), line.End() + token.Pos(len("\n\t"))}, "", false
	}
	return line, `"io"`, false
}

func moved(name string, order ...int) finder {
	return func(s source, node ast.Node) (from ast.Node, text string, free bool) {
		switch at := node.(type) {
		case *ast.CallExpr:
			fun := s.cut(at.Fun)
			if len(at.Args) >= len(order) && (fun == name || strings.HasSuffix(fun, "."+name)) {
				spread := ""
				if at.Ellipsis.IsValid() {
					spread = "..."
				}
				return at, fun + "(" + s.list(at.Args, whole(order, len(at.Args))...) + spread + ")", false
			}
		case *ast.FuncDecl:
			if at.Name.Name == name && at.Type.Params.NumFields() >= len(order) {
				return at.Type.Params, "(" + s.parameters(at.Type.Params, order) + ")", false
			}
		}
		return nil, "", false
	}
}

func whole(order []int, size int) []int {
	out := slices.Clone(order)
	for i := len(order); i < size; i++ {
		out = append(out, i)
	}
	return out
}

const orShorter = "\x00"

func (s source) parameters(list *ast.FieldList, order []int) string {
	names, kinds := []string{}, []string{}
	for _, field := range list.List {
		for _, one := range field.Names {
			names, kinds = append(names, one.Name), append(kinds, s.cut(field.Type))
		}
	}
	order = whole(order, len(names))
	long, short := []string{}, []string{}
	for at, i := range order {
		long = append(long, names[i]+" "+kinds[i])
		if at+1 < len(order) && kinds[order[at+1]] == kinds[i] {
			short = append(short, names[i])
		} else {
			short = append(short, names[i]+" "+kinds[i])
		}
	}
	if slices.Equal(long, short) {
		return strings.Join(long, ", ")
	}
	return strings.Join(long, ", ") + orShorter + strings.Join(short, ", ")
}

func main() {
	root := os.Args[2]
	if name, order, ok := strings.Cut(os.Args[1], ":"); ok {
		places := []int{}
		if err := json.Unmarshal([]byte("["+order+"]"), &places); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		jobs[os.Args[1]] = moved(name, places...)
	}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil || entry.IsDir():
			return err
		case strings.HasSuffix(path, ".go"):
			return places(os.Args[1], root, path)
		case os.Args[1] == "any" && strings.HasSuffix(path, ".md"):
			return inPage(root, path)
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func inPage(root, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	out := json.NewEncoder(os.Stdout)
	return inText(strings.TrimPrefix(path, root+"/"), string(raw), 0, func(p place) error { return out.Encode(p) })
}

func places(job, root, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s := source{name: strings.TrimPrefix(path, root+"/"), text: string(raw), files: token.NewFileSet()}
	tree, err := parser.ParseFile(s.files, path, raw, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	out := json.NewEncoder(os.Stdout)
	out.SetEscapeHTML(false)
	inside := func(ast.Node) bool { return true }
	inside = func(node ast.Node) bool {
		if err != nil || node == nil {
			return false
		}
		from, text, free := jobs[job](s, node)
		if from == nil {
			if job == "any" {
				err = inStrings(s, node, func(p place) error { return out.Encode(p) })
			}
			return true
		}
		err = out.Encode(place{File: s.name, At: s.at(from.Pos()), Old: s.cut(from), New: spellings(text), Free: free})
		if fun, ok := node.(*ast.FuncDecl); ok && fun.Body != nil {
			ast.Inspect(fun.Body, inside)
		}
		return false
	}
	ast.Inspect(tree, inside)
	return err
}

func spellings(text string) []string {
	if long, short, both := strings.Cut(text, orShorter); both {
		return []string{long + ")", "(" + short}
	}
	return []string{text}
}
