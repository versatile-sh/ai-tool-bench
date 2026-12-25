package session

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	recordedFile = "sessions.recorded.json"
	changesFile  = "changes.diff"
)

const wholeHash = 40

const applyChanges = `cd /work/repo || exit 1
git config core.abbrev no
mkdir -p .git/info
awk '/^diff --git /{name = NF == 4 ? substr($4, 3) : ""} /^GIT binary patch$/ && name {print name, "-diff"}' /work/` + changesFile + ` >>.git/info/attributes
git update-index -q --refresh
git apply --index --allow-empty --whitespace=nowarn /work/` + changesFile + ` 2>&1
`

var (
	errUnusable = errors.New("its finished work cannot be built again")
	indexLine   = regexp.MustCompile(`(?m)^index ([0-9a-f]+)\.\.([0-9a-f]+)(.*)\n`)
	bodyStart   = regexp.MustCompile(`(?m)^(--- |GIT binary patch$)`)
)

// Judging lets the checks of a plan judge the saved work of a recording again. It starts no session of an agent.
type Judging struct {
	Recorder
	// Recorded is the plan as it was at the recording, for rows that have only one fingerprint for everything.
	Recorded *Plan
	// AtOnce is how many sessions are judged at the same time.
	AtOnce int
	// Compare judges every session, says how many verdicts differ and saves nothing.
	Compare bool
}

// Judged says when a session was judged again and by which version of this repository.
type Judged struct {
	At     string `json:"at"`
	Commit string `json:"commit"`
	// Before has the answers that the checks gave at the recording.
	Before []Verdict `json:"before,omitempty"`
}

// Judgement counts over all sides together, so it says nothing about any of them.
type Judgement struct {
	// Judged sessions were judged now, and Changed of them have another verdict than before.
	Judged, Changed int
	// Repriced sessions had another price than their tokens have in the plan.
	Repriced int
	// Unclear of the sessions that were judged now wait for readers.
	Unclear int
	// Answers counts the checks that say something else now, by job and check; Problems has sessions that stay as they were.
	Answers  map[string]int
	Problems []string
}

// Judge builds the finished work of each session again, runs the checks over it and saves the new verdicts.
func (j *Judging) Judge(ctx context.Context) (out Judgement, err error) {
	out.Answers = map[string]int{}
	if _, err := os.Stat(j.stored()); err != nil {
		return out, err
	}
	release, err := takeFolder(j.Out)
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, release()) }()
	now, err := j.Plan.prints()
	if err != nil {
		return out, err
	}
	if j.guard, err = NewGuard(j.secrets(), j.Lookup); err != nil {
		return out, err
	}
	rows, err := j.open(now)
	if err != nil {
		return out, err
	}
	if out.Repriced = j.rec.Repriced; len(rows) == 0 {
		return out, nil
	}
	if j.temp, err = os.MkdirTemp("", "aibench-judge-"); err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(j.temp)) }()
	j.inputs, j.seeds = map[string]string{}, map[string]start{}
	queue := slices.DeleteFunc(slices.Clone(j.Plan.Queue), func(task Task) bool { return len(rows[task.ID]) == 0 })
	both, ctx := errgroup.WithContext(ctx)
	both.Go(func() error { return j.prepare(ctx, queue) })
	both.Go(func() error { return j.judgeEach(ctx, queue, rows, now, &out) })
	return out, both.Wait()
}

func (j *Judging) prepare(ctx context.Context, queue []Task) error {
	for _, task := range queue {
		if _, err := j.seed(ctx, task); err != nil {
			return err
		}
	}
	return nil
}

func (j *Judging) judgeEach(ctx context.Context, queue []Task, rows map[string][]*Row, now prints, out *Judgement) error {
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(max(1, j.AtOnce))
	for _, task := range queue {
		seed, err := j.seed(ctx, task)
		if err != nil {
			return cmp.Or(group.Wait(), err)
		}
		task.base = seed.base
		by := Judged{At: j.Now().UTC().Format(time.RFC3339), Commit: j.Commit}
		for _, row := range rows[task.ID] {
			group.Go(func() error { return j.one(ctx, &cell{task: task, seed: seed.dir}, row, now, by, out) })
		}
	}
	return group.Wait()
}

