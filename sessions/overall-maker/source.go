package main

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	word   = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
	hidden = regexp.MustCompile(`(^|/)(vendor|third_party|node_modules|testdata)/`)
)

type use struct {
	in   string
	test bool
}

type function struct {
	declared, other int
	inTest          bool
	calls           []use
}

type literal struct{ name, value string }

type source struct {
	name, dir string
	files     []string
	texts     map[string]string
	functions map[string]*function
	literals  map[string][]literal
	words     map[string]map[string]int
}

func (s *source) git(args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", s.dir}, args...)...).Output() //nolint:noctx // it reads one local folder
	return strings.TrimRight(string(out), "\n"), err
}

func (s *source) first(names []string) []string {
	return firstBy(s.name, names)
}

func open(ctx context.Context, dir, name string) (*source, error) {
	s := &source{name: name, dir: dir, texts: map[string]string{}, functions: map[string]*function{}, literals: map[string][]literal{}, words: map[string]map[string]int{}}
	staged, err := s.git("ls-files", "--stage")
	if err != nil {
		return nil, err
	}
	code := 0
	for line := range strings.SplitSeq(staged, "\n") {
		mode, file, _ := strings.Cut(line, "\t")
		if err := refused(file, strings.HasPrefix(mode, "160000 "), strings.HasPrefix(mode, aLink)); err != nil {
			return nil, err
		}
		s.files = append(s.files, file)
		if strings.HasSuffix(file, ".go") && !hidden.MatchString(file) {
			code++
		}
	}
	if code < fewest {
		return nil, fmt.Errorf("%d files of Go", code)
	}
	return s, s.read(ctx)
}

func (s *source) read(ctx context.Context) error {
	for _, file := range s.files {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		text, err := readFile(filepath.Join(s.dir, file))
		if err != nil {
			return err
		}
		if text == "" {
			continue
		}
		s.texts[file] = text
		for _, one := range word.FindAllString(text, -1) {
			if s.words[one] == nil {
				s.words[one] = map[string]int{}
			}
			s.words[one][file]++
		}
		if strings.HasSuffix(file, ".go") {
			s.parse(file, text)
		}
	}
	return nil
}

func (s *source) function(name string) *function {
	if s.functions[name] == nil {
		s.functions[name] = &function{}
	}
	return s.functions[name]
}

func (s *source) parse(file, text string) {
	tree, err := parser.ParseFile(token.NewFileSet(), file, text, parser.SkipObjectResolution)
	if err != nil {
		return
	}
	test := strings.HasSuffix(file, "_test.go") || hidden.MatchString(file)
	for _, d := range tree.Decls {
		in := ""
		if f, ok := d.(*ast.FuncDecl); ok {
			in = f.Name.Name
			s.function(in).declared++
			s.function(in).inTest = test
		}
		s.constants(file, d)
		s.uses(d, use{in, test})
	}
}

func (s *source) uses(d ast.Decl, where use) {
	called := map[*ast.Ident]bool{}
	ast.Inspect(d, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			switch f := n.Fun.(type) {
			case *ast.Ident:
				called[f] = true
			case *ast.SelectorExpr:
				called[f.Sel] = true
			}
		case *ast.FuncDecl:
			called[n.Name] = false
		case *ast.Ident:
			call, known := called[n]
			switch f := s.function(n.Name); {
			case call && where.in != "":
				f.calls = append(f.calls, where)
			case !known || call:
				f.other++
			}
		}
		return true
	})
}

func (s *source) constants(file string, d ast.Decl) {
	group, ok := d.(*ast.GenDecl)
	if !ok || group.Tok != token.CONST {
		return
	}
	for _, spec := range group.Specs {
		one, ok := spec.(*ast.ValueSpec)
		if !ok || len(one.Names) != 1 || len(one.Values) != 1 {
			continue
		}
		if value, ok := one.Values[0].(*ast.BasicLit); ok && (value.Kind == token.INT || value.Kind == token.STRING) {
			s.literals[file] = append(s.literals[file], literal{one.Names[0].Name, strings.Trim(value.Value, "\"`")})
		}
	}
}

func (s *source) clean(name string) bool {
	f := s.functions[name]
	return f != nil && f.declared == 1 && f.other == 0 && !f.inTest && !ast.IsExported(name) && len(name) > 5
}

func (s *source) callers(name string) (names []string, sure bool) {
	for _, c := range s.functions[name].calls {
		if c.in == name {
			return nil, false
		}
		if !c.test {
			names = append(names, c.in)
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)
	return names, !slices.ContainsFunc(names, func(one string) bool { return s.functions[one].declared != 1 })
}
