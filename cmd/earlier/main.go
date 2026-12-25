// Command earlier records the talk that a person had before each job of a plan, once, so that all sides start from the same one.
package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/versatile-sh/ai-tool-bench/internal/earlier"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Stdout, &recorder{engine: session.Containers, fetch: inputs.Fetch, lookup: os.LookupEnv})
	stop()
	switch {
	case errors.Is(err, flag.ErrHelp):
		os.Exit(2)
	case err != nil:
		fmt.Fprintln(os.Stderr, "stopped:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer, r *recorder) (err error) {
	flags := flag.NewFlagSet("earlier", flag.ContinueOnError)
	flags.SetOutput(out)
	plan := flags.String("plan", "sessions/memory/plan.toml", "the plan, seen from the root of the repository")
	key := flags.Bool("api-key", false, "sign in with an API key, which is charged for every token; default is the licence")
	yes := flags.Bool("yes", false, "really start the sessions")
	processors := flags.String("processors", "", "use only these processors, such as 0,8,1,9; each container gets two of them")
	most := flags.Float64("max-usd", 10, "start no other talk when these dollars, at list price, are used")
	jobs := map[string]bool{}
	flags.Func("job", "record only this job; once for each", func(name string) error {
		jobs[name] = true
		return nil
	})
	if flags.Parse(args) != nil || flags.NArg() > 0 {
		return flag.ErrHelp
	}
	if *processors != "" {
		if err := sandbox.Pin(*processors, 2); err != nil {
			return err
		}
	}
	root, err := repo.Root()
	if err != nil {
		return err
	}
	if !filepath.IsAbs(*plan) {
		*plan = filepath.Join(root, *plan)
	}
	if r.plan, err = session.Load(ctx, *plan, r.fetch); err != nil {
		return err
	}
	r.log, r.aside = out, cmp.Or(r.aside, filepath.Join(root, ".cache", "earlier"))
	missing := []session.Task{}
	for _, task := range r.plan.Queue {
		if len(jobs) > 0 && !jobs[task.ID] {
			continue
		}
		switch _, err := os.Stat(filepath.Join(task.Dir, earlier.Folder)); {
		case errors.Is(err, fs.ErrNotExist):
			missing = append(missing, task)
		case err != nil:
			return err
		default:
			if err := earlier.Check(task.Dir, r.plan.Model, r.plan.AgentRelease); err != nil {
				return err
			}
		}
	}
	fmt.Fprintf(out, "%d of %d jobs wait for their earlier talk. One talk may cost $%.2f at most, and a job gets at most %d.\n", len(missing), len(r.plan.Queue), 2*r.plan.MaxSessionUSD, mostTries)
	switch {
	case len(missing) == 0:
		return nil
	case !*yes:
		return errors.New("nothing was started; add --yes to record them")
	}
	if err := r.signIn(*key); err != nil {
		return err
	}
	if err := sandbox.Prepare(ctx); err != nil {
		return err
	}
	if len(r.plan.Reach) > 0 {
		if r.gate, err = sandbox.OpenGate(ctx, r.plan.Reach...); err != nil {
			return err
		}
		defer func() { err = errors.Join(err, r.gate.Close(ctx)) }()
	}
	failed := []error{}
	for _, task := range missing {
		if r.spent >= *most {
			failed = append(failed, fmt.Errorf("$%.2f are used, which is the limit of --max-usd", r.spent))
			break
		}
		if err := r.record(ctx, task); err != nil {
			failed = append(failed, errors.New(r.guard.Redact(fmt.Sprintf("%s: %v", task.ID, err))))
			if !errors.Is(err, errWithout) {
				break
			}
		}
	}
	return errors.Join(failed...)
}
