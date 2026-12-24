// Package suite runs the tests of this module in parts that take about the same time, so that several machines share them.
package suite

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/part"
)

// File is the list of times below the root of the repository: package, test and seconds on a runner of GitHub.
const File = "internal/suite/times.tsv"

const (
	onePiece     = 60
	building     = 5
	leastSeconds = 600
	slower       = 5
)

// Test is one test function and the seconds that it takes there. A slow function can have some of its subtests in the list
// of times, as "TestName/subtest": then each of them is an entry of its own, and the function stands for all the others.
type Test struct {
	Package, Name string
	Seconds       float64
	path          string
}

type key struct{ pkg, name string }

func times(root string) (map[key]float64, error) {
	raw, err := os.ReadFile(filepath.Join(root, File))
	if err != nil {
		return nil, err
	}
	all := map[key]float64{}
	for line := range strings.Lines(string(raw)) {
		field := strings.Fields(line)
		if len(field) != 3 {
			return nil, fmt.Errorf("%s: %q is not a package, a test and its seconds", File, line)
		}
		seconds, err := strconv.ParseFloat(field[2], 64)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", File, err)
		}
		all[key{field[0], field[1]}] = seconds
	}
	return all, nil
}

func unmeasured(all map[key]float64) float64 {
	var seconds []float64
	for _, s := range all {
		seconds = append(seconds, s)
	}
	slices.Sort(seconds)
	slowest, sum := seconds[len(seconds)*3/4:], 0.0
	for _, s := range slowest {
		sum += s
	}
	return sum / float64(max(1, len(slowest)))
}

var testName = regexp.MustCompile(`^(Test|Fuzz|Example)(\P{Ll}|$)`)

// All lists every test of the module; one that is not in the list of times counts as much as the slowest quarter does on average.
func All(ctx context.Context, root string) ([]Test, error) {
	measured, err := times(root)
	if err != nil {
		return nil, err
	}
	return list(ctx, root, measured)
}

func list(ctx context.Context, root string, measured map[key]float64) ([]Test, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "go", "list", "-json=Dir,ImportPath,TestGoFiles,XTestGoFiles", "./...")
	cmd.Dir = root
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}
	var all []Test
	for read := json.NewDecoder(strings.NewReader(string(raw))); ; {
		var pkg struct {
			Dir, ImportPath           string
			TestGoFiles, XTestGoFiles []string
		}
		if err := read.Decode(&pkg); errors.Is(err, io.EOF) {
			return all, nil
		} else if err != nil {
			return nil, err
		}
		dir, err := filepath.Rel(root, pkg.Dir)
		if err != nil {
			return nil, err
		}
		for _, file := range slices.Concat(pkg.TestGoFiles, pkg.XTestGoFiles) {
			names, err := named(filepath.Join(pkg.Dir, file))
			if err != nil {
				return nil, err
			}
			for _, name := range names {
				one := Test{Package: filepath.ToSlash(dir), Name: name, path: pkg.ImportPath}
				seconds, ok := measured[key{one.Package, name}]
				if !ok {
					seconds = unmeasured(measured)
				}
				one.Seconds = seconds
				all = append(all, one)
				for _, at := range subtests(measured, one) {
					one.Name, one.Seconds = at.name, measured[at]
					all = append(all, one)
				}
			}
		}
	}
}

func subtests(measured map[key]float64, of Test) []key {
	var all []key
	for at := range measured {
		if at.pkg == of.Package && strings.HasPrefix(at.name, of.Name+"/") {
			all = append(all, at)
		}
	}
	slices.SortFunc(all, func(a, b key) int { return strings.Compare(a.name, b.name) })
	return all
}

func named(file string) ([]string, error) {
	tree, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, d := range tree.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && f.Recv == nil && f.Name.Name != "TestMain" && testName.MatchString(f.Name.Name) {
			names = append(names, f.Name.Name)
		}
	}
	return names, nil
}

// Part returns the tests of one part. A package that needs less than a minute stays in one piece, because each piece builds it again.
func Part(own part.Part, all []Test) []Test {
	sum := map[string]float64{}
	for _, t := range all {
		sum[t.Package] += t.Seconds
	}
	var pieces [][]Test
	at := map[string]int{}
	for _, t := range all {
		if i, begun := at[t.Package]; begun {
			pieces[i] = append(pieces[i], t)
			continue
		}
		if sum[t.Package] <= onePiece {
			at[t.Package] = len(pieces)
		}
		pieces = append(pieces, []Test{t})
	}
	return slices.Concat(part.Share(own, pieces, func(piece []Test) float64 {
		if sum[piece[0].Package] <= onePiece {
			return building + Seconds(piece)
		}
		return Seconds(piece)
	})...)
}

// Seconds adds the times of some tests.
func Seconds(tests []Test) float64 {
	sum := 0.0
	for _, t := range tests {
		sum += t.Seconds
	}
	return sum
}

type call struct {
	packages, run, skip []string
	tests               []Test
}

