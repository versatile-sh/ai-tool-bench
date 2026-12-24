// Command rewrites lets each program do every job of sessions/rewrite with one rule, without a model, and counts what comes out.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/measure"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const timedRuns = 3

var programs = []string{"comby", "codemod"}

type row struct {
	Job       string  `json:"job"`
	Project   string  `json:"project"`
	Language  string  `json:"language"`
	Side      string  `json:"side"`
	Places    int     `json:"places"`
	Right     string  `json:"right"`
	Missed    int     `json:"missed"`
	Unclear   int     `json:"unclear"`
	Elsewhere int     `json:"elsewhere"`
	Works     bool    `json:"works"`
	Whole     bool    `json:"whole_job_right"`
	Tokens    int     `json:"tokens"`
	Tokens100 int     `json:"tokens_cl100k"`
	MS        []int64 `json:"runs_ms,omitempty"`
	Median    *int64  `json:"ms,omitempty"`
}

type tool struct {
	plan *session.Plan
	arm  session.Arm
}

type bench struct {
	root  string
	temp  string
	tools []tool
	times bool
	store sync.Mutex
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context) (err error) {
	only := flag.String("job", "", "only these jobs, such as go-any,js-includes; the stored results of the others stay")
	atOnce := flag.Int("at-once", 2, "how many jobs run at the same time, each with one container")
	times := flag.Bool("times", false, "also measure how long each program needs; only on a computer without other work")
	recording := flag.String("calls", "", "only say how often the agent ran the program in the sessions of this recording")
	flag.Parse()
	if *recording != "" {
		return calls(*recording, os.Stdout)
	}
	b := &bench{times: *times}
	if b.root, err = repo.Root(); err != nil {
		return err
	}
	for _, name := range programs {
		one, err := load(ctx, b.root, name)
		if err != nil {
			return err
		}
		b.tools = append(b.tools, one)
	}
	if err := sandbox.Prepare(ctx); err != nil {
		return err
	}
	if b.temp, err = os.MkdirTemp("", "rewrites-"); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(b.temp)) }()
	jobs, ctx := errgroup.WithContext(ctx)
	jobs.SetLimit(*atOnce)
	for _, task := range b.queue() {
		if *only == "" || slices.Contains(strings.Split(*only, ","), task.ID) {
			jobs.Go(func() error { return b.job(ctx, task) })
		}
	}
	return jobs.Wait()
}

func load(ctx context.Context, root, name string) (tool, error) {
	plan, err := session.Load(ctx, filepath.Join(root, "sessions", "rewrite-"+name+".toml"), inputs.Fetch)
	if err != nil {
		return tool{}, err
	}
	at := slices.IndexFunc(plan.Arms, func(a session.Arm) bool { return a.Name == name })
	if at < 0 {
		return tool{}, fmt.Errorf("the plan has no side %q", name)
	}
	return tool{plan, plan.Arms[at]}, nil
}

func (b *bench) queue() []session.Task { return b.tools[0].plan.Queue }

func (b *bench) job(ctx context.Context, task session.Task) error {
	plan := b.tools[0].plan
	in, err := mounts(ctx, plan, append([]string{task.Repo}, plan.CheckInputs...))
	if err != nil {
		return err
	}
	in["source"] = in[task.Repo]
	delete(in, task.Repo)
	hand, err := edits(filepath.Join(task.Dir, "check"), in["source"])
	if err != nil {
		return err
	}
	language, _, _ := strings.Cut(task.ID, "-")
	base := row{Job: task.ID, Project: task.Repo, Language: language}
	whole := base
	whole.Side, whole.Places, whole.Right, whole.Works, whole.Whole = "single-edits", hand.places, ratio(hand.places, hand.places), true, true
	whole.Tokens, whole.Tokens100 = measure.Tokens(hand.text, "o200k_base"), measure.Tokens(hand.text, "cl100k_base")
	seed := filepath.Join(b.temp, task.ID)
	if err := plan.Workspace(ctx, session.Containers, maps.Clone(in), in["source"], seed); err != nil {
		return fmt.Errorf("%s: %w", task.ID, err)
	}
	shared := []row{whole}
	for _, t := range slices.Concat([]tool{{plan, session.Arm{Name: "sed"}}, {plan, session.Arm{Name: "gofmt"}}}, b.tools) {
		if t.arm.Name == "gofmt" && language != "go" {
			continue
		}
		script, err := os.ReadFile(filepath.Join(b.root, "sessions", "rewrite", "rules", t.arm.Name, task.ID+".sh"))
		if err != nil {
			return err
		}
		r := base
		r.Side, r.Tokens, r.Tokens100 = t.arm.Name, measure.Tokens(string(script), "o200k_base"), measure.Tokens(string(script), "cl100k_base")
		if err := b.judged(ctx, task, t, in, seed, string(script), &r); err != nil {
			return fmt.Errorf("%s with %s: %w", task.ID, r.Side, err)
		}
		fmt.Fprintf(os.Stderr, "%-18s %-8s right %-10s missed %d unclear %d elsewhere %d works %t tokens %d\n", r.Job, r.Side, r.Right, r.Missed, r.Unclear, r.Elsewhere, r.Works, r.Tokens)
		if len(t.arm.Inputs) == 0 {
			shared = append(shared, r)
			continue
		}
		if err := b.keep(filepath.Join(b.root, "cases", r.Side+"-rewrite", "measures.json"), append(slices.Clone(shared), r)); err != nil {
			return err
		}
	}
	return nil
}