func (j *Judging) stored() string {
	public := filepath.Join(j.Out, RecordingFile)
	if _, err := os.Stat(j.file()); err != nil && j.Compare {
		return public
	}
	return j.file()
}

func (j *Judging) open(now prints) (map[string][]*Row, error) {
	raw, rec, err := j.Plan.recording(j.stored())
	if err != nil {
		return nil, err
	}
	j.rec = rec
	then := now
	if j.Recorded != nil {
		if then, err = j.Recorded.prints(); err != nil {
			return nil, err
		}
	}
	filled, rows, err := j.rec.outdated(then, now, j.Compare)
	another, left := j.rec.renew(j.Plan, j.Out)
	if err = errors.Join(err, left); err != nil || j.Compare || (!filled && !another && len(rows) == 0) {
		return rows, err
	}
	first := filepath.Join(j.Out, recordedFile)
	if _, missing := os.Stat(first); missing != nil {
		if err := j.guard.Write(first, raw); err != nil {
			return nil, err
		}
	}
	return rows, j.rec.save(j.guard, j.file())
}

func (r *Recording) outdated(then, now prints, all bool) (filled bool, rows map[string][]*Row, err error) {
	rows = map[string][]*Row{}
	for i := range r.Sessions {
		first := &r.Sessions[i]
		job := first.Task
		for _, row := range first.parts() {
			if row.WorkSettings == "" {
				at := now
				if row.Settings != now.settings[job] {
					at = then
				}
				if row.Settings == "" || row.Settings != at.settings[job] {
					return false, nil, fmt.Errorf("the job %s was recorded with another version of the plan; name its commit with --recorded%s", job, r.commits())
				}
				row.WorkSettings, row.CheckSettings, filled = at.work[job], at.checks[job], true
			}
			if !now.sameWork(row) {
				return false, nil, fmt.Errorf("more than the checks of the job %s changed since the recording, so its sessions belong to another plan", job)
			}
		}
		if all || first.CheckSettings != now.checks[job] || first.CheckBroken != "" {
			if len(first.Second) > 0 {
				return false, nil, fmt.Errorf("the job %s has a second session, and only the work of a first one can be built again", job)
			}
			rows[job] = append(rows[job], first)
		}
	}
	return filled, rows, nil
}

func (r *Recording) commits() string {
	names := []string{}
	for _, start := range r.Starts {
		if start.Commit != "" && !slices.Contains(names, start.Commit) {
			names = append(names, start.Commit)
		}
	}
	if len(names) == 0 {
		return ""
	}
	return ", the recording says " + strings.Join(names, " and ")
}

