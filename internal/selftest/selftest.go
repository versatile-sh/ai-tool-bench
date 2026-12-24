// Package selftest breaks the engine on purpose, one way at a time, and checks that the tests notice every break.
package selftest

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
	"golang.org/x/sync/errgroup"

	"github.com/versatile-sh/ai-tool-bench/internal/part"
)

//go:embed breaks/*.toml
var files embed.FS

// Break is one deliberate mistake: Old in File becomes New, and the tests of Packages must fail.
type Break struct {
	What     string   `toml:"what"`
	File     string   `toml:"file"`
	Old      string   `toml:"old"`
	New      string   `toml:"new"`
	Packages []string `toml:"packages"`
	// Run limits the tests by name, as go test -run does; empty runs all of them.
	Run string `toml:"run"`
}

// Run prints one line per break of one part and counts the breaks that the tests noticed.
// It returns an error when the tests already fail without any break.
func Run(ctx context.Context, root string, own part.Part, jobs int, out io.Writer) (attempted, caught int, err error) {
	breaks, err := load(files)
	if err != nil {
		return 0, 0, err
	}
	breaks = part.Pick(own, breaks)
	caught, err = check(ctx, root, breaks, jobs, out)
	return len(breaks), caught, err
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

func check(ctx context.Context, root string, breaks []Break, jobs int, out io.Writer) (caught int, err error) {
	var packages []string
	for _, b := range breaks {
		packages = append(packages, b.Packages...)
	}
	slices.Sort(packages)
	if text, passed := test(ctx, root, slices.Compact(packages), "", ""); !passed {
		return 0, fmt.Errorf("the tests already fail without any break, so nothing can be learned:\n%s", text)
	}
	problems := make([]error, len(breaks))
	group, inner := errgroup.WithContext(ctx)
	group.SetLimit(max(1, jobs))
	for i, b := range breaks {
		group.Go(func() error {
			problems[i] = survives(inner, root, b)
			return inner.Err()
		})
	}
	if err := group.Wait(); err != nil {
		return 0, err
	}
	for i, b := range breaks {
		if problems[i] != nil {
			fmt.Fprintf(out, "%s  %s\n", problems[i], b.What)
			continue
		}
		caught++
		fmt.Fprintf(out, "caught  %s\n", b.What)
	}
	fmt.Fprintf(out, "%d of %d breaks caught\n", caught, len(breaks))
	return caught, nil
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
	folder, err := os.MkdirTemp("", "aibench-break-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(folder) }()
	broken, overlay := filepath.Join(folder, "broken.go"), filepath.Join(folder, "overlay.json")
	if err := os.WriteFile(broken, []byte(strings.Replace(string(text), b.Old, b.New, 1)), 0o600); err != nil {
		return err
	}
	replace, err := json.Marshal(map[string]map[string]string{"Replace": {source: broken}})
	if err != nil {
		return err
	}
	if err := os.WriteFile(overlay, replace, 0o600); err != nil {
		return err
	}
	return judge(test(ctx, root, b.Packages, b.Run, overlay))
}

func judge(output string, passed bool) error {
	switch {
	case passed:
		return errors.New("SURVIVED")
	case strings.Contains(output, "panic: test timed out"):
		return errors.New("REFUSED (the tests ran out of time, which proves nothing; use fewer jobs)")
	case strings.Contains(output, "[build failed]") || !strings.Contains(output, "FAIL"):
		return fmt.Errorf("REFUSED (the broken program does not build: %.300s)", output)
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