func (b *bench) keep(file string, fresh []row) error {
	b.store.Lock()
	defer b.store.Unlock()
	rows := []row{}
	raw, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(raw, &rows)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	order := []string{}
	for _, task := range b.queue() {
		order = append(order, task.ID)
	}
	rows = merged(rows, fresh, order)
	lines := make([]string, len(rows))
	for i, r := range rows {
		one, err := json.Marshal(r)
		if err != nil {
			return err
		}
		lines[i] = string(one)
	}
	return os.WriteFile(file, []byte("[\n"+strings.Join(lines, ",\n")+"\n]\n"), 0o644)
}

func merged(old, fresh []row, order []string) []row {
	rows := slices.DeleteFunc(slices.Clone(old), func(r row) bool {
		return !slices.Contains(order, r.Job) || slices.ContainsFunc(fresh, func(f row) bool { return f.Job == r.Job })
	})
	rows = append(rows, fresh...)
	slices.SortStableFunc(rows, func(a, b row) int { return slices.Index(order, a.Job) - slices.Index(order, b.Job) })
	return rows
}

func mounts(ctx context.Context, plan *session.Plan, names []string) (map[string]string, error) {
	in := map[string]string{}
	for _, name := range names {
		dir, err := inputs.Fetch(ctx, name, plan.Inputs[name].Pin())
		if err != nil {
			return nil, err
		}
		in[name] = dir
	}
	return in, nil
}

func (b *bench) judged(ctx context.Context, task session.Task, t tool, in map[string]string, seed, script string, r *row) error {
	runs := 1
	if b.times {
		runs = timedRuns
	}
	var dir string
	for n := range runs {
		dir = fmt.Sprintf("%s-%s-%d", seed, r.Side, n)
		if err := os.CopyFS(dir, os.DirFS(seed)); err != nil {
			return err
		}
		ms, err := t.rewrite(ctx, in, dir, script)
		if err != nil {
			return err
		}
		r.MS = append(r.MS, ms)
	}
	if b.times {
		sorted := slices.Sorted(slices.Values(r.MS))
		r.Median = &sorted[len(sorted)/2]
	} else {
		r.MS = nil
	}
	if err := os.WriteFile(filepath.Join(dir, "reply.txt"), nil, 0o600); err != nil {
		return err
	}
	done, err := t.plan.Check(ctx, session.Containers, maps.Clone(in), task, dir)
	if err != nil {
		return err
	}
	if done.Broken != "" || len(done.Verdicts) == 0 {
		return fmt.Errorf("the check says nothing: %s\n%s", done.Broken, done.Output)
	}
	r.counted(done)
	if !r.Whole {
		fmt.Fprintf(os.Stderr, "%s with %s:\n%s", task.ID, r.Side, done.Output)
	}
	return nil
}

func (r *row) counted(done session.Checked) {
	r.Whole, r.Works = done.Correct(), true
	for _, v := range done.Verdicts {
		if v.Name != "every place" && v.Name != "nothing else" {
			r.Works = r.Works && v.Passed
		}
	}
	for _, c := range done.Counts {
		switch c.Name {
		case "right":
			r.Right, r.Places = ratio(c.Right, c.Of), c.Of
		case "missed":
			r.Missed = c.Right
		case "unclear":
			r.Unclear = c.Right
		case "elsewhere":
			r.Elsewhere = c.Right
		}
	}
}

func (t tool) rewrite(ctx context.Context, shared map[string]string, dir, script string) (int64, error) {
	if err := os.WriteFile(filepath.Join(dir, "rule.sh"), []byte(script), 0o600); err != nil {
		return 0, err
	}
	in, err := mounts(ctx, t.plan, t.arm.Inputs)
	if err != nil {
		return 0, err
	}
	maps.Copy(in, shared)
	env := maps.Clone(t.plan.Env)
	maps.Copy(env, t.arm.Env)
	box := sandbox.Box{Work: dir, Inputs: in, Path: slices.Concat(t.arm.Path, t.plan.Path), Env: env, Workdir: "/work/repo", Timeout: 5 * time.Minute}
	command := t.arm.Install + "\ncd /work/repo\nfrom=$(date +%s%N)\nsh -e /work/rule.sh >/work/said 2>&1\ncode=$?\nto=$(date +%s%N)\necho \"MS $(((to - from) / 1000000))\"\ntail -n 5 /work/said\nexit $code"
	ms, said := int64(0), []string{}
	code, err := session.Containers(ctx, box, command, func(_ time.Duration, line []byte) {
		text := strings.TrimSpace(string(line))
		if number, ok := strings.CutPrefix(text, "MS "); ok {
			ms, _ = strconv.ParseInt(number, 10, 64)
			return
		}
		said = append(said, text)
	})
	if err == nil && code != 0 {
		err = fmt.Errorf("the rule ended with exit code %d: %s", code, strings.Join(said, "\n"))
	}
	return ms, err
}

func ratio(a, b int) string { return fmt.Sprintf("%d/%d", a, b) }
