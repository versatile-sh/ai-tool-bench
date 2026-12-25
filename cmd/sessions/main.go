// Command sessions shows what a recording of real agent sessions would use, and records it when told to.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const usage = `usage: sessions <command> [flags]

  sizes    show what each size of the plan would use; starts nothing
  record   record one size; without --yes it only shows what would start
  look     check a recording of one size and say whether the size --next may start; starts nothing
  audit    check requests, phases and cache of the streams in --out, over all sides together; changes nothing
  judge    let the checks of the plan judge the saved work of a recording, for the first time or again; starts no session
  join     put recordings of one part into the new folder --out, each session with the proof that the plan would record it the same way now; starts no session
  publish  write a recording as a case of the benchmark; --size is the one it promises
  examples write the sessions that a page shows of a published case, chosen by their price, into its evidence folder

flags:
`

const unknownShare = "No one knows yet which share of the limits of a licence this is: read /usage before and after the pilot."

type options struct {
	command string
	plan    string
	part    string
	size    string
	model   string
	out     string
	licence bool
	key     bool
	yes     bool
	next    string
	cpus    string
	each    int
	longest time.Duration
	beside  string
	judge   string

	recorded string
	compare  bool
	readings []string
	as       string

	from      []string
	withdrawn bool

	study   string
	arms    []string
	changes []string
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Stdout, session.Containers)
	stop()
	switch {
	case errors.Is(err, flag.ErrHelp):
		os.Exit(2)
	case err != nil:
		fmt.Fprintln(os.Stderr, "stopped:", err)
		os.Exit(1)
	}
}

func parse(args []string, out io.Writer) (options, error) {
	var o options
	flags := flag.NewFlagSet("sessions", flag.ContinueOnError)
	flags.SetOutput(out)
	flags.StringVar(&o.plan, "plan", "sessions/plan.toml", "the plan, seen from the root of the repository")
	flags.StringVar(&o.part, "part", "", "one question of a plan that asks several, with a recording and a case of its own")
	flags.StringVar(&o.size, "size", "pilot", "the size to record")
	flags.StringVar(&o.model, "model", "", "a model of the plan; default is its first one")
	flags.StringVar(&o.out, "out", "", "folder of the recording; default .cache/sessions/<plan>-<model>, and a plan.toml is called like its folder")
	flags.BoolVar(&o.licence, "licence", false, "sign in with a Claude licence, which is also the default")
	flags.BoolVar(&o.key, "api-key", false, "sign in with an API key, which is charged for every token")
	flags.BoolVar(&o.yes, "yes", false, "really start the sessions")
	flags.StringVar(&o.next, "next", "normal", "with look: the size that would follow")
	flags.StringVar(&o.cpus, "processors", "", "with record and judge: use only these processors, such as 0,8,1,9. record starts a round as soon as each side has free ones and they are quiet. Default is one whole core for each session, and one round after the other")
	flags.IntVar(&o.each, "processors-each", 2, "with record and judge: how many processors a session gets, 1 or 2")
	flags.DurationVar(&o.longest, "longest-wait", 5*time.Minute, "with record: how long a round waits for a quiet computer; then it starts anyway and loses the times of its commands")
	flags.StringVar(&o.beside, "beside", "", "with record: what else runs on the machine, for the record")
	flags.StringVar(&o.judge, "judge", "now", "with record: now runs the hidden checks right after each session, later only keeps the work for sessions judge")
	flags.StringVar(&o.recorded, "recorded", "", "with judge and join: the commit of the recording; it proves that only checks changed since")
	flags.BoolVar(&o.compare, "compare", false, "with judge: judge every session, say how many verdicts differ, and save nothing")
	flags.Func("readings", "with publish: what the blind readers decided about answers and changes, from evals join; once for each file", more(&o.readings))
	flags.StringVar(&o.as, "as", "", "with publish: a name of your own for the case, so that a second recording stands beside the published one")
	flags.Func("from", "with join and examples: the folder of a recording; once for each", more(&o.from))
	flags.StringVar(&o.study, "case", "", "with examples: the published case")
	flags.Func("arm", "with examples: a side of the case that runs a tool; once for each", more(&o.arms))
	flags.Func("changes", "with examples: a side of --arm whose change to the code is kept too; once for each", more(&o.changes))
	flags.BoolVar(&o.withdrawn, "withdrawn", false, "with judge, look and publish: show the recording as it was planned first, with the jobs that were withdrawn since")
	flags.Usage = func() {
		fmt.Fprint(out, usage)
		flags.PrintDefaults()
	}
	if len(args) == 0 || !slices.Contains([]string{"sizes", "record", "look", "audit", "judge", "join", "publish", "examples"}, args[0]) {
		flags.Usage()
		return o, flag.ErrHelp
	}
	o.command = args[0]
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() > 0 {
		return o, flag.ErrHelp
	}
	if o.judge != "now" && o.judge != "later" {
		return o, fmt.Errorf("--judge is now or later, not %q", o.judge)
	}
	if o.licence && o.key {
		return o, errors.New("choose one sign-in: --licence or --api-key")
	}
	if o.withdrawn && !slices.Contains([]string{"judge", "look", "publish"}, o.command) {
		return o, errors.New("--withdrawn is for judge, look and publish")
	}
	if o.as != "" && o.command != "publish" {
		return o, errors.New("--as is for publish")
	}
	return o, nil
}

func run(ctx context.Context, args []string, out io.Writer, engine session.Engine) error {
	o, err := parse(args, out)
	if err != nil {
		return err
	}
	root, err := repo.Root()
	if err != nil {
		return err
	}
	if o.command == "audit" {
		return audit(o.out, out)
	}
	if o.command == "examples" {
		return examples(root, o, out)
	}
	if !filepath.IsAbs(o.plan) {
		o.plan = filepath.Join(root, o.plan)
	}
	plan, err := session.Load(ctx, o.plan, inputs.Fetch)
	if err != nil {
		return err
	}
	if o.withdrawn {
		if err := plan.TakeBack(); err != nil {
			return err
		}
	}
	if o.command == "sizes" && o.part == "" && len(plan.Parts) > 0 {
		return showParts(ctx, plan, o, out)
	}
	if err := o.choose(plan); err != nil {
		return err
	}
	if o.out == "" {
		o.out = filepath.Join(root, ".cache", "sessions", o.name(root)+strings.TrimSuffix("-"+o.part, "-")+"-"+plan.Model)
	}
	if o.command == "judge" {
		return judge(ctx, root, plan, o, engine, out)
	}
	if o.command == "join" {
		return join(ctx, root, plan, o, out)
	}
	size, ok := plan.Sizes[o.size]
	if o.command == "look" || o.command == "publish" {
		if !ok {
			return fmt.Errorf("the plan has no size %q", o.size)
		}
		return after(plan, size, o, filepath.Join(root, "cases"), out)
	}
	if err := show(plan, out); err != nil || o.command == "sizes" {
		return err
	}
	if !ok {
		return fmt.Errorf("the plan has no size %q", o.size)
	}
	if !o.yes {
		return fmt.Errorf("nothing was started; add --yes to record the size %s", o.size)
	}
	places, err := o.place(len(plan.Arms), out)
	if err != nil {
		return err
	}
	if err := sandbox.Prepare(ctx); err != nil {
		return err
	}
	recorder := session.Recorder{
		Plan: plan, Size: size, Out: o.out, Engine: engine, Fetch: inputs.Fetch, Lookup: os.LookupEnv, Log: out, Now: time.Now, Licence: o.licence, Key: o.key,
		Processors: o.cpus, Commit: version(ctx, root), Each: o.each, Beside: o.beside, Busy: session.Pressure, Places: places, LongestWait: o.longest, JudgeLater: o.judge == "later",
	}
	rec, err := recorder.Record(ctx)
	if rec != nil {
		fmt.Fprintf(out, "%d sessions are in %s, %d of them can be compared\n", len(rec.Sessions), o.out, len(rec.Comparable()))
	}
	return err
}

func more(list *[]string) func(string) error {
	return func(name string) error {
		*list = append(*list, name)
		return nil
	}
}

func (o *options) name(root string) string {
	folder, name := filepath.Split(o.plan)
	if name == "plan.toml" && filepath.Clean(folder) != filepath.Join(root, "sessions") {
		return filepath.Base(folder)
	}
	return strings.TrimSuffix(name, ".toml")
}

func (o *options) choose(plan *session.Plan) error {
	if err := plan.Choose(o.part); err != nil || o.model == "" {
		return err
	}
	return plan.Use(o.model)
}

func (o *options) place(sides int, out io.Writer) (places [][]string, err error) {
	sandbox.Limit(sides)
	chosen := o.cpus != ""
	if !chosen {
		o.cpus = sandbox.WholeCores(o.each)
	}
	if err := sandbox.Pin(o.cpus, o.each); err != nil {
		return nil, err
	}
	names, need := strings.Split(o.cpus, ","), sides*o.each
	switch {
	case chosen && len(names) < need:
		return nil, fmt.Errorf("--processors names %d, and %d sides with %d each need %d: two sessions on one processor slow each other down", len(names), sides, o.each, need)
	case chosen:
		places = slices.Collect(slices.Chunk(names, o.each))
	case len(names) < need:
		fmt.Fprintf(out, "this computer has %d processors and %d sides with %d each need %d, so sessions share them and most times will be left out\n", len(names), sides, o.each, need)
	}
	return places, nil
}

func version(ctx context.Context, root string) string {
	git := func(args ...string) (string, error) {
		out, err := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...).Output()
		return strings.TrimRight(string(out), "\n"), err
	}
	commit, err := git("rev-parse", "HEAD")
	if err != nil {
		return ""
	}
	changed, err := git("status", "--porcelain", "--", "go.mod", "cmd", "internal", "sessions")
	if err == nil && changed == "" {
		return commit
	}
	if err == nil && !slices.ContainsFunc(strings.Split(changed, "\n"), func(line string) bool { return line[1] != ' ' }) {
		if tree, err := git("write-tree"); err == nil {
			return "tree " + tree
		}
	}
	return commit + "+"
}

func judge(ctx context.Context, root string, plan *session.Plan, o options, engine session.Engine, out io.Writer) (err error) {
	if o.cpus == "" {
		o.cpus = sandbox.WholeCores(o.each)
	}
	if err := sandbox.Pin(o.cpus, o.each); err != nil {
		return err
	}
	j := session.Judging{
		Recorder: session.Recorder{Plan: plan, Out: o.out, Engine: engine, Fetch: inputs.Fetch, Lookup: os.LookupEnv, Now: time.Now, Commit: version(ctx, root)},
		AtOnce:   max(1, (strings.Count(o.cpus, ",")+1)/o.each), Compare: o.compare,
	}
	sandbox.Limit(j.AtOnce)
	if err := sandbox.Prepare(ctx); err != nil {
		return err
	}
	return asRecorded(ctx, root, o, func(then *session.Plan) error {
		j.Recorded = then
		done, err := j.Judge(ctx)
		return errors.Join(err, said(done, out))
	})
}

func said(done session.Judgement, out io.Writer) error {
	fmt.Fprintf(out, "%d sessions were judged, %d of them have another verdict than before\n", done.Judged, done.Changed)
	repriced(done.Repriced, out)
	for _, name := range slices.Sorted(maps.Keys(done.Answers)) {
		fmt.Fprintf(out, "%s: another answer in %d sessions\n", name, done.Answers[name])
	}
	if done.Unclear > 0 {
		fmt.Fprintf(out, "the checks could not judge %d of them; two readers have to do it before the recording is published: go run ./cmd/evals read -changes\n", done.Unclear)
	}
	if len(done.Problems) > 0 {
		return errors.New("the finished work of these sessions cannot be built again, so nobody knows whether it was right:\n  " + strings.Join(done.Problems, "\n  "))
	}
	return nil
}

func repriced(sessions int, out io.Writer) {
	fmt.Fprintf(out, "every price was counted again from the tokens: %d sessions have another one now\n", sessions)
}

func join(ctx context.Context, root string, plan *session.Plan, o options, out io.Writer) error {
	if len(o.from) == 0 {
		return errors.New("join needs the folder of each recording in --from")
	}
	return asRecorded(ctx, root, o, func(then *session.Plan) error {
		j := session.Joining{Recorder: session.Recorder{Plan: plan, Out: o.out, Lookup: os.LookupEnv}, Recorded: then, From: o.from}
		done, err := j.Join()
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%d sessions are in %s; the plan would record each of them the same way now\n", done.Sessions, o.out)
		for _, job := range slices.Sorted(maps.Keys(done.Withdrawn)) {
			fmt.Fprintf(out, "left out: %d sessions of %s, because that job was withdrawn\n", done.Withdrawn[job], job)
		}
		if done.Unjudged > 0 {
			fmt.Fprintf(out, "%d of them have the verdict of other checks than the ones of this plan; now run sessions judge on this folder\n", done.Unjudged)
		}
		return nil
	})
}

func asRecorded(ctx context.Context, root string, o options, use func(*session.Plan) error) error {
	if o.recorded == "" {
		return use(nil)
	}
	dir, err := os.MkdirTemp("", "aibench-recorded-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	then, err := planAt(ctx, root, dir, o)
	if err != nil {
		return err
	}
	return use(then)
}

func planAt(ctx context.Context, root, dir string, o options) (*session.Plan, error) {
	path, err := filepath.Rel(root, o.plan)
	if err != nil || !filepath.IsLocal(path) {
		return nil, fmt.Errorf("%s is not in this repository, so it has no earlier version", o.plan)
	}
	packed := filepath.Join(dir, "plan.tar")
	allPlansShareALib, _, _ := strings.Cut(filepath.ToSlash(filepath.Dir(path)), "/")
	said, err := exec.CommandContext(ctx, "git", "-C", root, "archive", "--format=tar", "--output="+packed, o.recorded, allPlansShareALib).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("the plan at %s cannot be read: %s", o.recorded, said)
	}
	if err := inputs.Unpack(packed, dir); err != nil {
		return nil, err
	}
	plan, err := session.Load(ctx, filepath.Join(dir, path), inputs.Fetch)
	if err != nil {
		return nil, err
	}
	return plan, o.choose(plan)
}

func examples(root string, o options, out io.Writer) error {
	if o.study == "" || len(o.arms) == 0 || len(o.from) != 1 {
		return errors.New("examples needs --case, --arm once for each tool and --from once")
	}
	found, err := session.ExamplesOf(root, o.study, o.arms, o.changes, session.StreamCalls(o.from[0]))
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(found, "", " ")
	if err != nil {
		return err
	}
	path := filepath.Join(root, "results", "evidence", o.study, session.ExamplesFile)
	if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, append(raw, '\n'), 0o600)); err != nil {
		return err
	}
	for _, tool := range found.Tools {
		for _, pair := range tool.Pairs {
			fmt.Fprintf(out, "%s: %s, run %d, %s\n", tool.Tool, pair.Job, pair.Run, strings.Join(pair.ChosenAs, " and "))
		}
	}
	fmt.Fprintln(out, "written", path)
	return nil
}

func audit(dir string, out io.Writer) error {
	if dir == "" {
		return errors.New("audit needs the folder of a recording in --out")
	}
	a, err := session.AuditFolder(dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%d sessions, %d requests, %d of them with reasoning\n", a.Sessions, a.Requests, a.ThinkingCalls)
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	for _, one := range []struct {
		name string
		ms   int64
	}{
		{"waiting for the first token", a.Phases.WaitingMS}, {"the model at work", a.Phases.WorkingMS}, {"tools", a.Phases.ToolMS}, {"rest", a.Phases.RestMS}, {"total", a.TotalMS},
	} {
		fmt.Fprintf(table, "%s\t%.1f s\t%.1f%%\n", one.name, float64(one.ms)/1000, 100*float64(one.ms)/float64(max(1, a.TotalMS)))
	}
	if err := table.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(out, "time with the model: %.1f s derived, %.1f s reported by the agent\n", float64(a.AnswerMS)/1000, float64(a.ModelMS)/1000)
	fmt.Fprintf(out, "reasoning: at most %.1f s of that work, %.1f s on the clock of the recorder\n", float64(a.Phases.ThinkingMS)/1000, float64(a.RecorderThinkingMS)/1000)
	fmt.Fprintf(out, "right after reasoning, %d of %d texts and %d of %d calls of tools came at once, within 50 ms: their writing is in the time of the reasoning\n", a.Texts.AtOnce, a.Texts.All, a.Calls.AtOnce, a.Calls.All)
	fmt.Fprintf(out, "%d notes for the person came in the form of reasoning and do not count as reasoning\n", a.Notes)
	f := a.Forecast
	fmt.Fprintf(out, "cache: %d of %d requests as expected, %d expected to find the whole beginning and %d not; %d found more than their session stored\n", f.Agreed, f.Kept+f.Broken, f.Kept, f.Broken, f.More)
	for _, reason := range slices.Sorted(maps.Keys(a.Reasons)) {
		fmt.Fprintf(out, "broken: %d, %s\n", a.Reasons[reason], reason)
	}
	fmt.Fprintf(out, "%d sessions began with text that another session had stored\n%s\n", a.Borrowed, a.Asked())
	if len(a.Problems) > 0 {
		return errors.New("the streams do not agree: " + strings.Join(a.Problems, "\n  "))
	}
	return nil
}

func after(plan *session.Plan, size session.Size, o options, cases string, out io.Writer) error {
	rec, err := plan.Read(o.out)
	if err != nil {
		return err
	}
	repriced(rec.Repriced, out)
	part := o.part
	if o.withdrawn {
		plan.OnlyRecorded(rec)
		if part != "" {
			part += "-with-withdrawn"
		}
	}
	declared := session.Declared(o.plan, part)
	if o.command == "publish" {
		publication := session.Publication{Plan: plan, Size: size, Declared: declared, Cases: cases, Root: filepath.Dir(cases), From: o.out, Readings: o.readings, As: o.as}
		if done, err := publication.Finished(rec); err != nil || !done {
			if err != nil {
				return err
			}
			path, err := publication.Progress(rec, filepath.Join(filepath.Dir(cases), "results", "progress"))
			if err == nil {
				fmt.Fprintf(out, "the recording is not finished, so no side is shown; %s says how far it is\n", path)
			}
			return err
		}
		id, err := publication.Write(rec)
		if err == nil {
			fmt.Fprintf(out, "cases/%s is written; now: go run ./cmd/aibench run %s\n", id, id)
		}
		return err
	}
	next, ok := plan.Sizes[o.next]
	if !ok {
		return fmt.Errorf("the plan has no size %q", o.next)
	}
	shell, err := session.Shell(declared)
	if err != nil {
		return err
	}
	l := plan.Look(rec, size, next, shell)
	fmt.Fprintf(out, "%d sessions, %d of %d can be compared\n", l.Sessions, l.Comparable, l.Expected)
	fmt.Fprintf(out, "$%.3f for each session at list price; the size %s would need about $%.0f and stops at $%.0f\n", l.MeanUSD, o.next, l.AtMean, l.MostUSD)
	for _, note := range l.Notes {
		fmt.Fprintln(out, "note:", note)
	}
	if err := l.Err(); err != nil {
		return err
	}
	fmt.Fprintln(out, "nothing here speaks against the next size; read /usage as well")
	return nil
}

func showParts(ctx context.Context, plan *session.Plan, o options, out io.Writer) error {
	for _, part := range plan.Parts {
		one, err := session.Load(ctx, o.plan, inputs.Fetch)
		if err != nil {
			return err
		}
		o.part = part.Name
		if err := o.choose(one); err != nil {
			return err
		}
		fmt.Fprintf(out, "%s: ", part.Name)
		if err := show(one, out); err != nil {
			return err
		}
	}
	return nil
}

func show(plan *session.Plan, out io.Writer) error {
	fmt.Fprintf(out, "%s\n\n", plan.Model)
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "size\tsessions\tper arm\ttokens\thours\tlist price\tstops at")
	for _, o := range plan.Offers() {
		tokens := float64(o.Tokens.Input+o.Tokens.CacheWrite5m+o.Tokens.CacheWrite1h+o.Tokens.CacheRead+o.Tokens.Output) / 1e6
		fmt.Fprintf(table, "%s\t%d\t%d\t%.1f million\t%.1f\t$%.2f\t$%.2f\n", o.Name, o.Sessions, o.PerArm, tokens, o.Time.Hours(), o.ListUSD, o.MostUSD)
	}
	if err := table.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintf(out, "\nEstimates, not measurements. List price: %s.\n%s\n", session.ListPrice, unknownShare)
	return err
}
