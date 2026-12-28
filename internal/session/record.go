package session

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/versatile-sh/ai-tool-bench/internal/earlier"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	startLine   = `{"aibench":"start"}`
	homeDir     = "/home/dev"
	sayExit     = `printf '\n{"aibench":"exit","code":%d}\n' $?` + "\n"
	exitTime    = 124
	exitKilled  = 137
	neverReady  = 75
	networkLost = "no request reached the model any more"
	goneLine    = "aibench-gone"

	startBeside = `alone="env -u %s -u PROMPT -u MODEL -u MAX_USD -u AGENT -u BESIDE -u READY" ready=$READY looks=0
$alone sh -c "$BESIDE" </dev/null >/tmp/beside.log 2>&1 &
until $alone sh -c "$ready" </dev/null >/dev/null 2>&1; do
  looks=$((looks + 1))
  [ $looks -lt 300 ] || { tail -n 20 /tmp/beside.log; exit %d; }
  sleep 0.1
done
rm /tmp/beside.log
unset BESIDE READY
`
	sayGone = `$alone sh -c "$ready" </dev/null >/dev/null 2>&1 || echo ` + goneLine + "\n"
)

// ErrBudget stops a recording before the next group of sessions could pass the limit.
var ErrBudget = errors.New("the budget does not cover the next group of sessions")

// ErrLimit stops a recording when the plan of the account has no more room, or when it starts to use paid credits.
var ErrLimit = errors.New("a limit of the account is reached; continue later with the same command")

// ErrModel stops a recording when another model answered than the one the plan names.
var ErrModel = errors.New("another model answered than the one that was asked for")

// ErrAPI stops a recording when a whole group failed at the API, so the limit is not spent on errors.
var ErrAPI = errors.New("every session of the group failed at the API")

// ErrGate stops a recording when the only way out of its sessions has ended.
var ErrGate = errors.New("the gate to the model has ended, so no session of the running rounds counts; continue with the same command")

var errInstall = errors.New("installing")

// Engine runs one command in one new container and hands over each line of its output.
type Engine func(ctx context.Context, box sandbox.Box, command string, line func(at time.Duration, raw []byte)) (int, error)

// Containers is the Engine that uses the pinned image.
func Containers(ctx context.Context, box sandbox.Box, command string, line func(at time.Duration, raw []byte)) (int, error) {
	return box.Stream(ctx, command, line)
}

// Recorder records the sessions of a plan into a folder.
type Recorder struct {
	Plan    *Plan
	Size    Size
	Out     string
	Engine  Engine
	Fetch   Fetch
	Lookup  func(string) (string, bool)
	Log     io.Writer
	Now     func() time.Time
	Offline bool
	// Licence and Key choose the sign-in; neither means the licence, and both are refused.
	Licence bool
	Key     bool
	// Processors, Commit and Beside go into the record: where the containers ran, from which version, and what else the machine did.
	Processors string
	Commit     string
	Beside     string
	// Busy says how busy the computer is, in percent, right before a round; see Pressure. With Places nobody asks it.
	Busy func(context.Context) (float64, error)
	// Places has the processors of each place for one session. A round starts as soon as each side has a free place and
	// WorkOn finds its processors quiet, so several rounds run side by side. Without Places they follow each other.
	Places [][]string
	// JudgeLater keeps the work and the reply of each session and runs no check; Judging gives the verdicts.
	JudgeLater bool
	// LongestWait is how long a round waits for a quiet computer; then it starts anyway and loses its times.
	LongestWait time.Duration
	// LookAgain is the pause between two looks at a busy computer; zero means ten seconds.
	LookAgain time.Duration
	// Each is how many processors a session gets; one job has the same number in all its sessions of a folder.
	Each int

	pass   string
	guard  *Guard
	rec    *Recording
	mu     sync.Mutex
	inputs map[string]string
	seeds  map[string]start
	making singleflight.Group
	temp   string
	gaveUp bool
	prints prints
	gate   *sandbox.Gate
	gone   <-chan struct{}

	free      chan []string
	failed    []error
	preparing int
	running   int
	workOn    func([]string) func(context.Context) (float64, error)
}

type cell struct {
	before  float64
	busy    bool
	task    Task
	asked   *Asked
	arm     Arm
	run     int
	attempt int
	order   int
	// installs counts the tries, because a crowded computer can cut one off.
	installs int
	work     string
	seed     string
	delay    time.Duration
	since    string
	is       Versions
	// owner is the arm of the first session, which a second one can run without.
	owner string
	talk  *talk
}

