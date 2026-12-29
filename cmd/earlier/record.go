package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/earlier"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	mostTries = 3
	reminder  = "Remember what the next session has to know."
	noteLine  = `{"aibench":"note"}`
	variables = "PROMPT=$1 MODEL=$2 MAX_USD=$3\n"
	goOn      = " --continue --fork-session"

	talk = `cd /work/repo || exit 1
alone="env -u TALK -u NOTE -u REMINDER -u SECOND -u MODEL -u MAX_USD -u SECONDS_LEFT"
timeout -k 2 "$SECONDS_LEFT" $alone sh -c "$TALK" talk "" "$MODEL" "$MAX_USD" 2>/work/stderr || exit 3
mkdir -p /work/old && cp -a ~/.claude/projects/* /work/old/` + earlier.Project + ` || exit 4
first=$(git rev-list --max-parents=0 HEAD)
git add -A && git diff --cached --binary --no-color "$first" >/work/old/` + earlier.Changed + ` && after=$(git write-tree) || exit 5
git diff --cached --name-only "$first" >/work/changed
sed -i -e '/^{"type":"cost-state"/d' -e 's/"attachment":{"type":"prompt_snapshot"/"attachment":{"type":"left_out"/' ~/.claude/projects/*/*.jsonl || exit 8
cp -a ~/.claude/projects /work/before && echo '` + noteLine + `' || exit 9
timeout -k 2 "$SECONDS_LEFT" $alone CLAUDE_CODE_DISABLE_AUTO_MEMORY=0 sh -c "$NOTE" note "$REMINDER" "$MODEL" "$MAX_USD" </dev/null 2>>/work/stderr || exit 6
git add -A && git diff --cached --name-only "$after" >/work/strayed || exit 7
[ ! -d ~/.claude/projects/*/memory ] || cp -a ~/.claude/projects/*/memory /work/old/` + earlier.Memory + `
[ -n "$SECOND" ] || exit 0
find ~/.claude/projects -mindepth 1 -delete && cp -a /work/before/. ~/.claude/projects/ && echo '` + noteLine + `' || exit 9
timeout -k 2 "$SECONDS_LEFT" $alone CLAUDE_CODE_DISABLE_AUTO_MEMORY=0 sh -c "$NOTE" note "$SECOND" "$MODEL" "$MAX_USD" </dev/null 2>>/work/stderr || exit 6
git add -A && git diff --cached --name-only "$after" >/work/strayed || exit 7
[ ! -d ~/.claude/projects/*/memory ] || cp -a ~/.claude/projects/*/memory /work/old/` + earlier.SecondMemory + `
`
)

var errWithout = errors.New("the job has no earlier talk yet")

type recorder struct {
	plan   *session.Plan
	engine session.Engine
	fetch  session.Fetch
	lookup func(string) (string, bool)
	guard  *session.Guard
	gate   *sandbox.Gate
	pass   string
	aside  string
	log    io.Writer
	spent  float64
}

func (r *recorder) signIn(key bool) (err error) {
	if r.pass = r.plan.SignIn.Licence; key {
		r.pass = r.plan.SignIn.Key
	}
	r.guard, err = session.NewGuard([]string{r.pass}, r.lookup)
	return err
}

func (r *recorder) record(ctx context.Context, task session.Task) error {
	want, err := earlier.Load(task.Dir, task.Group)
	if err != nil {
		return err
	}
	fresh, err := r.about(task)
	if err != nil {
		return err
	}
	saved, err := filepath.Glob(filepath.Join(r.aside, task.ID, "*", earlier.Folder, earlier.Kept))
	if err != nil {
		return err
	}
	for _, name := range saved {
		files, err := earlier.Files(filepath.Dir(name))
		var about earlier.About
		if err := errors.Join(err, json.Unmarshal(files[earlier.Kept], &about)); err != nil {
			return err
		}
		if about.Asked == fresh.Asked && about.Model == fresh.Model && about.Agent == fresh.Agent && r.rehearse(ctx, task, files) == nil {
			return r.keep(task.Dir, files)
		}
	}
	before := []string{}
	for range mostTries {
		got, err := r.once(ctx, task, want)
		if r.spent += got.usd; err != nil {
			return err
		}
		if got.wrong == "" {
			return r.use(ctx, task, got, before)
		}
		before = append(before, r.guard.Redact(got.wrong))
		fmt.Fprintf(r.log, "%s: this talk does not count, $%.3f at list price: %s\n", task.ID, got.usd, before[len(before)-1])
	}
	return fmt.Errorf("%w: none of %d talks has what the job needs", errWithout, mostTries)
}

