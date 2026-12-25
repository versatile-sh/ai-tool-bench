// Command aibench measures every case, publishes the results and checks that they can be repeated.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/part"
	"github.com/versatile-sh/ai-tool-bench/internal/questions"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/selftest"
	"github.com/versatile-sh/ai-tool-bench/internal/speed"
	"github.com/versatile-sh/ai-tool-bench/internal/suite"
)

const (
	cacheVariable = "AIBENCH_CACHE"
	selftestFile  = "results/selftest.json"
	usage         = `usage: aibench <command> [flags] [arguments]

  run      [case ...]  measure and write results/
  verify   [case ...]  measure again and fail on any different byte
  settle   [case ...]  compute the statistics and the pages again from the stored items, without a container
  derive               download the raw runs of the two Go linters again and compare them with the numbers kept here
  speed    <case ...>  time executed cases into cases/<case>-speed, on a quiet computer; time is the one number that differs between machines
  test     [log ...]   run every test with the race detector, or keep the times that such runs printed into these logs
  selftest             break the engine on purpose and check that the tests notice
  questions <case>     ask language servers for the questions of a case and their right answers, and print its items
  doctor   [case ...]  look whether this computer can do all that, with the repair for each fault; with --plan, whether it can record that plan

flags:
`
)

var errDifferent = errors.New("the results are different from the published ones")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	switch {
	case errors.Is(err, flag.ErrHelp):
		os.Exit(2)
	case errors.Is(err, errDifferent):
		os.Exit(1)
	case err != nil:
		fmt.Fprintln(os.Stderr, "refused:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("aibench", flag.ContinueOnError)
	jobs := flags.Int("jobs", max(1, runtime.NumCPU()/2), "containers that run at once")
	cache := flags.String("cache", os.Getenv(cacheVariable), "folder of the downloads (or "+cacheVariable+"); default .cache/inputs")
	write := flags.Bool("write", false, "with derive: write the files instead of comparing them")
	plan := flags.String("plan", "", "with doctor: a plan that you want to record, such as sessions/plan.toml; then only the cases that you name are looked at besides")
	some := flags.String("part", "", "with verify, test or selftest: only this part of the work, such as 2/4, for several machines side by side")
	flags.Usage = func() {
		fmt.Fprint(os.Stderr, usage)
		flags.PrintDefaults()
	}
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		flags.Usage()
		return flag.ErrHelp
	}
	command := args[0]
	if err := flags.Parse(args[1:]); err != nil {
		return flag.ErrHelp
	}
	own, err := part.Parse(*some)
	if err != nil {
		return err
	}
	if !own.Whole() && (!slices.Contains([]string{"verify", "test", "selftest"}, command) || flags.NArg() > 0) {
		return errors.New("only a whole verify, test or selftest can be split into parts")
	}
	root, err := repo.Root()
	if err != nil {
		return err
	}
	sandbox.Limit(*jobs)
	runtime.GOMAXPROCS(max(1, *jobs))
	if *cache != "" {
		inputs.UseCache(*cache)
	}
	switch command {
	case "run", "verify":
		return measure(ctx, root, command == "run", flags.Args(), own)
	case "settle":
		_, chosen, err := choose(root, flags.Args())
		if err != nil {
			return err
		}
		return settle(root, chosen, true, flags.NArg() == 0)
	case "derive":
		return derived(ctx, root, *write)
	case "speed":
		return timed(ctx, root, flags.Args())
	case "doctor":
		return looked(ctx, root, flags.Args(), *plan)
	case "test":
		if flags.NArg() > 0 {
			return suite.Learn(ctx, root, flags.Args()...)
		}
		return suite.Run(ctx, root, own, os.Stdout)
	case "selftest":
		if err := sandbox.Prepare(ctx); err != nil {
			return err
		}
		return tested(ctx, root, max(1, *jobs/4), own)
	case "questions":
		return asked(ctx, root, flags.Args(), *jobs)
	default:
		flags.Usage()
		return flag.ErrHelp
	}
}

func asked(ctx context.Context, root string, names []string, jobs int) error {
	if len(names) == 0 {
		return errors.New("name the case")
	}
	plan, err := questions.Read(filepath.Join(root, "cases", names[0]))
	if err != nil {
		return err
	}
	for _, name := range names[1:] {
		if !slices.ContainsFunc(plan.Repositories, func(r questions.Repository) bool { return r.Name == name }) {
			return fmt.Errorf("%s does not ask about %q", names[0], name)
		}
	}
	found := make([][]questions.Question, len(plan.Repositories))
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(max(1, jobs))
	for i, r := range plan.Repositories {
		if len(names) > 1 && !slices.Contains(names[1:], r.Name) {
			continue
		}
		group.Go(func() (err error) {
			found[i], err = questions.Ask(ctx, plan, r, filepath.Join(root, ".cache", "questions"), os.Stderr)
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return err
	}
	return questions.Print(os.Stdout, slices.Concat(found...))
}

func tested(ctx context.Context, root string, jobs int, own part.Part) error {
	attempted, missed, err := selftest.Run(ctx, root, own, jobs, os.Stdout)
	if err != nil {
		return err
	}
	if !own.Whole() {
		return allCaught(missed)
	}
	raw, err := result.JSON(result.Selftest{
		Command: "go run ./cmd/aibench selftest", Date: time.Now().UTC().Format(time.DateOnly), Attempted: attempted, Caught: attempted - len(missed),
	})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, selftestFile), raw, 0o644); err != nil {
		return err
	}
	return allCaught(missed)
}

func allCaught(missed []string) error {
	if len(missed) > 0 {
		return fmt.Errorf("%d breaks were not caught: %s", len(missed), strings.Join(missed, "; "))
	}
	return nil
}

func timed(ctx context.Context, root string, args []string) error {
	if len(args) == 0 {
		return errors.New("speed needs the id of a case")
	}
	if err := sandbox.Prepare(ctx); err != nil {
		return err
	}
	var made []string
	for _, id := range args {
		c, err := manifest.Load(filepath.Join(root, "cases", id))
		if err != nil {
			return err
		}
		recording, err := speed.Record(ctx, root, c)
		if err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
		made = append(made, id+"-speed")
		if err := keep(filepath.Join(root, "cases", id+"-speed"), c, recording); err != nil {
			return err
		}
		fmt.Printf("%s: timed on %s, Linux %s\n", id, recording.About.Processor, recording.About.Kernel)
	}
	return measure(ctx, root, true, made, part.Part{})
}

func keep(folder string, c manifest.Case, recording speed.Recording) error {
	files, err := recording.Files(folder)
	if err != nil {
		return err
	}
	files[filepath.Join(folder, "case.toml")] = []byte(speed.Describe(c))
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	for name, raw := range files {
		if err := os.WriteFile(name, raw, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func cases(root string) ([]manifest.Case, error) {
	files, err := filepath.Glob(filepath.Join(root, "cases", "*", "case.toml"))
	if err != nil {
		return nil, err
	}
	all := make([]manifest.Case, len(files))
	for i, file := range files {
		if all[i], err = manifest.Load(filepath.Dir(file)); err != nil {
			return nil, err
		}
	}
	slices.SortStableFunc(all, func(a, b manifest.Case) int { return a.Order - b.Order })
	return all, nil
}
