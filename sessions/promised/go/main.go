// Command go compares what a library gives its users before and after a change with the version of Go that it promises.
// It prints what only the finished library needs and what that version does not have.
package main

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	listed    = regexp.MustCompile(`^pkg ([\w/.]+)(?: \([\w-]+\))?, (func|var|const|type|method) (?:\(\*?(\w+)(?:\[[^)]*\])?\) )?(\w+)(?:\[[^\]]*\])?( struct, (\w+))?`)
	directive = regexp.MustCompile(`(?m)^go 1\.(\d+)`)
	module    = regexp.MustCompile(`(?m)^module\s+"?([^\s"]+)`)
	received  = regexp.MustCompile(`^pkg ([\w/.]+)(?: \([\w-]+\))?, type (\w+)(?:\[[^\]]*\])? interface, (\w+)`)
)

type library struct {
	root, module string
	minor        int
	since        map[string]int
	files        *token.FileSet
	std          types.Importer
	done         map[string]*types.Package
	needs        map[string]bool
}

func main() {
	if err := run(context.Background(), os.Stdout, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, out io.Writer, args []string) error {
	if len(args) != 3 {
		return fmt.Errorf("want: <minor version of Go 1> <library before> <library after>")
	}
	minor, err := strconv.Atoi(args[0])
	if err != nil {
		return err
	}
	root, err := exec.CommandContext(ctx, "go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	since, err := versions(filepath.Join(strings.TrimSpace(string(root)), "api"))
	if err != nil {
		return err
	}
	before, err := needs(ctx, args[1], minor, since)
	if err != nil {
		return err
	}
	after, err := needs(ctx, args[2], minor, since)
	if err != nil {
		return err
	}
	for _, need := range slices.Sorted(maps.Keys(after)) {
		if !before[need] {
			fmt.Fprintln(out, need)
		}
	}
	return nil
}

func versions(folder string) (map[string]int, error) {
	names, err := filepath.Glob(filepath.Join(folder, "go1*.txt"))
	if err != nil || len(names) == 0 {
		return nil, fmt.Errorf("no list of names in %s: %w", folder, cmp.Or(err, fs.ErrNotExist))
	}
	since := map[string]int{}
	for _, name := range names {
		minor := 0
		if text := strings.TrimSuffix(filepath.Base(name), ".txt"); text != "go1" {
			if minor, err = strconv.Atoi(strings.TrimPrefix(text, "go1.")); err != nil {
				return nil, err
			}
		}
		file, err := os.Open(name)
		if err != nil {
			return nil, err
		}
		lines := bufio.NewScanner(file)
		lines.Buffer(nil, 1<<20)
		for lines.Scan() {
			for _, key := range keys(lines.Text()) {
				if first, ok := since[key]; !ok || minor < first {
					since[key] = minor
				}
			}
		}
		if err := cmp.Or(lines.Err(), file.Close()); err != nil {
			return nil, err
		}
	}
	return since, nil
}

func keys(line string) []string {
	if m := received.FindStringSubmatch(line); m != nil {
		return []string{m[1] + "." + m[2] + "." + m[3]}
	}
	m := listed.FindStringSubmatch(line)
	switch {
	case m == nil:
		return nil
	case m[2] == "method":
		return []string{m[1] + "." + m[3] + "." + m[4]}
	case m[6] != "":
		return []string{m[1] + "." + m[4] + "." + m[6]}
	}
	return []string{m[1] + "." + m[4]}
}

func needs(ctx context.Context, root string, minor int, since map[string]int) (map[string]bool, error) {
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil, err
	}
	l := &library{root: root, minor: minor, since: since, files: token.NewFileSet(), done: map[string]*types.Package{}, needs: map[string]bool{}}
	if m := module.FindSubmatch(mod); m != nil {
		l.module = string(m[1])
	}
	if m := directive.FindSubmatch(mod); m != nil {
		if asked, err := strconv.Atoi(string(m[1])); err != nil || asked > minor {
			l.needs[fmt.Sprintf("go.mod asks for Go 1.%s", m[1])] = true
		}
	}
	l.std = importer.ForCompiler(l.files, "gc", func(path string) (io.ReadCloser, error) { return exported(ctx, root, path) })
	return l.needs, filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		if name := d.Name(); path != root {
			if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil || name == "testdata" || name == "vendor" || strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		_, err = l.Import(strings.TrimSuffix(l.module+"/"+filepath.ToSlash(rel), "/."))
		return err
	})
}