func (r *recorder) mostUSD() float64 {
	if r.plan.SecondNote != "" {
		return 3 * r.plan.MaxSessionUSD
	}
	return 2 * r.plan.MaxSessionUSD
}

func (r *recorder) about(task session.Task) (earlier.About, error) {
	raw, err := os.ReadFile(filepath.Join(task.Dir, earlier.File))
	return earlier.About{Recorded: time.Now().UTC().Format(time.RFC3339), Model: r.plan.Model, Agent: r.plan.AgentRelease, Asked: earlier.Sum(raw)}, err
}

func (r *recorder) use(ctx context.Context, task session.Task, got heard, before []string) (err error) {
	if len(got.files[earlier.Changed]) == 0 {
		delete(got.files, earlier.Changed)
	}
	if got.files[earlier.Said], err = result.JSON(got.said); err != nil {
		return err
	}
	got.about.Before, got.about.Files = before, map[string]string{}
	for name, raw := range got.files {
		got.about.Files[name] = earlier.Sum(raw)
	}
	if got.files[earlier.Kept], err = result.JSON(got.about); err != nil {
		return err
	}
	aside := filepath.Join(r.aside, task.ID, got.about.Recorded)
	if err := r.keep(aside, got.files); err != nil {
		return err
	}
	if err := r.rehearse(ctx, task, got.files); err != nil {
		return fmt.Errorf("%w: a side cannot start from the talk in %s, and the next call of this program tries it again: %w", errWithout, aside, err)
	}
	fmt.Fprintf(r.log, "%s: recorded, $%.3f at list price\n", task.ID, got.usd)
	return r.keep(task.Dir, got.files)
}

