// Package selftest breaks the engine on purpose, one way at a time, and checks that the tests notice every break.
package selftest

import (
	"cmp"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"
	"golang.org/x/sync/errgroup"

	"github.com/versatile-sh/ai-tool-bench/internal/part"
)

//go:embed breaks/*.toml
var files embed.FS

// Break is one deliberate mistake: Old in File becomes New, and the tests of Packages must fail.
type Break struct {
	What string `toml:"what"`
	File string `toml:"file"`
	Old  string `toml:"old"`
	New  string `toml:"new"`
	// Packages are relative to the module of File.
	Packages []string `toml:"packages"`
	// Run limits the tests by name, as go test -run does; empty runs all of them.
	Run string `toml:"run"`
}

func (b Break) compiled() bool { return filepath.Ext(b.File) == ".go" }

// Run prints one line per break of one part, and returns how many it tried and the names of those that no test noticed.
// It returns an error when the tests already fail without any break.
func Run(ctx context.Context, root string, own part.Part, jobs int, out io.Writer) (attempted int, missed []string, err error) {
	breaks, err := load(files)
	if err != nil {
		return 0, nil, err
	}
	breaks = part.Pick(own, breaks)
	missed, err = check(ctx, root, breaks, jobs, out)
	return len(breaks), missed, err
}

func load(from embed.FS) ([]Break, error) {
	names, err := from.ReadDir("breaks")
	if err != nil {
		return nil, err
	}
	var all []Break
	for _, name := range names {
		var list struct {
			Breaks []Break `toml:"breaks"`
		}
		meta, err := toml.DecodeFS(from, "breaks/"+name.Name(), &list)
		if err != nil {
			return nil, err
		}
		if unknown := meta.Undecoded(); len(unknown) > 0 {
			return nil, fmt.Errorf("%s: unknown key %q", name.Name(), unknown[0].String())
		}
		for _, b := range list.Breaks {
			if b.What == "" || b.File == "" || b.Old == "" || len(b.Packages) == 0 {
				return nil, fmt.Errorf("%s: %q needs what, file, old and packages", name.Name(), b.What)
			}
		}
		all = append(all, list.Breaks...)
	}
	return all, nil
}

type passing struct {
	module, name, run string
	compiled          bool
}

func relied(root string, breaks []Break) []passing {
	runs := map[passing][]string{}
	for _, b := range breaks {
		for _, name := range b.Packages {
			at := passing{module: module(root, b.File), name: name, compiled: b.compiled()}
			runs[at] = append(runs[at], b.Run)
		}
	}
	var all []passing
	for at, names := range runs {
		if !slices.Contains(names, "") {
			slices.Sort(names)
			at.run = strings.Join(slices.Compact(names), "|")
		}
		all = append(all, at)
	}
	slices.SortFunc(all, func(a, b passing) int {
		return cmp.Or(strings.Compare(a.module, b.module), strings.Compare(a.name, b.name))
	})
	return all
}

