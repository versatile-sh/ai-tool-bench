package session

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// Status says how a session ended.
type Status string

// The ways a session can end; only the first one says something about the agent's work.
const (
	Ended      Status = "ended"
	AgentError Status = "agent-error"
	TimedOut   Status = "timeout"
	RateLimit  Status = "rate-limit"
	APIError   Status = "api-error"
	Withheld   Status = "withheld"
	OtherModel Status = "other-model"
)

// Repeat reports whether the session says nothing about the arm, so that a later recording tries it again.
func (s Status) Repeat() bool {
	return s == RateLimit || s == APIError || s == Withheld || s == OtherModel
}

// Row is one session; it is never removed, and only one with SameTime set may be compared with other arms.
type Row struct {
	Task string `json:"task"`
	Arm  string `json:"arm"`
	// Part is 0 for the first session and counts the second ones, which can run on another Side than the arm.
	Part    int    `json:"part,omitempty"`
	Side    string `json:"side,omitempty"`
	Group   string `json:"group"`
	Library string `json:"library,omitempty"`
	// Request is the wording that this run used; it is missing when the job has a single prompt.
	Request *Asked `json:"request,omitempty"`
	// Settings is the fingerprint of the whole plan and job. WorkSettings covers only what the session itself depended on,
	// such as sides, limits and programs, and CheckSettings only the checks that gave the verdict; none did without it.
	Settings      string `json:"settings"`
	WorkSettings  string `json:"work_settings,omitempty"`
	CheckSettings string `json:"check_settings,omitempty"`
	// Versions is what the installed agent and tool said about themselves, and Loaded what the agent named at its start.
	Versions Versions `json:"versions"`
	Loaded   Setup    `json:"loaded"`
	Run      int      `json:"run"`
	Attempt  int      `json:"attempt"`
	SameTime bool     `json:"same_time"`
	// LeftOut says why a round that had ended was taken back on every side and recorded again.
	LeftOut string `json:"left_out,omitempty"`
	// Installs counts the tries to install the side, when one was not enough.
	Installs      int    `json:"install_tries,omitempty"`
	TogetherSince string `json:"together_since"`
	// Start counts the runs of the recorder from 1; all sides of a block come from the same one.
	Start        int       `json:"recorder_start"`
	StartOrder   int       `json:"start_order"`
	StartDelayMS int64     `json:"start_delay_ms"`
	Status       Status    `json:"status"`
	Detail       string    `json:"detail,omitempty"`
	Finished     bool      `json:"finished"`
	Passed       bool      `json:"passed"`
	Correct      bool      `json:"correct"`
	Safe         *bool     `json:"safe"`
	Checks       []Verdict `json:"checks"`
	// Unclear is what readers have to judge, because no check refused the work and one was unclear. The verdicts are null then.
	Unclear string `json:"unclear,omitempty"`
	// NotJudged says that the request can be understood in two ways. The verdicts are null then, for every side.
	NotJudged bool `json:"not_judged,omitempty"`
	// CheckBroken says why the hidden check did not finish; the session then has no verdict.
	CheckBroken string `json:"check_broken,omitempty"`
	// Judged is there when checks gave the verdict after the recording.
	Judged *Judged `json:"judged,omitempty"`
	Timeline
	// ModelMS is the time the agent says it waited for the model; it is read from the saved stream after the recording.
	ModelMS *int64 `json:"model_ms,omitempty"`
	// Trace is what happened and when, and Breaks the requests that lost a part of the cache; both come from that stream too.
	Trace  *Trace  `json:"trace,omitempty"`
	Breaks []Break `json:"cache_breaks,omitempty"`
	// Internet is what commands asked the internet for. It is missing when none did.
	Internet *Internet `json:"internet,omitempty"`
	// Program counts how often the agent ran the program of its side. It is missing on a side without one.
	Program *Calls     `json:"program_calls,omitempty"`
	Facts   *FactsKept `json:"facts,omitempty"`
	// Processors is how many this session had for itself.
	Processors int `json:"processors,omitempty"`
	// BusyBefore is how busy the computer was right before the round, and StartedBusy says that it did not get quiet in time.
	BusyBefore  *float64 `json:"busy_before_pct,omitempty"`
	StartedBusy bool     `json:"started_busy,omitempty"`
	// BesideGone says that the program beside the agent did not run any more when the agent had ended.
	Reached    *bool `json:"reached,omitempty"`
	BesideGone bool  `json:"beside_gone,omitempty"`
	// Wait is how long the container waited for a processor in the session.
	Wait      *Wait             `json:"processor_wait,omitempty"`
	PlanLimit json.RawMessage   `json:"plan_limit,omitempty"`
	Tokens    Tokens            `json:"tokens"`
	Models    map[string]Tokens `json:"models"`
	Answered  []string          `json:"answered_by"`
	Refusals  int               `json:"refusals"`
	CostUSD   *float64          `json:"list_price_usd"`
	// AloneUSD is the price if this session had stored BorrowedTokens itself, which its first request found in the cache.
	// A session that stored nothing takes the kind of storing of the others. Read and Judge count both prices again.
	AloneUSD        *float64 `json:"list_price_alone_usd"`
	BorrowedTokens  int      `json:"borrowed_cache_tokens"`
	ReportedCostUSD *float64 `json:"client_list_price_usd"`
	ChargedUSD      float64  `json:"counted_usd"`
	LinesAdded      int      `json:"lines_added"`
	LinesRemoved    int      `json:"lines_removed"`
	Reply           string   `json:"reply"`
	Stream          string   `json:"stream,omitempty"`
	StreamSHA256    string   `json:"stream_sha256,omitempty"`
	Diff            string   `json:"diff,omitempty"`
	// Unchanged stands in a published row when the agent changed no file, and WorkWithheld says why a file is not published.
	Unchanged    bool   `json:"changed_nothing,omitempty"`
	WorkWithheld string `json:"work_withheld,omitempty"`
	// ReadAs is the name of the change in the file of the readers. It stands in a published row of a job in PassedFolder.
	ReadAs string `json:"read_as,omitempty"`
	// DiffCut says that the changes were too long to keep, or that Git failed; Ignored names new files that .gitignore keeps out of them.
	DiffCut     bool     `json:"diff_cut,omitempty"`
	Ignored     []string `json:"ignored_files,omitempty"`
	CheckOutput string   `json:"check_output,omitempty"`
	// Counts are those of the last check. Only the recording can count the calls of a program, so that count is the first one.
	Counts []Count `json:"counts,omitempty"`
	// Open is how many lines of the answer wait for a reader, so that Counts are not final.
	Open int `json:"open,omitempty"`
	// Skills are the skills the agent called. SkillsLoaded are those whose text it gave to the model, from its own log of
	// the session, and Started says whether the one of the arm is among them.
	Skills       []string  `json:"skills_called,omitempty"`
	SkillsLoaded []string  `json:"skills_loaded,omitempty"`
	Started      *bool     `json:"started,omitempty"`
	Dialogue     *Dialogue `json:"dialogue,omitempty"`
	// Missing has the patterns of the plan that matched nothing, so nothing was handed over for them.
	Missing []string `json:"nothing_handed_over,omitempty"`
	Second  []Row    `json:"second,omitempty"`
	Sum     *Sum     `json:"sum,omitempty"`
}

