// Command graphify prepares the agent sessions about Graphify: the facts of each job, the cost of a map, and when a map has paid for itself.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/questions"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
)

const (
	questionsCase = "graphify-code-questions"
	usage         = `usage: graphify <command> [flags] [repository ...]

  jobs   take the callers of the case without a model, which language servers know, and write check/facts.json of each job
  paths  ask the language server of each repository for one call path, and write check/facts.json of that job
  draw   ask the language server of each repository for questions with spares and four call paths, into -out
  facts  look for the same functions in the pinned source with a plain text search, and name every call that the facts do not explain

flags:
`
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if errors.Is(err, flag.ErrHelp) {
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "stopped:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("graphify", flag.ContinueOnError)
	out := flags.String("out", "sessions/graphify", "the folder of the jobs, seen from the root of the repository")
	skip := flags.Int("skip", 0, "paths: how many call paths that fit are passed over first")
	other := flags.String("case", "", "another folder with questions.toml and case.toml, seen from the root")
	cache := flags.String("cache", ".cache/questions", "draw: where the repositories and the language servers are, seen from the root")
	flags.Usage = func() {
		fmt.Fprint(os.Stderr, usage)
		flags.PrintDefaults()
	}
	if len(args) == 0 {
		flags.Usage()
		return flag.ErrHelp
	}
	if err := flags.Parse(args[1:]); err != nil {
		return flag.ErrHelp
	}
	root, err := repo.Root()
	if err != nil {
		return err
	}
	folder, into := filepath.Join(root, "cases", questionsCase), filepath.Join(root, *out)
	if *other != "" {
		folder = filepath.Join(root, *other)
	}
	fetched := func(name string) (string, error) {
		plan, err := questions.Read(folder)
		if err != nil {
			return "", err
		}
		for _, r := range plan.Repositories {
			if r.Name == name {
				return inputs.Fetch(ctx, name, r.Source())
			}
		}
		return "", fmt.Errorf("the case has no input %q", name)
	}
	switch args[0] {
	case "jobs":
		return jobs(os.Stdout, folder, into, fetched)
	case "paths":
		return paths(ctx, folder, into, filepath.Join(root, ".cache", "questions"), *skip, flags.Args())
	case "draw":
		return draw(ctx, folder, into, filepath.Join(root, *cache), flags.Args())
	case "facts":
		return facts(os.Stdout, into, fetched)
	default:
		flags.Usage()
		return flag.ErrHelp
	}
}