func check(ctx context.Context, root string, breaks []Break, jobs int, out io.Writer) (missed []string, err error) {
	group, inner := errgroup.WithContext(ctx)
	group.SetLimit(max(1, jobs))
	for _, first := range relied(root, breaks) {
		group.Go(func() error {
			return first.check(inner, root)
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	var lock sync.Mutex
	done, said := make([]string, len(breaks)), 0
	tell := func(i int, problem error) {
		lock.Lock()
		defer lock.Unlock()
		done[i] = "caught"
		if problem != nil {
			done[i] = problem.Error()
		}
		for ; said < len(breaks) && done[said] != ""; said++ {
			name := breaks[said].What
			verdict, more, found := strings.Cut(done[said], "\n")
			fmt.Fprintf(out, "%s  %s\n", verdict, name)
			if found {
				fmt.Fprintf(out, "    %s\n", strings.ReplaceAll(strings.TrimSpace(more), "\n", "\n    "))
			}
			if verdict != "caught" {
				missed = append(missed, name)
			}
		}
	}
	group, inner = errgroup.WithContext(ctx)
	group.SetLimit(max(1, jobs))
	for i, b := range breaks {
		group.Go(func() error {
			problem := survives(inner, root, b)
			if err := inner.Err(); err != nil {
				return err
			}
			tell(i, problem)
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	fmt.Fprintf(out, "%d of %d breaks caught\n", len(breaks)-len(missed), len(breaks))
	return missed, nil
}

func (p passing) check(ctx context.Context, root string) error {
	if !p.compiled {
		copied, err := copyWith(root, "", nil)
		defer func() { _ = os.RemoveAll(copied) }()
		if err != nil {
			return err
		}
		root = copied
	}
	if text, passed := test(ctx, filepath.Join(root, p.module), []string{p.name}, p.run, ""); !passed {
		return fmt.Errorf("the tests already fail without any break, so nothing can be learned:\n%s", text)
	}
	return nil
}

func module(root, file string) string {
	for dir := filepath.Dir(file); dir != "."; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(root, dir, "go.mod")); err == nil {
			return dir
		}
	}
	return "."
}

const cache = ".cache"

var notCopied = []string{cache, ".git", "node_modules"}

func copyWith(root, file string, text []byte) (folder string, err error) {
	project, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer func() { _ = project.Close() }()
	if err := project.MkdirAll(cache, 0o755); err != nil {
		return "", err
	}
	folder, err = os.MkdirTemp(filepath.Join(root, cache), "broken-")
	if err != nil {
		return "", err
	}
	into := filepath.Join(cache, filepath.Base(folder))
	err = fs.WalkDir(project.FS(), ".", func(name string, d fs.DirEntry, err error) error {
		to := filepath.Join(into, name)
		switch {
		case err != nil || name == ".":
			return err
		case slices.Contains(notCopied, d.Name()):
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		case d.IsDir():
			return project.Mkdir(to, 0o755)
		case name != file:
			return project.Link(name, to)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return errors.Join(project.WriteFile(to, text, 0o600), project.Chmod(to, info.Mode().Perm()))
	})
	return folder, errors.Join(err, project.Symlink(filepath.Join(root, cache), filepath.Join(into, cache)))
}

func survives(ctx context.Context, root string, b Break) error {
	source := filepath.Join(root, b.File)
	text, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if n := strings.Count(string(text), b.Old); n != 1 {
		return fmt.Errorf("REFUSED (the text to break appears %d times)", n)
	}
	wrong := []byte(strings.Replace(string(text), b.Old, b.New, 1))
	if !b.compiled() {
		copied, err := copyWith(root, b.File, wrong)
		defer func() { _ = os.RemoveAll(copied) }()
		if err != nil {
			return err
		}
		return judge(test(ctx, filepath.Join(copied, module(root, b.File)), b.Packages, b.Run, ""))
	}
	folder, err := os.MkdirTemp("", "aibench-break-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(folder) }()
	broken, overlay := filepath.Join(folder, "broken.go"), filepath.Join(folder, "overlay.json")
	if err := os.WriteFile(broken, wrong, 0o600); err != nil {
		return err
	}
	replace, err := json.Marshal(map[string]map[string]string{"Replace": {source: broken}})
	if err != nil {
		return err
	}
	if err := os.WriteFile(overlay, replace, 0o600); err != nil {
		return err
	}
	return judge(test(ctx, filepath.Join(root, module(root, b.File)), b.Packages, b.Run, overlay))
}

func judge(output string, passed bool) error {
	switch {
	case passed:
		return errors.New("SURVIVED")
	case strings.Contains(output, "panic: test timed out"):
		return errors.New("REFUSED (the tests ran out of time, which proves nothing; use fewer jobs)")
	case strings.Contains(output, "[build failed]") || !strings.Contains(output, "FAIL"):
		return fmt.Errorf("REFUSED (the broken program does not build)\n%.600s", output)
	}
	return nil
}

func test(ctx context.Context, root string, packages []string, run, overlay string) (output string, passed bool) {
	args := []string{"test", "-count=1", "-failfast", "-vet=off", "-timeout=45m", "-p=2", "-parallel=4"}
	if overlay != "" {
		args = append(args, "-overlay="+overlay)
	}
	if run != "" {
		args = append(args, "-run="+run)
	}
	cmd := exec.CommandContext(ctx, "go", append(args, packages...)...)
	cmd.Dir = root
	text, err := cmd.CombinedOutput()
	return string(text), err == nil
}