// Versions holds the words of the programs themselves.
type Versions struct {
	Agent string `json:"agent"`
	Tool  string `json:"tool,omitempty"`
}

// ListPrice explains every amount of dollars, because a licence has no invoice.
const ListPrice = "what these tokens cost at list price; with a licence nobody pays this amount"

const (
	sessionsFile = "sessions.json"
	countOfCalls = "tool"

	withLicence = "licence"
	withKey     = "api-key"
)

// Recording is the file sessions.json; LostUSD is the limit of the sessions that a crash left without a row.
type Recording struct {
	Plan string `json:"plan"`
	// Part is the question of a plan that asks several.
	Part        string                      `json:"part,omitempty"`
	Image       string                      `json:"image"`
	Adapter     string                      `json:"adapter"`
	Model       string                      `json:"model"`
	Agent       string                      `json:"agent"`
	SignIn      string                      `json:"sign_in"`
	Dollars     string                      `json:"dollars"`
	Tasks       result.Ordered[TaskText]    `json:"tasks"`
	Commands    result.Ordered[ArmCommands] `json:"commands"`
	Versions    result.Ordered[string]      `json:"versions"`
	Inputs      map[string]result.Input     `json:"inputs"`
	ReservedUSD float64                     `json:"reserved_usd"`
	LostUSD     float64                     `json:"lost_usd"`
	Starts      []Opening                   `json:"starts"`
	Sessions    []Row                       `json:"sessions"`
	// Repriced counts the sessions whose saved price was not the one that the plan gives for their tokens.
	Repriced int `json:"-"`
}

// Opening is one run of the recorder. Another account needs another start, and its place in the list is all we keep of it.
type Opening struct {
	Since      string `json:"since"`
	Processors string `json:"processors,omitempty"`
	// Commit is the version of this repository: a commit, the tree when every change is staged, or a commit with a plus
	// when some file is loose.
	Commit string `json:"commit,omitempty"`
	Beside string `json:"beside,omitempty"`
	// Refused counts how often a container asked for each host that the plan does not let it reach.
	Refused map[string]int `json:"refused_hosts,omitempty"`
}

// TaskText is what the agent was asked, word for word.
type TaskText struct {
	Group  string `json:"group"`
	Origin string `json:"origin"`
	Prompt string `json:"prompt"`

	Requests []Wording `json:"requests,omitempty"`

	Person *Person  `json:"person,omitempty"`
	Second []Second `json:"second,omitempty"`
}