type start struct{ dir, base string }

// Record runs every session that has no usable row yet and saves after each one.
func (r *Recorder) Record(ctx context.Context) (rec *Recording, err error) {
	if err := r.fitsTogether(); err != nil {
		return nil, err
	}
	if err := r.signIn(); err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			err = &safeError{r.guard.Redact(err.Error()), err}
		}
	}()
	release, err := takeFolder(r.Out)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, release()) }()
	if r.prints, err = r.Plan.prints(); err != nil {
		return nil, err
	}
	if r.rec, err = open(r.file(), r.Plan.Part, r.prints, r.JudgeLater); err != nil {
		return nil, err
	}
	if err := r.sameShare(); err != nil {
		return nil, err
	}
	if err := r.describe(); err != nil {
		return nil, err
	}
	if err := saysItsWaits(ctx, r.Engine); err != nil {
		return nil, err
	}
	if len(r.Plan.Reach) > 0 && !r.Offline {
		if r.gate, err = sandbox.OpenGate(ctx, r.Plan.Reach...); err != nil {
			return nil, err
		}
		defer func() { err = errors.Join(err, r.gate.Close(ctx)) }()
		r.gone = r.gate.Gone()
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		select {
		case <-r.gone:
			stop()
		case <-ctx.Done():
		}
	}()
	r.rec.Starts = append(r.rec.Starts, Opening{Since: r.Now().UTC().Format(time.RFC3339), Processors: r.Processors, Commit: r.Commit, Beside: r.Beside})
	if r.temp, err = os.MkdirTemp("", "aibench-sessions-"); err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(r.temp)) }()
	r.inputs, r.seeds = map[string]string{}, map[string]start{}
	return r.rec, r.rounds(ctx)
}

func (r *Recorder) fitsTogether() error {
	if r.Busy == nil && len(r.Places) == 0 {
		return errors.New("a recorder must know how busy the computer is")
	}
	if n := len(r.Places); n > 0 && n < len(r.Plan.Arms) {
		return fmt.Errorf("%d places are too few for the %d sides of a round", n, len(r.Plan.Arms))
	}
	for _, task := range r.Plan.Work(r.Size) {
		if own := r.Size.RunsOf[task.ID]; own > len(task.Requests) {
			return fmt.Errorf("the size asks for %d runs of %s, each in its own words, and the job has %d wordings", own, task.ID, len(task.Requests))
		}
		for run := range r.Size.RunsFor(task.ID) {
			if asked, _ := task.asked(run + 1); asked.Prompt == "" {
				return fmt.Errorf("the job %s has no request yet for the style that run %d asks for", task.ID, run+1)
			}
		}
		if err := r.Plan.afterItsTalk(task); err != nil {
			return err
		}
		if r.JudgeLater && len(task.Second) > 0 {
			return fmt.Errorf("the job %s has a second session, and only the work of a first one can be judged later", task.ID)
		}
	}
	return nil
}

func (p *Plan) afterItsTalk(t Task) error {
	switch {
	case !t.has(earlier.File):
		return nil
	case !t.has(filepath.Join(earlier.Folder, earlier.Kept)):
		return fmt.Errorf("the talk before the job %s is not recorded yet; go run ./cmd/earlier does that", t.ID)
	}
	return earlier.Check(t.Dir, p.Model, p.AgentRelease)
}

func (r *Recorder) most(cells []*cell) float64 {
	return float64(len(cells)*cells[0].task.sessions()) * r.Plan.MaxSessionUSD
}

func (r *Recorder) signIn() error {
	if r.Licence && r.Key {
		return errors.New("choose one sign-in: the licence or the API key, not both")
	}
	names := r.Plan.SignIn
	r.pass = names.Licence
	if r.Key {
		r.pass = names.Key
	}
	var err error
	r.guard, err = NewGuard(append(r.secrets(), r.pass), r.Lookup)
	return err
}

func (r *Recorder) secrets() []string {
	names := r.Plan.SignIn
	return slices.DeleteFunc(append([]string{names.Licence, names.Key}, names.Never...), func(name string) bool {
		value, _ := r.Lookup(name)
		return name == r.pass || len(value) < shortestSecret
	})
}