func pattern(name string) string {
	steps := strings.Split(name, "/")
	for i, step := range steps {
		steps[i] = "^" + regexp.QuoteMeta(step) + "$"
	}
	return strings.Join(steps, "/")
}

func calls(own, all []Test) []call {
	mine, total, count := map[key]bool{}, map[string]int{}, map[string]int{}
	for _, t := range all {
		total[t.Package]++
	}
	for _, t := range own {
		mine[key{t.Package, t.Name}] = true
		count[t.Package]++
	}
	var whole call
	var pieces []call
	for _, t := range all {
		dir, last := "./"+t.Package, len(pieces)-1
		function, _, below := strings.Cut(t.Name, "/")
		is, rest := mine[key{t.Package, t.Name}], mine[key{t.Package, function}]
		switch {
		case count[t.Package] == 0:
			continue
		case count[t.Package] == total[t.Package]:
			whole.tests = append(whole.tests, t)
			if !slices.Contains(whole.packages, dir) {
				whole.packages = append(whole.packages, dir)
			}
			continue
		case last < 0 || pieces[last].packages[0] != dir:
			pieces, last = append(pieces, call{packages: []string{dir}}), last+1
		}
		if is {
			pieces[last].tests = append(pieces[last].tests, t)
		}
		if is && !(below && rest) {
			pieces[last].run = append(pieces[last].run, pattern(t.Name))
		}
		if !is && below && rest {
			pieces[last].skip = append(pieces[last].skip, pattern(t.Name))
		}
	}
	if whole.tests != nil {
		return slices.Insert(pieces, 0, whole)
	}
	return pieces
}

func (c call) arguments() []string {
	sum := map[string]float64{}
	for _, t := range c.tests {
		sum[t.Package] += t.Seconds
	}
	limit := leastSeconds + slower*slices.Max(slices.Collect(maps.Values(sum)))
	args := []string{"test", "-race", "-count=1", "-json", fmt.Sprintf("-timeout=%.0fs", limit)}
	if c.run != nil {
		args = append(args, "-run="+strings.Join(c.run, "|"))
	}
	if c.skip != nil {
		args = append(args, "-skip="+strings.Join(c.skip, "|"))
	}
	return append(args, c.packages...)
}

// Run runs the tests of one part with the race detector, goes on after a failure, and prints the time of each test.
// While several tests run at once, each of them gets an equal share of the clock.
func Run(ctx context.Context, root string, own part.Part, out io.Writer) error {
	all, err := All(ctx, root)
	if err != nil {
		return err
	}
	return run(ctx, root, Part(own, all), all, out)
}

func run(ctx context.Context, root string, mine, all []Test, out io.Writer) error {
	fmt.Fprintf(out, "%d of %d tests, which take about %.0f of %.0f seconds\n", len(mine), len(all), Seconds(mine), Seconds(all))
	w := watch{out: out, short: map[string]string{}, entry: map[key]bool{}, running: map[key]bool{}, spent: map[key]float64{}, said: map[key]string{}}
	for _, t := range all {
		w.short[t.path], w.entry[key{t.Package, t.Name}] = t.Package, true
	}
	failed := 0
	for _, c := range calls(mine, all) {
		cmd := exec.CommandContext(ctx, "go", c.arguments()...)
		cmd.Dir, cmd.Stderr = root, out
		lines, err := cmd.StdoutPipe()
		if err != nil {
			return err
		}
		if err := cmd.Start(); err != nil {
			return err
		}
		if err := errors.Join(w.read(lines), ctx.Err()); err != nil {
			return errors.Join(err, cmd.Wait())
		}
		if cmd.Wait() != nil || w.missed(c.tests) {
			failed++
		}
	}
	if failed > 0 {
		return errors.New("some tests failed")
	}
	return nil
}

var (
	printed = regexp.MustCompile(`(?m)\btime (\S+) (\S+) ([0-9.]+)\r?$`)
	gone    = regexp.MustCompile(`\bgone (\S+) (\S+): `)
)

// Learn takes the times that Run printed into some logs, keeps the slowest of each test, and writes the list again.
func Learn(ctx context.Context, root string, logs ...string) error {
	measured, err := times(root)
	if err != nil {
		return err
	}
	fresh := map[key]float64{}
	for _, name := range logs {
		raw, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		for _, m := range printed.FindAllStringSubmatch(string(raw), -1) {
			seconds, err := strconv.ParseFloat(m[3], 64)
			if err != nil {
				return err
			}
			fresh[key{m[1], m[2]}] = max(fresh[key{m[1], m[2]}], seconds)
		}
		for _, m := range gone.FindAllStringSubmatch(string(raw), -1) {
			delete(measured, key{m[1], m[2]})
		}
	}
	maps.Copy(measured, fresh)
	all, err := list(ctx, root, measured)
	if err != nil {
		return err
	}
	var text strings.Builder
	for _, t := range all {
		if _, ok := measured[key{t.Package, t.Name}]; ok {
			fmt.Fprintf(&text, "%s\t%s\t%.1f\n", t.Package, t.Name, t.Seconds)
		}
	}
	return os.WriteFile(filepath.Join(root, File), []byte(text.String()), 0o644)
}
