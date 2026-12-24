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

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/part"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/selftest"
	"github.com/versatile-sh/ai-tool-bench/internal/speed"
)

const (
	cacheVariable = "AIBENCH_CACHE"
	selftestFile  = "results/selftest.json"
	usage         = `usage: aibench <command> [flags] [arguments]

  run      [case ...]  measure and write results/
  verify   [case ...]  measure again and fail on any different byte
  settle   [case ...]  compute the statistics and the pages again from the stored items, without a container
  speed    <case>      time an executed case into cases/<case>-speed; time is the one number that differs between machines
  selftest             break the engine on purpose and check that the tests notice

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
	some := flags.String("part", "", "with verify or selftest: only this part of the work, such as 2/4, for several machines side by side")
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
	if !own.Whole() && (command != "selftest" && command != "verify" || flags.NArg() > 0) {
		return errors.New("only a whole verify or selftest can be split into parts")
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
	case "speed":
		return timed(ctx, root, flags.Args())
	case "selftest":
		if err := sandbox.Prepare(ctx); err != nil {
			return err
		}
		return tested(ctx, root, max(1, *jobs/4), own)
	default:
		flags.Usage()
		return flag.ErrHelp
	}
}

func tested(ctx context.Context, root string, jobs int, own part.Part) error {
	attempted, caught, err := selftest.Run(ctx, root, own, jobs, os.Stdout)
	if err != nil {
		return err
	}
	if !own.Whole() {
		return missed(attempted, caught)
	}
	raw, err := result.JSON(result.Selftest{
		Command: "go run ./cmd/aibench selftest", Date: time.Now().UTC().Format(time.DateOnly), Attempted: attempted, Caught: caught,
	})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, selftestFile), raw, 0o644); err != nil {
		return err
	}
	return missed(attempted, caught)
}

func missed(attempted, caught int) error {
	if caught < attempted {
		return fmt.Errorf("%d breaks were not caught", attempted-caught)
	}
	return nil
}

func timed(ctx context.Context, root string, args []string) error {
	if len(args) != 1 {
		return errors.New("speed needs the id of one case")
	}
	c, err := manifest.Load(filepath.Join(root, "cases", args[0]))
	if err != nil {
		return err
	}
	of := c.ID + "-speed"
	published := filepath.Join(root, "cases", of)
	if _, err := manifest.Load(published); err != nil {
		return fmt.Errorf("the times of %s are published by a case of their own: %w", c.ID, err)
	}
	if err := sandbox.Prepare(ctx); err != nil {
		return err
	}
	recording, err := speed.Record(ctx, root, c)
	if err != nil {
		return err
	}
	raw, err := result.JSON(recording)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(published, "recording.json"), raw, 0o644); err != nil {
		return err
	}
	fmt.Printf("timed on %s, Linux %s\n", recording.About.Processor, recording.About.Kernel)
	return measure(ctx, root, true, []string{of}, part.Part{})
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