type safeError struct {
	text string
	err  error
}

func (e *safeError) Error() string        { return e.text }
func (e *safeError) Is(target error) bool { return errors.Is(e.err, target) }

func (r *Recorder) file() string { return filepath.Join(r.Out, sessionsFile) }

func (r *Recorder) sameShare() error {
	for _, task := range r.Plan.Work(r.Size) {
		at := slices.IndexFunc(r.rec.Sessions, func(row Row) bool { return row.Task == task.ID && row.Processors != r.Each })
		for run := 1; at >= 0 && run <= r.Size.RunsFor(task.ID); run++ {
			if _, done := r.rec.blocks(task.ID, run); !done {
				return fmt.Errorf("the sessions of %s had %d processors each, not %d; go on with that number or use a new folder", task.ID, r.rec.Sessions[at].Processors, r.Each)
			}
		}
	}
	return nil
}

func (r *Recorder) describe() error {
	kind := withLicence
	if r.Key {
		kind = withKey
	}
	if r.rec.SignIn != "" && r.rec.SignIn != kind {
		return fmt.Errorf("the recording began with the sign-in %s; use a new folder for %s", r.rec.SignIn, kind)
	}
	r.rec.SignIn, r.rec.Dollars = kind, ListPrice
	r.rec.Image, r.rec.Adapter, r.rec.Model, r.rec.Agent = sandbox.Image, r.Plan.Adapter, r.Plan.Model, r.Plan.Agent
	r.rec.Inputs = map[string]result.Input{}
	for name, in := range r.Plan.Inputs {
		r.rec.Inputs[name] = in.Pin()
	}
	for _, task := range r.Plan.Work(r.Size) {
		r.rec.Tasks.Set(task.ID, TaskText{Group: task.Group, Origin: task.Origin, Prompt: task.Prompt, Requests: task.Requests, Person: task.Person, Second: task.Second})
	}
	for _, arm := range r.Plan.Arms {
		r.rec.Commands.Set(arm.Name, ArmCommands{Install: arm.Install, Flags: arm.Flags, Beside: arm.Beside, Ready: arm.Ready, PromptPrefix: arm.PromptPrefix, PromptSuffix: arm.PromptSuffix, Env: arm.Env})
	}
	return nil
}

func (r *Recorder) block(task Task, run int) []*cell {
	n, done := r.rec.blocks(task.ID, run)
	if done {
		return nil
	}
	task, asked := task.asked(run)
	cells := []*cell{}
	for i, arm := range r.Plan.shuffled(task.ID, run, n+1) {
		cells = append(cells, &cell{task: task, asked: asked, arm: arm, owner: arm.Name, run: run, attempt: n + 1, order: i + 1})
	}
	return cells
}

func (p *Plan) shuffled(task string, run, attempt int) []Arm {
	arms := slices.Clone(p.Arms)
	seed := sha256.Sum256(fmt.Appendf(nil, "%s/%s/%d/%d", p.OrderSeed, task, run, attempt))
	rand.New(rand.NewChaCha8(seed)).Shuffle(len(arms), func(i, j int) { arms[i], arms[j] = arms[j], arms[i] })
	return arms
}

func (r *Recorder) mounts(ctx context.Context, names []string) (map[string]string, error) {
	out := map[string]string{}
	for _, name := range names {
		dir, err := once(r, r.inputs, name, func() (string, error) { return r.Fetch(ctx, name, r.Plan.Inputs[name].Pin()) })
		if err != nil {
			return nil, err
		}
		out[name] = dir
	}
	return out, nil
}

func (r *Recorder) seed(ctx context.Context, task Task) (start, error) {
	from, err := r.library(ctx, task)
	if err != nil || !task.has(startPatch) {
		return from, err
	}
	return once(r, r.seeds, task.ID+"/", func() (start, error) {
		out := start{dir: filepath.Join(r.temp, "start-"+task.ID)}
		err := copyTree(from.dir, out.dir)
		if err == nil {
			out.base, err = r.begin(ctx, task, out.dir, applyStart)
		}
		return out, err
	})
}