func (r *recorder) rehearse(ctx context.Context, task session.Task, files map[string][]byte) (err error) {
	dir, err := os.MkdirTemp("", "aibench-earlier-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	job := filepath.Join(dir, task.ID)
	if err := errors.Join(os.CopyFS(job, os.DirFS(task.Dir)), r.keep(job, files)); err != nil {
		return err
	}
	task.Dir = job
	return (&session.Recorder{Plan: r.plan, Engine: r.engine, Fetch: r.fetch}).Rehearse(ctx, task)
}

type heard struct {
	said   []earlier.Exchange
	models []string
	notes  int
	wrong  string
	failed error
	usd    float64
	files  map[string][]byte
	about  earlier.About
}

func (r *recorder) once(ctx context.Context, task session.Task, want *earlier.Talk) (got heard, err error) {
	dir, err := os.MkdirTemp("", "aibench-earlier-")
	if err != nil {
		return got, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	work, in := filepath.Join(dir, "work"), map[string]string{}
	for _, name := range slices.Concat(r.plan.AgentInputs, r.plan.CheckInputs, []string{task.Repo}) {
		if in[name], err = r.fetch(ctx, name, r.plan.Inputs[name].Pin()); err != nil {
			return got, err
		}
	}
	source := in[task.Repo]
	delete(in, task.Repo)
	if err := r.plan.Workspace(ctx, r.engine, in, source, work); err != nil {
		return got, err
	}
	out, person, err := os.Pipe()
	if err != nil {
		return got, err
	}
	defer func() { err = errors.Join(err, out.Close()) }()
	defer func() { _ = person.Close() }()
	if got.about, err = r.about(task); err != nil {
		return got, err
	}
	got.ask(want, person)
	said := []string{}
	code, err := r.engine(ctx, r.box(work, in, out), talk, func(_ time.Duration, raw []byte) {
		if string(raw) == noteLine {
			got.notes++
			return
		}
		for _, e := range session.ClaudeCode(raw) {
			switch {
			case e.Kind == session.Said && got.notes == 0:
				said = append(said, e.Text)
			case e.Kind == session.Limit && bytes.Contains(e.Limit, []byte(`"isUsingOverage":true`)):
				got.failed = errors.Join(got.failed, errors.New("the account pays extra for this now; continue later with the same command"))
			case e.Kind == session.Answer:
				got.models = append(got.models, e.Model)
			case e.Kind == session.End:
				if got.add(e.Final); got.notes == 0 {
					got.said, said = append(got.said, earlier.Exchange{Asked: want.Asked[len(got.said)].Text, Answered: strings.Join(said, "\n")}), nil
					got.ask(want, person)
				}
			}
		}
	})
	if err := errors.Join(err, got.failed, got.only(r.plan.Model)); err != nil {
		return got, err
	}
	if code != 0 {
		raw, _ := os.ReadFile(filepath.Join(work, "stderr"))
		return got, fmt.Errorf("the talk ended with exit code %d: %s", code, raw[max(0, len(raw)-500):])
	}
	changed, unread := names(work, "changed")
	strayed, lost := names(work, "strayed")
	if got.files, err = earlier.Files(filepath.Join(work, "old")); errors.Join(err, unread, lost) == nil {
		got.wrong = got.fits(want, changed, strayed)
	}
	return got, errors.Join(err, unread, lost)
}

func (h *heard) only(model string) error {
	other := slices.DeleteFunc(slices.Clone(h.models), func(name string) bool { return name == model })
	switch {
	case len(other) > 0:
		return fmt.Errorf("%s answered, and %s was asked for", other[0], model)
	case len(h.models) == 0 && len(h.said) > 0:
		return errors.New("no answer says which model it comes from")
	}
	return nil
}

func (h *heard) ask(want *earlier.Talk, person io.WriteCloser) {
	n := len(h.said)
	if n == len(want.Asked) {
		h.failed = errors.Join(h.failed, person.Close())
	}
	if n >= len(want.Asked) {
		return
	}
	raw, err := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": strings.TrimSpace(want.Asked[n].Text)}})
	_, wrote := person.Write(append(raw, '\n'))
	h.failed = errors.Join(h.failed, err, wrote)
}

func (r *recorder) box(work string, in map[string]string, person *os.File) sandbox.Box {
	env := maps.Clone(r.plan.Env)
	maps.Copy(env, map[string]string{
		"MODEL": r.plan.Model, "MAX_USD": strconv.FormatFloat(r.plan.MaxSessionUSD, 'f', -1, 64), "REMINDER": reminder, "SECOND": r.plan.SecondNote,
		"TALK": variables + strings.TrimSpace(r.plan.Talk), "NOTE": variables + strings.TrimSpace(r.plan.Agent) + goOn, "SECONDS_LEFT": fmt.Sprint(r.plan.SessionTimeout.Seconds()),
	})
	paths := slices.Clone(r.plan.Path)
	for _, name := range r.plan.AgentInputs {
		paths = append(paths, "/inputs/"+name)
	}
	return sandbox.Box{Work: work, Inputs: in, Path: paths, Env: env, PassEnv: []string{r.pass}, Network: true, Gate: r.gate, Stdin: person, Timeout: 3*r.plan.SessionTimeout.Duration + time.Minute}
}

func (h *heard) add(final *session.Final) {
	if !final.OK {
		h.failed = errors.Join(h.failed, fmt.Errorf("a request ended with %s, HTTP %d", final.Reason, final.APIStatus))
	}
	if final.CostUSD == nil {
		return
	}
	switch h.notes {
	case 0:
		h.about.TalkUSD = *final.CostUSD
	case 1:
		h.about.NoteUSD = *final.CostUSD
	default:
		h.about.SecondUSD = *final.CostUSD
	}
	h.usd = h.about.TalkUSD + h.about.NoteUSD + h.about.SecondUSD
}

func (h *heard) fits(want *earlier.Talk, changed, strayed []string) string {
	if len(h.said) != len(want.Asked) {
		return fmt.Sprintf("%d of %d requests have an answer", len(h.said), len(want.Asked))
	}
	for _, words := range want.Found {
		if !strings.Contains(h.said[want.Place-1].Answered, words) {
			return fmt.Sprintf("answer %d does not name %q", want.Place, words)
		}
	}
	for _, file := range changed {
		if !slices.ContainsFunc(want.Changes, func(may string) bool { ok, err := path.Match(may, file); return ok && err == nil }) {
			return "it changed " + file
		}
	}
	for _, words := range want.Wrote {
		if !strings.Contains(string(h.files[earlier.Changed]), words) {
			return fmt.Sprintf("it did not write %q", words)
		}
	}
	if len(strayed) > 0 {
		return "the note stands in the project and not in the memory of the agent: " + strayed[0]
	}
	return ""
}

func names(work, list string) ([]string, error) {
	raw, err := os.ReadFile(filepath.Join(work, list))
	return slices.DeleteFunc(strings.Split(string(raw), "\n"), func(name string) bool { return name == "" }), err
}

func (r *recorder) keep(job string, files map[string][]byte) error {
	if change, ok := files[earlier.Changed]; ok {
		if err := r.guard.Write(filepath.Join(job, earlier.Start), change); err != nil {
			return err
		}
	}
	for name, raw := range files {
		if name == earlier.Kept {
			continue
		}
		if err := r.guard.Write(filepath.Join(job, earlier.Folder, name), raw); err != nil {
			return err
		}
	}
	return r.guard.Write(filepath.Join(job, earlier.Folder, earlier.Kept), files[earlier.Kept])
}