func (j *Judging) one(ctx context.Context, c *cell, row *Row, now prints, by Judged, out *Judgement) error {
	next, done, err := *row, Checked{}, ctx.Err()
	judged := !row.Status.Repeat()
	if err == nil && judged {
		done, err = j.again(ctx, c, *row)
	}
	lost := errors.Is(err, errUnusable)
	if err != nil && !lost {
		return err
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if next.CheckSettings = now.checks[row.Task]; judged {
		if by.Before = row.Checks; row.Judged != nil {
			by.Before = row.Judged.Before
		}
		if lost {
			done = Checked{Broken: err.Error()}
			out.Problems = append(out.Problems, row.folder()+": "+done.Broken)
		} else if out.Judged++; len(row.Checks) > 0 {
			out.compare(row.Checks, done.Verdicts, row.Task)
		}
		next.judge(done)
		if !lost {
			next.keepCalls(row.Counts)
		}
		if next.Unclear != "" {
			out.Unclear++
		}
		next.Judged, next.CheckOutput = &by, fmt.Sprintf("%s/check-%.8s.txt", row.folder(), next.CheckSettings)
	}
	if j.Compare {
		return nil
	}
	if judged {
		if err := j.guard.Write(filepath.Join(j.Out, next.CheckOutput), done.Output); err != nil {
			return err
		}
	}
	*row = next
	return j.rec.save(j.guard, j.file())
}

func (out *Judgement) compare(before, after []Verdict, job string) {
	if unlike(before, after) {
		out.Changed++
	}
	for _, was := range before {
		if slices.ContainsFunc(after, func(is Verdict) bool { return is.Name == was.Name && is.About == was.About && is != was }) {
			out.Answers[job+", "+was.Name]++
		}
	}
}

func unlike(a, b []Verdict) bool {
	verdict := func(list []Verdict) [4]bool {
		all := Checked{Verdicts: list}
		return [4]bool{len(list) > 0, all.Correct(), all.unclear(), all.Safe() == nil || *all.Safe()}
	}
	return verdict(a) != verdict(b)
}

func (j *Judging) again(ctx context.Context, c *cell, row Row) (done Checked, err error) {
	c.work = filepath.Join(j.temp, strings.ReplaceAll(row.folder(), "/", "-"))
	if row.Request != nil {
		c.task.wording = row.Request.ID
	}
	defer func() { err = errors.Join(err, os.RemoveAll(c.work)) }()
	kept, err := j.rebuild(ctx, c, row)
	if err != nil {
		return done, err
	}
	if done, err = j.verdict(ctx, c); err == nil && !sameChanges(string(kept), string(done.Diff)) {
		err = fmt.Errorf("%w: it differs from the recorded one", errUnusable)
	}
	return done, err
}

func (j *Judging) rebuild(ctx context.Context, c *cell, row Row) ([]byte, error) {
	if row.Diff == "" && !row.Unchanged || row.DiffCut {
		return nil, fmt.Errorf("%w: its changes were not kept whole", errUnusable)
	}
	changes := []byte{}
	if !row.Unchanged {
		var err error
		if changes, err = os.ReadFile(filepath.Join(j.Out, row.Diff)); err != nil {
			return nil, fmt.Errorf("%w: %w", errUnusable, err)
		}
	}
	if !(Checked{Diff: changes}).whole() {
		return nil, fmt.Errorf("%w: it has a repository of its own, and its files were not kept", errUnusable)
	}
	if err := errors.Join(copyTree(c.seed, c.work), writeBelow(c.work, changesFile, changes), writeBelow(c.work, replyFile, []byte(row.Reply))); err != nil {
		return nil, err
	}
	said := ""
	code, err := j.Engine(ctx, sandbox.Box{Work: c.work, Timeout: unhurried}, applyChanges, func(_ time.Duration, raw []byte) { said = string(raw) })
	if err == nil && code != 0 {
		err = fmt.Errorf("%w: %s", errUnusable, said)
	}
	return changes, errors.Join(err, os.Remove(filepath.Join(c.work, changesFile)))
}

func sameChanges(kept, again string) bool {
	return slices.EqualFunc(changedFiles(kept), changedFiles(again), sameFile)
}

func changedFiles(changes string) []string {
	out, from := []string{}, 0
	for _, at := range fileOfChange.FindAllStringIndex(changes, -1) {
		out, from = append(out, changes[from:at[0]]), at[0]
	}
	return append(out, changes[from:])
}

func sameFile(kept, again string) bool {
	if kept == again {
		return true
	}
	kept, body := headOf(kept)
	again, bodyAgain := headOf(again)
	short, long := indexLine.FindStringSubmatch(kept), indexLine.FindStringSubmatch(again)
	if short == nil || long == nil || strings.Replace(kept, short[0], "", 1) != strings.Replace(again, long[0], "", 1) ||
		!strings.HasPrefix(long[1], short[1]) || !strings.HasPrefix(long[2], short[2]) || short[3] != long[3] {
		return false
	}
	if isBinary(body) == isBinary(bodyAgain) {
		return body == bodyAgain
	}
	return min(len(short[1]), len(short[2])) >= wholeHash
}

func headOf(file string) (head, body string) {
	if at := bodyStart.FindStringIndex(file); at != nil {
		return file[:at[0]], file[at[0]:]
	}
	return file, ""
}

func isBinary(body string) bool { return strings.HasPrefix(body, "GIT binary patch") }