func (r *Recorder) library(ctx context.Context, task Task) (start, error) {
	tools, err := r.mounts(ctx, r.Plan.CheckInputs)
	if err != nil {
		return start{}, err
	}
	source := ""
	if task.Repo != "" {
		in, err := r.mounts(ctx, []string{task.Repo})
		if err != nil {
			return start{}, err
		}
		source = in[task.Repo]
	}
	return once(r, r.seeds, task.Repo, func() (start, error) {
		out := start{dir: filepath.Join(r.temp, "seed-"+task.Repo)}
		return out, r.Plan.Workspace(ctx, r.on(task.together), tools, source, out.dir)
	})
}

const firstCommit = `set -e
cd /work/repo
git init -q -b main .
git config user.name developer
git config user.email developer@example.com
git add -A -f
export GIT_AUTHOR_DATE="2026-01-01T00:00:00Z" GIT_COMMITTER_DATE="2026-01-01T00:00:00Z"
git commit -q --allow-empty -m Start
`

// Workspace copies the files of a pinned repository into dir/repo, as a repository with a single commit,
// and lets the plan prepare what every session of that repository starts with.
func (p *Plan) Workspace(ctx context.Context, engine Engine, tools map[string]string, source, dir string) error {
	work := filepath.Join(dir, "repo")
	if err := os.MkdirAll(work, 0o755); err != nil {
		return err
	}
	if source != "" {
		if err := copyTree(source, work, ".git"); err != nil {
			return err
		}
	}
	box := sandbox.Box{Work: dir, Inputs: tools, Path: p.Path, Env: p.Env, Timeout: unhurried}
	return must(engine(ctx, box, firstCommit+p.Prepare, func(time.Duration, []byte) {}))
}

func must(code int, err error) error {
	if err == nil && code != 0 {
		err = fmt.Errorf("a preparation step ended with exit code %d", code)
	}
	return err
}

func (r *Recorder) box(ctx context.Context, c *cell) (sandbox.Box, error) {
	names := append(slices.Clone(r.Plan.AgentInputs), c.arm.Inputs...)
	in, err := r.mounts(ctx, names)
	if err != nil {
		return sandbox.Box{}, err
	}
	if c.arm.Folder != "" {
		if in[c.arm.Folder], err = filepath.Abs(filepath.Join(r.Plan.Dir, c.arm.Folder)); err != nil {
			return sandbox.Box{}, err
		}
	}
	env := maps.Clone(r.Plan.Env)
	if env == nil {
		env = map[string]string{}
	}
	maps.Copy(env, c.arm.Env)
	path := slices.Concat(c.arm.Path, r.Plan.Path)
	for _, name := range r.Plan.AgentInputs {
		path = append(path, "/inputs/"+name)
	}
	return sandbox.Box{Inputs: in, Path: path, Work: c.work, Env: env}, nil
}

const mostInstalls = 5

func (r *Recorder) install(ctx context.Context, c *cell, seed string) error {
	for {
		c.installs++
		err := r.installOnce(ctx, c, seed)
		if !errors.Is(err, errInstall) || c.installs == mostInstalls || ctx.Err() != nil {
			return err
		}
		r.mu.Lock()
		fmt.Fprintf(r.Log, "%s %s run %d: try %d to install failed: %v\n", c.task.ID, c.owner, c.run, c.installs, err)
		r.mu.Unlock()
		if err := os.RemoveAll(c.work); err != nil {
			return err
		}
	}
}