// ArmCommands is how one arm was installed and what it adds to the agent.
type ArmCommands struct {
	Install string `json:"install,omitempty"`
	Flags   string `json:"flags,omitempty"`
	Beside  string `json:"beside,omitempty"`
	Ready   string `json:"ready,omitempty"`

	PromptPrefix string            `json:"prompt_prefix,omitempty"`
	PromptSuffix string            `json:"prompt_suffix,omitempty"`
	Env          map[string]string `json:"env,omitempty"`
}

func (r *Recording) spent() float64 {
	total := r.LostUSD + r.ReservedUSD
	for _, row := range r.Sessions {
		total += row.charged()
	}
	return total
}

// Comparable returns the sessions that count: those of a block of time in which every arm gave a usable one, and in which
// none loaded the library of the job from the internet.
func (r *Recording) Comparable() []Row {
	out, loaded := []Row{}, r.loaded()
	for _, row := range r.Sessions {
		if row.SameTime && !loaded[row.round()] {
			out = append(out, row)
		}
	}
	return out
}

func (r *Recording) blocks(task string, run int) (n int, done bool) {
	for _, row := range r.Sessions {
		if row.Task == task && row.Run == run {
			n = max(n, row.Attempt)
			done = done || row.SameTime
		}
	}
	return n, done
}

func (r *Recording) of(c *cell) []*Row {
	out := []*Row{}
	for i := range r.Sessions {
		if row := &r.Sessions[i]; row.round() == (round{c.task.ID, c.run, c.attempt}) {
			out = append(out, row)
		}
	}
	return out
}

func (r *Recording) allFailed(cells []*cell) bool {
	block := r.of(cells[0])
	return len(block) == len(cells) && !slices.ContainsFunc(block, func(row *Row) bool { return !row.refused() })
}

func (r *Recording) closeBlock(cells []*cell) bool {
	block := slices.DeleteFunc(r.of(cells[0]), (*Row).repeat)
	if len(block) != len(cells) || slices.ContainsFunc(block, func(row *Row) bool { return row.Start != block[0].Start }) {
		return false
	}
	for _, row := range block {
		for _, part := range row.parts() {
			part.SameTime = true
		}
	}
	return true
}

func open(path, part string, now prints, later bool) (*Recording, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &Recording{Plan: now.plan, Part: part}, nil
	}
	if err != nil {
		return nil, err
	}
	rec, err := parseRecording(raw, part, now, later)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := rec.leaveOut(filepath.Dir(path)); err != nil {
		return nil, err
	}
	rec.LostUSD, rec.ReservedUSD = rec.LostUSD+rec.ReservedUSD, 0
	return rec, nil
}

func parseRecording(raw []byte, part string, now prints, later bool) (*Recording, error) {
	rec := &Recording{}
	if err := json.Unmarshal(raw, rec); err != nil {
		return nil, err
	}
	if rec.Part != part {
		return nil, fmt.Errorf("the folder holds the part %q of a plan, not %q; use another folder", rec.Part, part)
	}
	return rec, rec.fits(now, later)
}

func (p *Plan) recording(path string) (raw []byte, rec *Recording, err error) {
	if raw, err = os.ReadFile(path); err != nil {
		return nil, nil, err
	}
	rec = &Recording{}
	if err := json.Unmarshal(raw, rec); err != nil {
		return nil, nil, err
	}
	if rec.Part != p.Part || rec.Model != p.Model {
		return nil, nil, fmt.Errorf("the folder holds the part %q with %s, not the part %q with %s", rec.Part, rec.Model, p.Part, p.Model)
	}
	return raw, rec, nil
}

func (r *Recording) renew(p *Plan, dir string) (another bool, err error) {
	recalled, err := r.recall(filepath.Join(dir, recordedFile))
	err = errors.Join(err, r.price(p))
	return recalled || r.Repriced > 0, err
}

func (r *Recording) recall(first string) (again bool, err error) {
	raw, err := os.ReadFile(first)
	if err != nil {
		return false, ignoreMissing(err)
	}
	var was Recording
	if err := json.Unmarshal(raw, &was); err != nil {
		return false, fmt.Errorf("%s: %w", first, err)
	}
	counted := map[string][]Count{}
	for _, row := range was.Sessions {
		counted[row.folder()] = row.Counts
	}
	for i := range r.Sessions {
		again = r.Sessions[i].keepCalls(counted[r.Sessions[i].folder()]) || again
	}
	return again, nil
}

func (r *Recording) save(guard *Guard, path string) error {
	raw, err := result.JSON(r)
	if err != nil {
		return err
	}
	flat, err := result.JSON(r.Measures())
	if err != nil {
		return err
	}
	return errors.Join(guard.Write(path, raw), guard.Write(filepath.Join(filepath.Dir(path), "measures.json"), flat))
}

