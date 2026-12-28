package own

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	repo   = "/work/repo"
	source = "/inputs/source"
	own    = "hiddencheck"
)

var inside = []string{"TestParseConstraint", "TestConstraintCheck", "TestNewConstraint", "TestRewriteRange", "TestIsX"}

func asked(ids ...string) bool {
	is := os.Getenv("REQUEST")
	return is == "" || slices.Contains(ids, is)
}

func TestATestIsAdded(t *testing.T) {
	const repo, source = "/work/repo", "/inputs/source"
	added := false
	err := filepath.WalkDir(repo, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name, err := filepath.Rel(repo, path)
		if err != nil {
			return err
		}
		if name == "hiddencheck" || name == ".git" {
			return filepath.SkipDir
		}
		if entry.Type().IsRegular() && strings.HasSuffix(name, "_test.go") {
			after, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			before, err := os.ReadFile(filepath.Join(source, name))
			added = added || err != nil || !bytes.Equal(before, after)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if asked("plugin-file") && !added {
		t.Error("the request asks for a test, but no file with tests is new or changed")
	}
}

func TestOwnTests(t *testing.T) {
	walk(t, repo, func(name string) {
		if strings.HasSuffix(name, "_test.go") && !strings.HasPrefix(name, own) {
			if err := os.Remove(filepath.Join(repo, name)); err != nil {
				t.Fatal(err)
			}
		}
	})
	walk(t, source, func(name string) {
		if !strings.HasSuffix(name, "_test.go") {
			return
		}
		raw, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			t.Fatal(err)
		}
		if name == "constraints_test.go" {
			raw = public(t, raw)
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(repo, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, name), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	})
	list := strings.Fields(run(t, "list", "./..."))
	list = slices.DeleteFunc(list, func(name string) bool { return strings.Contains(name, "/"+own) })
	if out := run(t, append([]string{"test", "-count=1", "-timeout", "0"}, list...)...); !strings.Contains(out, "ok  \t") {
		t.Fatalf("no test ran: %s", out)
	}
}

func public(t *testing.T, raw []byte) []byte {
	t.Helper()
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "constraints_test.go", raw, 0)
	if err != nil {
		t.Fatal(err)
	}
	file.Decls = slices.DeleteFunc(file.Decls, func(one ast.Decl) bool {
		f, ok := one.(*ast.FuncDecl)
		return ok && slices.Contains(inside, f.Name.Name)
	})
	used := map[string]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		if s, ok := node.(*ast.SelectorExpr); ok {
			if x, ok := s.X.(*ast.Ident); ok {
				used[x.Name] = true
			}
		}
		return true
	})
	for _, one := range file.Decls {
		if g, ok := one.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			g.Specs = slices.DeleteFunc(g.Specs, func(spec ast.Spec) bool {
				name, err := strconv.Unquote(spec.(*ast.ImportSpec).Path.Value)
				return err == nil && !used[path.Base(name)]
			})
		}
	}
	var out bytes.Buffer
	if err := format.Node(&out, set, file); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func run(t *testing.T, args ...string) string {
	t.Helper()
	command := exec.Command("go", args...)
	command.Dir = repo
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out[max(0, len(out)-1500):])
	}
	return string(out)
}

func walk(t *testing.T, root string, each func(name string)) {
	t.Helper()
	err := filepath.WalkDir(root, func(at string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		if entry.Type().IsRegular() {
			each(strings.TrimPrefix(at, root+"/"))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