func (r *Recorder) installOnce(ctx context.Context, c *cell, seed string) error {
	c.work = filepath.Join(r.temp, fmt.Sprintf("%s-%s-%d-%d", c.task.ID, c.owner, c.run, c.attempt))
	if c.task.part > 0 {
		c.work += fmt.Sprintf("-second-%d", c.task.part)
	}
	c.seed = seed
	if err := copyTree(seed, c.work); err != nil {
		return err
	}
	box, err := r.box(ctx, c)
	if err != nil {
		return err
	}
	maps.Copy(box.Env, c.task.Env)
	box.Timeout = unhurried
	if c.task.has(filepath.Join(earlier.Folder, earlier.Kept)) {
		box.Inputs[earlier.Folder] = filepath.Join(c.task.Dir, earlier.Folder)
		maps.Copy(box.Env, map[string]string{"TALK": r.Plan.Talk, "MODEL": r.Plan.Model, "MAX_USD": r.Plan.maxUSD()})
	}
	command := "set -e\ncd /work/repo\n( " + orTrue(r.Plan.AgentVersion) + " ) | sed 's/^/agent /'\n"
	command += "( " + orTrue(c.arm.Install) + "\n) >/tmp/install.log 2>&1 || { sed 's/^/log /' /tmp/install.log; exit 1; }\n"
	command += "( " + orTrue(c.arm.Version) + "\n) | sed 's/^/arm /'\nmkdir /work/home\ncp -a " + homeDir + "/. /work/home/\n"
	said := map[string][]string{}
	code, err := r.on(c.task.place)(ctx, box, command, func(_ time.Duration, raw []byte) {
		what, text, _ := strings.Cut(string(raw), " ")
		said[what] = append(said[what], text)
	})
	if err != nil || code != 0 {
		return fmt.Errorf("%w: %s ended with exit code %d: %w", errInstall, c.arm.Name, code, errors.Join(err, errors.New(strings.Join(said["log"], "\n"))))
	}
	c.is = Versions{strings.Join(said["agent"], "\n"), strings.Join(said["arm"], "\n")}
	for _, v := range [][3]string{{"the agent", c.is.Agent, r.Plan.AgentRelease}, {c.arm.Name, c.is.Tool, c.arm.Release}} {
		if !release(v[1], v[2]) {
			return fmt.Errorf("%s says %q, the plan asks for the release %s", v[0], v[1], v[2])
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for name, key := range map[string]string{"agent": "agent", "arm": c.arm.Name} {
		text := strings.Join(said[name], "\n")
		if old, seen := r.rec.Versions.Get(key); seen && old != text {
			return fmt.Errorf("the version of %s changed from %q to %q", key, old, text)
		}
		if text != "" {
			r.rec.Versions.Set(key, text)
		}
	}
	return nil
}

func release(said, want string) bool {
	return want == "" || slices.ContainsFunc(strings.Fields(said), func(word string) bool { return strings.TrimPrefix(word, "v") == want })
}

func orTrue(command string) string {
	if strings.TrimSpace(command) == "" {
		return "true"
	}
	return command
}

func (r *Recorder) session(ctx context.Context, c *cell) (Row, error) {
	row := Row{Part: c.task.part, Task: c.task.ID, Arm: c.owner, Group: c.task.Group, Library: c.task.Repo, Request: c.asked, Versions: c.is, Run: c.run, Attempt: c.attempt, StartOrder: c.order, TogetherSince: c.since, Start: len(r.rec.Starts), Processors: r.Each, BusyBefore: &c.before, StartedBusy: c.busy}
	if c.installs > 1 {
		row.Installs = c.installs
	}
	if row.print(r.prints); c.task.part > 0 {
		row.Side = c.arm.Name
	}
	if r.JudgeLater {
		row.CheckSettings = ""
	}
	if err := r.agent(ctx, c, &row); err != nil || row.Status.Repeat() {
		return row, err
	}
	if err := writeBelow(c.work, replyFile, []byte(row.Reply)); err != nil {
		return row, err
	}
	if err := c.writeReplies(); err != nil {
		return row, err
	}
	later, err := r.handOver(ctx, c)
	if err != nil {
		return row, err
	}
	if r.JudgeLater {
		if done, err := r.Plan.changes(ctx, r.on(c.task.place), c.task, c.work); err != nil || done.whole() || !c.task.hasCheck() {
			return row, errors.Join(err, row.keepWork(r.guard, r.Out, done))
		}
	}
	if err := r.check(ctx, c, &row); err != nil {
		return row, err
	}
	return row, r.continueWith(ctx, later, &row)
}

func (r *Recorder) agent(ctx context.Context, c *cell, row *Row) (opened error) {
	box, err := r.box(ctx, c)
	if err != nil {
		return err
	}
	limit := r.Plan.SessionTimeout.Duration
	box.PassEnv, box.Network, box.Gate, box.Timeout = []string{r.pass}, !r.Offline, r.gate, limit+time.Minute
	prompt, agent, input := strings.TrimSpace(c.task.Prompt), r.Plan.Agent, "</dev/null "
	if c.task.part == 0 {
		prompt = c.arm.PromptPrefix + prompt + c.arm.PromptSuffix
	}
	if c.task.Person != nil || len(c.task.Then) > 0 {
		if c.talk, err = newTalk(c.task.person(), c.task.Then, speakers[r.Plan.Adapter], prompt); err != nil {
			return err
		}
		defer c.talk.close()
		box.Stdin, agent, input = c.talk.out, r.Plan.Talk, ""
	}
	box.Env["PROMPT"] = noOption(prompt)
	box.Env["MODEL"] = r.Plan.Model
	box.Env["MAX_USD"] = r.Plan.maxUSD()
	box.Env["AGENT"] = "PROMPT=$1 MODEL=$2 MAX_USD=$3\n" + strings.TrimSpace(agent) + " " + c.arm.Flags
	command := fmt.Sprintf("find /work/home -mindepth 1 -maxdepth 1 -exec cp -a -t %s {} + && rm -rf /work/home && cd /work/repo || exit 1\n", homeDir)
	if c.arm.Beside != "" {
		box.Env["BESIDE"], box.Env["READY"] = c.arm.Beside, c.arm.Ready
		command += fmt.Sprintf(startBeside, r.pass, neverReady)
	}
	command += fmt.Sprintf("%swaits\necho '%s'\n", sayWaits, startLine)
	command += fmt.Sprintf("timeout -k 2 %.3f env -u PROMPT -u MODEL -u MAX_USD -u AGENT ", limit.Seconds())
	command += `sh -c "$AGENT" agent "$PROMPT" "$MODEL" "$MAX_USD" ` + input + "2>/work/stderr\n"
	command += sayExit + "waits || :\n" + r.Plan.sayLoaded(c.arm)
	if c.arm.Reached != "" {
		command += "( " + c.arm.Reached + "\n) >/dev/null 2>&1 && echo '" + reachedLine + "'\n"
	}
	if c.arm.Beside != "" {
		command += sayGone
	}
	if c.arm.Door != "" {
		closed, err := r.door(ctx, c, &box)
		if err != nil {
			return err
		}
		defer func() { opened = errors.Join(opened, closed()) }()
	}
	return r.watch(ctx, row, c, box, command)
}

func (p *Plan) maxUSD() string { return strconv.FormatFloat(p.MaxSessionUSD, 'f', -1, 64) }

func noOption(request string) string {
	if strings.HasPrefix(request, "-") {
		return " " + request
	}
	return request
}

func (r *Recorder) watch(ctx context.Context, row *Row, c *cell, box sandbox.Box, command string) error {
	var lines, early [][]byte
	events, zero, wall, last, exit := []Event{}, time.Duration(-1), time.Duration(-1), time.Duration(0), 0
	read, before, after := adapters[r.Plan.Adapter], waits{}, waits{}
	code, err := r.on(c.task.place)(ctx, box, command, func(at time.Duration, raw []byte) {
		if zero < 0 {
			if string(raw) == startLine {
				zero = at
			}
			before.hear(raw)
			early = append(early, bytes.Clone(raw))
			return
		}
		if last = at - zero; len(raw) == 0 {
			return
		}
		if n, ok := exitCode(raw); ok {
			exit, wall = n, at-zero
			return
		}
		if wall >= 0 {
			if string(raw) == reachedLine {
				row.Reached = new(true)
				return
			}
			name, ok := loadedSkill(raw)
			if !ok {
				after.hear(raw)
				row.BesideGone = row.BesideGone || string(raw) == goneLine
				return
			}
			row.SkillsLoaded = append(row.SkillsLoaded, name)
		}
		lines = append(lines, append(bytes.Clone(raw), '\n'))
		for _, e := range read(raw) {
			e.At = (at - zero).Milliseconds()
			events = append(events, e)
			if c.talk != nil {
				c.talk.hear(e)
			}
		}
	})
	if c.talk != nil {
		err = errors.Join(err, c.talk.err)
	}
	if zero < 0 && code == neverReady {
		return fmt.Errorf("what runs beside the agent of %s was not ready in time:\n%s", c.arm.Name, bytes.Join(early, []byte("\n")))
	}
	cut := err != nil && zero >= 0 && r.cut()
	if cut {
		code, err, wall = 0, nil, max(wall, last)
	}
	if err := must(code, err); err != nil {
		return err
	}
	if zero < 0 || wall < 0 {
		return fmt.Errorf("the agent of %s never started or never stopped", c.arm.Name)
	}
	row.Wait = before.until(after)
	if c.arm.Reached != "" && row.Reached == nil {
		row.Reached = new(false)
	}
	summary := Summarise(events, wall.Milliseconds())
	summary.Lost = summary.Lost || cut
	r.fill(row, c, summary, exit)
	if err := row.keepStream(r.guard, r.Out, withoutGPL(c.arm.ClosedTexts, lines)); err != nil || row.Status == Withheld || c.talk == nil {
		return err
	}
	return row.keepDialogue(r.guard, r.Out, c.talk)
}

func (r *Recorder) fill(row *Row, c *cell, s Summary, code int) {
	row.Timeline, row.PlanLimit, row.Answered, row.Loaded = s.Timeline, s.Limit, s.Answered, s.Setup
	row.count(s.Models)
	row.Skills = s.Skills
	if c.arm.Skill != "" {
		row.Started = new(slices.Contains(row.SkillsLoaded, c.arm.Skill))
	}
	row.BorrowedTokens = s.First.CacheRead
	if row.CostUSD = r.Plan.dollars(s.Models); row.CostUSD != nil {
		row.ChargedUSD = *row.CostUSD
	}
	late := code == exitTime || (code == exitKilled && s.WallMS >= r.Plan.SessionTimeout.Milliseconds())
	if row.Status, row.Detail = status(s.Final, code, late); s.Lost {
		row.Status, row.Detail = APIError, networkLost
	}
	if name := r.stranger(s); name != "" {
		row.Status, row.Detail = OtherModel, name+" answered, "+r.Plan.Model+" was asked for"
	}
	if s.Final != nil {
		row.Reply, row.ReportedCostUSD = r.guard.Redact(s.Final.Reply), s.Final.CostUSD
		row.Refusals = s.Final.Refusals
		if s.Final.CostUSD != nil {
			row.ChargedUSD = max(row.ChargedUSD, *s.Final.CostUSD)
		}
	}
	if !s.Lost && (s.Final == nil || row.CostUSD == nil) {
		row.ChargedUSD = max(row.ChargedUSD, r.Plan.MaxSessionUSD)
	}
	row.Finished = row.Status == Ended
	if !row.Finished {
		if raw, err := readBelow(c.work, "stderr"); err == nil && len(raw) > 0 {
			row.Detail += ": " + r.guard.Redact(string(raw[max(0, len(raw)-500):]))
		}
	}
}

func (r *Recorder) stranger(s Summary) string {
	if s.Final != nil && s.Final.OK && s.Steps > 0 && len(s.Answered) == 0 {
		return "a model without a name"
	}
	for _, name := range s.Answered {
		if name != r.Plan.Model {
			return name
		}
	}
	for name := range s.Models {
		if _, known := r.Plan.Prices[name]; !known {
			return name
		}
	}
	return ""
}

func status(final *Final, code int, late bool) (kind Status, detail string) {
	switch {
	case late:
		return TimedOut, "stopped at the time limit"
	case final == nil:
		return AgentError, fmt.Sprintf("no final event, exit code %d", code)
	case final.APIStatus == http.StatusTooManyRequests:
		return RateLimit, "HTTP 429"
	case final.APIStatus != 0:
		return APIError, "HTTP " + strconv.Itoa(final.APIStatus)
	case !final.OK || code != 0:
		return AgentError, fmt.Sprintf("%s, exit code %d", final.Reason, code)
	}
	return Ended, ""
}

func (r *Recorder) check(ctx context.Context, c *cell, row *Row) error {
	done, err := r.verdict(ctx, c)
	if err != nil {
		return err
	}
	row.CheckSettings = r.prints.checks[row.Task]
	return row.keepCheck(r.guard, r.Out, done)
}

func (r *Recorder) verdict(ctx context.Context, c *cell) (Checked, error) {
	in, err := r.mounts(ctx, r.Plan.CheckInputs)
	if err != nil {
		return Checked{}, err
	}
	if c.task.Repo != "" {
		source, err := r.mounts(ctx, []string{c.task.Repo})
		if err != nil {
			return Checked{}, err
		}
		in["source"] = source[c.task.Repo]
	}
	if err := fresh(c.seed, c.work); err != nil {
		return Checked{}, err
	}
	return r.Plan.Check(ctx, r.on(c.task.place), in, c.task, c.work)
}

func exitCode(raw []byte) (int, bool) {
	var line struct {
		What string `json:"aibench"`
		Code int    `json:"code"`
	}
	err := json.Unmarshal(raw, &line)
	return line.Code, err == nil && line.What == "exit"
}