func exported(ctx context.Context, root, path string) (io.ReadCloser, error) {
	list := exec.CommandContext(ctx, "go", "list", "-export", "-f", "{{.Export}}", path)
	list.Dir, list.Stderr = root, os.Stderr
	name, err := list.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return os.Open(strings.TrimSpace(string(name)))
}

func (l *library) Import(path string) (*types.Package, error) {
	rel, inside := strings.CutPrefix(path, l.module)
	if !inside || rel != "" && rel[0] != '/' {
		return l.std.Import(path)
	}
	if done := l.done[path]; done != nil {
		return done, nil
	}
	old := build.Default
	old.CgoEnabled, old.ReleaseTags = false, nil
	for minor := range l.minor {
		old.ReleaseTags = append(old.ReleaseTags, fmt.Sprintf("go1.%d", minor+1))
	}
	folder := filepath.Join(l.root, filepath.FromSlash(rel))
	found, err := old.ImportDir(folder, 0)
	if none := (*build.NoGoError)(nil); errors.As(err, &none) {
		return types.NewPackage(path, "none"), nil
	} else if err != nil {
		l.needs[strings.ReplaceAll(err.Error(), l.root+"/", "")] = true
		return types.NewPackage(path, "broken"), nil
	}
	var parsed []*ast.File
	for _, name := range found.GoFiles {
		file, err := parser.ParseFile(l.files, filepath.Join(folder, name), nil, parser.SkipObjectResolution)
		if err != nil {
			l.needs[strings.ReplaceAll(err.Error(), l.root+"/", "")] = true
			continue
		}
		file.GoVersion = ""
		parsed = append(parsed, file)
	}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
	config := types.Config{GoVersion: fmt.Sprintf("go1.%d", l.minor), Importer: l, Error: func(err error) {
		if one := (types.Error{}); errors.As(err, &one) {
			l.needs[filepath.Base(one.Fset.Position(one.Pos).Filename)+": "+one.Msg] = true
		}
	}}
	done, _ := config.Check(path, l.files, parsed, info)
	l.done[path] = done
	fields := map[types.Object]string{}
	for _, used := range done.Imports() {
		owned(used, fields)
	}
	for _, object := range info.Uses {
		if name := called(object, fields); l.since[name] > l.minor {
			l.needs[fmt.Sprintf("%s came with Go 1.%d", name, l.since[name])] = true
		}
	}
	return done, nil
}

func owned(from *types.Package, fields map[types.Object]string) {
	for _, name := range from.Scope().Names() {
		if named, ok := from.Scope().Lookup(name).(*types.TypeName); ok {
			if shape, ok := named.Type().Underlying().(*types.Struct); ok {
				for field := range shape.Fields() {
					fields[field] = name
				}
			}
		}
	}
}

func called(object types.Object, fields map[types.Object]string) string {
	if object.Pkg() == nil {
		return ""
	}
	path := object.Pkg().Path() + "."
	switch one := object.(type) {
	case *types.Func:
		receiver := one.Signature().Recv()
		if receiver == nil {
			return path + one.Name()
		}
		of := receiver.Type()
		if to, ok := of.(*types.Pointer); ok {
			of = to.Elem()
		}
		if named, ok := of.(*types.Named); ok {
			return path + named.Obj().Name() + "." + one.Name()
		}
	case *types.Var:
		if one.IsField() {
			return path + fields[one] + "." + one.Name()
		}
		return path + one.Name()
	case *types.Const, *types.TypeName:
		return path + object.Name()
	}
	return ""
}
