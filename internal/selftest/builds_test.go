package selftest

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type compiler struct {
	exports map[string]string
	sources map[string][]string
	files   *token.FileSet
	imports types.Importer
	others  map[string]*ast.File
}

func newCompiler(t *testing.T, module string) *compiler {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", "list", "-export", "-deps", "-json=Dir,ImportPath,Export,GoFiles,Standard", "./...")
	cmd.Dir = module
	raw, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	c := &compiler{exports: map[string]string{}, sources: map[string][]string{}, files: token.NewFileSet(), others: map[string]*ast.File{}}
	for read := json.NewDecoder(strings.NewReader(string(raw))); ; {
		var pkg struct {
			Dir, ImportPath, Export string
			GoFiles                 []string
			Standard                bool
		}
		if err := read.Decode(&pkg); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		c.exports[pkg.ImportPath] = pkg.Export
		if !pkg.Standard {
			c.sources[pkg.Dir] = pkg.GoFiles
		}
	}
	c.imports = importer.ForCompiler(c.files, "gc", func(path string) (io.ReadCloser, error) { return os.Open(c.exports[path]) })
	return c
}

func (c *compiler) other(path string) (*ast.File, error) {
	if known := c.others[path]; known != nil {
		return known, nil
	}
	tree, err := parser.ParseFile(c.files, path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	for _, d := range tree.Decls {
		if f, ok := d.(*ast.FuncDecl); ok {
			f.Body = nil
		}
	}
	c.others[path] = tree
	return tree, nil
}

func (c *compiler) problem(path, text string) error {
	broken, err := parser.ParseFile(c.files, path, text, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	all := []*ast.File{broken}
	for _, name := range c.sources[filepath.Dir(path)] {
		if name == filepath.Base(path) {
			continue
		}
		tree, err := c.other(filepath.Join(filepath.Dir(path), name))
		if err != nil {
			return err
		}
		all = append(all, tree)
	}
	var found error
	config := types.Config{Importer: c.imports, Error: func(err error) {
		var at types.Error
		if errors.As(err, &at) && at.Fset.Position(at.Pos).Filename == path {
			found = errors.Join(found, err)
		}
	}}
	_, _ = config.Check(path, c.files, all, nil)
	return found
}

func TestEveryPublishedBreakStillBuilds(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	breaks, err := load(files)
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]*compiler{}
	for _, b := range breaks {
		if !b.compiled() {
			continue
		}
		at := module(root, b.File)
		if known[at] == nil {
			known[at] = newCompiler(t, filepath.Join(root, at))
		}
		path := filepath.Join(root, b.File)
		if !slices.Contains(known[at].sources[filepath.Dir(path)], filepath.Base(path)) {
			t.Errorf("%s: %s is no file of the program", b.What, b.File)
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := known[at].problem(path, strings.Replace(string(raw), b.Old, b.New, 1)); err != nil {
			t.Errorf("%s: the broken program does not build, so no test can notice the mistake: %v", b.What, err)
		}
	}
}