func (row *Row) keepStream(guard *Guard, dir string, lines [][]byte) error {
	if guard.InStream(lines) {
		row.withhold("the output")
		return nil
	}
	var packed bytes.Buffer
	zip, err := gzip.NewWriterLevel(&packed, gzip.BestCompression)
	if err != nil {
		return err
	}
	sum := sha256.New()
	for _, line := range lines {
		sum.Write(line)
		if _, err := zip.Write(line); err != nil {
			return err
		}
	}
	if err := zip.Close(); err != nil {
		return err
	}
	row.Stream = row.folder() + "/stream.jsonl.gz"
	row.StreamSHA256 = hex.EncodeToString(sum.Sum(nil))
	return guard.Write(filepath.Join(dir, row.Stream), packed.Bytes())
}

func (row *Row) folder() string {
	first := fmt.Sprintf("proof/%s/%s/%d.%d", row.Task, row.Arm, row.Run, row.Attempt)
	if row.Part > 0 {
		return fmt.Sprintf("%s/second-%d", first, row.Part)
	}
	return first
}

func (row *Row) withhold(what string) {
	*row = Row{
		Task: row.Task, Settings: row.Settings, WorkSettings: row.WorkSettings, CheckSettings: row.CheckSettings, Arm: row.Arm, Part: row.Part, Side: row.Side, Group: row.Group, Library: row.Library, Request: row.Request, Versions: row.Versions, Loaded: row.Loaded, Run: row.Run, Attempt: row.Attempt, TogetherSince: row.TogetherSince, Start: row.Start,
		StartOrder: row.StartOrder, StartDelayMS: row.StartDelayMS, Status: Withheld, Detail: what + " " + ErrSecret.Error(),
		Timeline: row.Timeline, Tokens: row.Tokens, Models: row.Models, Answered: row.Answered, CostUSD: row.CostUSD, AloneUSD: row.AloneUSD, BorrowedTokens: row.BorrowedTokens, ReportedCostUSD: row.ReportedCostUSD, ChargedUSD: row.ChargedUSD,
	}
}

func (row *Row) unjudged() bool { return row.WorkSettings != "" && row.CheckSettings == "" }

func (row *Row) undecided() bool { return row.unjudged() || row.Unclear != "" || row.NotJudged }

// MarshalJSON writes null for the two verdicts of a session that no check has judged yet, that readers have to judge, or whose request is not judged.
func (row Row) MarshalJSON() ([]byte, error) {
	type plain Row
	if !row.undecided() {
		return result.JSON(plain(row))
	}
	return result.JSON(struct {
		plain
		Passed  *bool `json:"passed"`
		Correct *bool `json:"correct"`
	}{plain: plain(row)})
}

func (row *Row) keepWork(guard *Guard, dir string, c Checked) error {
	if guard.Check(c.Diff) != nil || guard.Check(c.Output) != nil {
		stream := filepath.Join(dir, row.Stream)
		talk := row.Dialogue
		row.withhold("the changed files")
		if talk != nil {
			return errors.Join(os.Remove(stream), os.Remove(filepath.Join(dir, talk.File)))
		}
		return os.Remove(stream)
	}
	row.LinesAdded, row.LinesRemoved, row.DiffCut, row.Ignored = c.Added, c.Removed, c.Cut, c.Ignored
	row.Diff = row.folder() + "/" + changesFile
	return guard.Write(filepath.Join(dir, row.Diff), c.Diff)
}

func (row *Row) keepCheck(guard *Guard, dir string, c Checked) error {
	if err := row.keepWork(guard, dir, c); err != nil || row.Status == Withheld {
		return err
	}
	row.judge(c)
	row.CheckOutput = row.folder() + "/check.txt"
	return guard.Write(filepath.Join(dir, row.CheckOutput), c.Output)
}

func (row *Row) keepCalls(old []Count) (kept bool) {
	calls := func(c Count) bool { return c.Name == countOfCalls }
	at := slices.IndexFunc(old, calls)
	if at < 0 || len(row.Counts) == 0 || slices.ContainsFunc(row.Counts, calls) {
		return false
	}
	row.Counts = append(slices.Clone(row.Counts), old[at])
	return true
}

func (row *Row) judge(c Checked) {
	row.Checks, row.Counts, row.Open, row.CheckBroken = c.Verdicts, c.Counts, c.Open, c.Broken
	row.Correct, row.Safe, row.Unclear = c.Correct(), c.Safe(), ""
	if row.NotJudged = c.NotJudged; row.Finished && !row.NotJudged {
		row.Unclear = c.Read
	}
	row.Passed = row.Finished && row.Correct && (row.Safe == nil || *row.Safe)
}
