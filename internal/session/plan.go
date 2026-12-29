// Package session records real agent sessions: what they cost, how long each part took and whether the job was done.
package session

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/earlier"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

// Plan is the whole experiment, written before any measurement.
type Plan struct {
	Adapter string `toml:"adapter"`
	// Model is the one of Models that Use chose; the first one unless told otherwise.
	Model  string   `toml:"-"`
	Models []string `toml:"models"`
	Agent  string   `toml:"agent"`
	// Talk replaces Agent when a person answers; the messages then arrive on standard input.
	Talk string `toml:"talk"`
	// SecondNote asks for a note about an earlier talk in other words than cmd/earlier does, after the same talk.
	SecondNote   string `toml:"second_note" json:",omitempty"`
	AgentVersion string `toml:"agent_version"`
	// AgentRelease must be part of what AgentVersion prints, or nothing starts.
	AgentRelease string   `toml:"agent_release"`
	AgentInputs  []string `toml:"agent_inputs"`
	// Path lists more folders with programs, for the agent and for the hidden check.
	Path []string `toml:"path"`
	// Reach names the hosts, with their port, that a session can talk to. Without it the whole internet is open.
	Reach []string `toml:"reach" json:",omitempty"`
	// Prepare runs once in the first workspace of a repository; every session starts from a copy of what it leaves.
	Prepare string            `toml:"prepare"`
	SignIn  SignIn            `toml:"sign_in"`
	Env     map[string]string `toml:"env"`
	Tasks   string            `toml:"tasks"`
	// Later names tasks that were added to a plan and start only when all others are recorded.
	Later        []string `toml:"later"`
	Cases        *Cases   `toml:"cases"`
	CheckCommand string   `toml:"check"`
	CheckInputs  []string `toml:"check_inputs"`
	// CheckSeconds stops a hidden check; zero means 300 and 900 is the most.
	CheckSeconds int    `toml:"check_seconds"`
	Lib          string `toml:"lib"`
	// Judge is a folder beside the plan with a Go program; the check finds it, compiled, as /inputs/judge/judge.
	Judge          string           `toml:"judge" json:",omitempty"`
	MaxSessionUSD  float64          `toml:"max_session_usd"`
	SessionTimeout Duration         `toml:"session_timeout"`
	Prices         map[string]Price `toml:"prices"`
	Inputs         map[string]Input `toml:"inputs"`
	// OrderSeed fixes the random order in which the arms of one task start.
	OrderSeed string          `toml:"order_seed"`
	Arms      []Arm           `toml:"arms"`
	Sizes     map[string]Size `toml:"sizes"`
	Estimate  Estimate        `toml:"estimate"`
	// Order names the style of each run of a job, as one letter for each run: s is short, m is middle, d is detailed.
	Order map[string]string `toml:"order" json:",omitempty"`
	// Parts are questions with sides of their own; Choose keeps one of them.
	Parts []Part `toml:"parts" json:",omitempty"`
	// Part is the name of the part that Choose kept.
	Part string `toml:"-" json:",omitempty"`

	Dir   string `toml:"-"`
	Queue []Task `toml:"-"`
}

// SignIn names the variables that can hold a sign-in; their values never enter a plan.
type SignIn struct {
	Licence string   `toml:"licence"`
	Key     string   `toml:"key"`
	Never   []string `toml:"never"`
}

// Cases names a list of prompts that a tool publishes for its own evaluation.
type Cases struct {
	Input string `toml:"input"`
	File  string `toml:"file"`
}

// Input is one pinned download, in the form a TOML file spells it.
type Input struct {
	Kind   string `toml:"kind"`
	URL    string `toml:"url"`
	Commit string `toml:"commit"`
	SHA256 string `toml:"sha256"`
	Depth  int    `toml:"depth"`
}

// Pin returns the input in the form the published results use.
func (i Input) Pin() result.Input {
	return result.Input{Kind: i.Kind, URL: i.URL, Commit: i.Commit, SHA256: i.SHA256, Depth: i.Depth}
}

// Price is in dollars per million tokens.
type Price struct {
	Input        float64 `toml:"input"`
	CacheWrite5m float64 `toml:"cache_write_5m"`
	CacheWrite1h float64 `toml:"cache_write_1h"`
	CacheRead    float64 `toml:"cache_read"`
	Output       float64 `toml:"output"`
}

// Arm is one way to work: an agent with a tool installed as its authors document, or without any.
type Arm struct {
	Name   string   `toml:"name"`
	Role   string   `toml:"role"`
	Source string   `toml:"source"`
	Inputs []string `toml:"inputs"`
	Path   []string `toml:"path"`
	// Folder is a folder beside the plan, for an arm that belongs to this project; it is mounted under its name.
	Folder  string `toml:"folder"`
	Install string `toml:"install"`
	Version string `toml:"version"`
	// Release must be part of what Version prints, or nothing starts.
	Release string `toml:"release"`
	Flags   string `toml:"flags"`
	// Beside is a program that runs in the container of a session, from before the agent starts until it has ended.
	// Ready is asked again and again until it succeeds, and only then does the agent start.
	Beside string `toml:"beside" json:",omitempty"`
	Ready  string `toml:"ready" json:",omitempty"`
	// Door names, below /work, the installed unit of a tool with a map; its map then runs beside the session, behind a door.
	Door string `toml:"door" json:",omitempty"`
	// Reached is a command run after the agent; it succeeds only when what this arm adds reached the model.
	Reached string `toml:"reached" json:",omitempty"`
	// PromptPrefix is put before the prompt of a task, for a skill that a person calls by its name.
	PromptPrefix string `toml:"prompt_prefix"`
	// PromptSuffix is put after the prompt, for a sentence that a person adds.
	PromptSuffix string `toml:"prompt_suffix" json:",omitempty"`
	// Skill is the full name under which the agent calls the skill of this arm.
	Skill string            `toml:"skill"`
	Env   map[string]string `toml:"env"`
	// Program is the command with which the agent runs the tool. Its calls are counted from the streams, so no setting depends on it.
	Program string `toml:"program" json:"-"`
	// ClosedTexts says that the licence of the tool does not let its own texts into a saved stream. No setting depends on it.
	ClosedTexts bool `toml:"closed_texts" json:"-"`
	// ExternalDiff says that git starts the program by itself, because its setting diff.external names it.
	ExternalDiff bool `toml:"external_diff" json:"-"`
}

// Size is one amount of work the owner can approve.
type Size struct {
	Runs int `toml:"runs"`
	// RunsOf gives a job a number of runs of its own; each of them needs its own wording.
	RunsOf      map[string]int `toml:"runs_of"`
	Tasks       []string       `toml:"tasks"`
	MaxTotalUSD float64        `toml:"max_total_usd"`
	Answers     string         `toml:"answers"`
	// TooEasyPct stops the look when all sides together got more of what decides, in percent, than this.
	TooEasyPct float64 `toml:"too_easy_pct"`
}

// Task is one job, with a hidden check the agent never sees.
type Task struct {
	ID     string `toml:"id"`
	Group  string `toml:"group"`
	Repo   string `toml:"repo"`
	Origin string `toml:"origin"`
	Prompt string `toml:"prompt"`
	// Env is seen by the installation of a side and by nothing else, for example to prepare the text it hands over.
	Env map[string]string `toml:"env" json:",omitempty"`
	// Then are the questions that follow Prompt in the same session, each after the answer to the one before.
	Then []string `toml:"then" json:",omitempty"`
	// Requests are the wordings of requests.toml, which replace Prompt; run n uses number n, or what Order says.
	Requests []Wording `toml:"-" json:",omitempty"`
	Checks   Checks    `toml:"checks"`
	// Second lists the sessions that follow with only a part of what the first one left.
	Second []Second `toml:"second"`

	Dir string `toml:"-" json:"-"`
	// Person answers the agent; it comes from person.toml in the folder of the task.
	Person *Person `toml:"-" json:"-"`
	// Facts come from facts.toml. They are judged after a recording and are no part of its settings.
	Facts *Facts `toml:"-" json:"-"`

	base     string
	part     int
	wording  string
	place    []string
	together []string
	order    []int
}

// Second is a session that starts empty and gets only what Keep names.
type Second struct {
	// Keep has paths and patterns below /work; reply.txt is the last message of the first session.
	Keep []string `toml:"keep"`
	// Side is "none" for the plain arm or "same" for the arm of the first session.
	Side string `toml:"side"`
	// Patch is a file of the task that is applied to the repository before the session.
	Patch  string `toml:"patch"`
	Prompt string `toml:"prompt"`
	Checks Checks `toml:"checks"`
}

// Checks names what the hidden check must report; one that is missing in its output has failed.
type Checks struct {
	Works   []string `toml:"works"`
	Careful []string `toml:"careful"`
	Safe    []string `toml:"safe"`
	// Promised is the oldest version of its language that the library promises in writing, such as "go 1.10". It is no
	// part of the settings of a job without one.
	Promised string `toml:"promised" json:",omitempty"`
	// NotJudged names the requests that can be understood in two ways. Their sessions count for price, tokens and time only.
	NotJudged []string `toml:"not_judged" json:",omitempty"`
}

// Duration is a time span written as text, such as "15m".
type Duration struct{ time.Duration }

// UnmarshalText reads the span.
func (d *Duration) UnmarshalText(text []byte) error {
	var err error
	d.Duration, err = time.ParseDuration(string(text))
	return err
}

var hexCommit = regexp.MustCompile(`^[0-9a-f]{40}$`)
var hexSum = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Fetch returns the local folder of a pinned input.
type Fetch func(ctx context.Context, name string, pin result.Input) (string, error)

// Load reads a plan with all its tasks and refuses anything vague.
func Load(ctx context.Context, path string, fetch Fetch) (*Plan, error) {
	p := &Plan{Dir: filepath.Dir(path)}
	if err := strict(path, p); err != nil {
		return nil, err
	}
	load := func() error { return p.loadTasks(p.Tasks) }
	if p.Cases != nil {
		load = func() error { return p.loadCases(ctx, fetch) }
	}
	if err := load(); err != nil {
		return nil, err
	}
	if err := errors.Join(p.validate(), p.arrange()); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	p.Model = p.Models[0]
	return p, nil
}

// Use chooses another model of the plan and moves the limits in dollars by the difference in price.
func (p *Plan) Use(model string) error {
	if !slices.Contains(p.Models, model) {
		return fmt.Errorf("the plan has no model %q, only %s", model, strings.Join(p.Models, " and "))
	}
	factor := p.Prices[model].Output / p.Prices[p.Model].Output
	p.Model, p.MaxSessionUSD, p.Sizes = model, p.MaxSessionUSD*factor, maps.Clone(p.Sizes)
	for name, size := range p.Sizes {
		size.MaxTotalUSD *= factor
		p.Sizes[name] = size
	}
	return nil
}

func (p *Plan) loadTasks(folder string) error {
	files, err := filepath.Glob(filepath.Join(p.Dir, folder, "*", "task.toml"))
	if err != nil {
		return err
	}
	for _, file := range files {
		t := Task{Dir: filepath.Dir(file)}
		if err := strict(file, &t); err != nil {
			return err
		}
		if err := t.loadRequests(); err != nil {
			return err
		}
		if err := t.loadFacts(); err != nil {
			return err
		}
		if t.has(personFile) {
			t.Person = &Person{}
			if err := strict(filepath.Join(t.Dir, personFile), t.Person); err != nil {
				return err
			}
		}
		p.Queue = append(p.Queue, t)
	}
	return nil
}

func (t Task) has(file string) bool {
	info, err := os.Stat(filepath.Join(t.Dir, file))
	return t.Dir != "" && err == nil && info.Mode().IsRegular()
}

func (p *Plan) loadCases(ctx context.Context, fetch Fetch) error {
	if err := p.known([]string{p.Cases.Input}); err != nil {
		return err
	}
	dir, err := fetch(ctx, p.Cases.Input, p.Inputs[p.Cases.Input].Pin())
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Join(dir, p.Cases.File))
	if err != nil {
		return err
	}
	var list struct {
		Cases []struct{ ID, Category, Prompt string }
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return fmt.Errorf("%s: %w", p.Cases.File, err)
	}
	for _, c := range list.Cases {
		p.Queue = append(p.Queue, Task{ID: c.ID, Group: c.Category, Origin: p.Cases.File, Prompt: c.Prompt, Checks: Checks{Works: []string{"facts"}}})
	}
	return nil
}

func strict(path string, into any) error {
	meta, err := toml.DecodeFile(path, into)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if extra := meta.Undecoded(); len(extra) > 0 {
		return fmt.Errorf("%s: unknown field %s", path, extra[0])
	}
	return nil
}

func (p *Plan) validate() error {
	if _, ok := adapters[p.Adapter]; !ok {
		return fmt.Errorf("adapter %q is unknown", p.Adapter)
	}
	if p.Agent == "" || p.CheckCommand == "" || p.Lib == "" || p.MaxSessionUSD <= 0 || p.SessionTimeout.Duration <= 0 || len(p.Arms) == 0 || len(p.Queue) == 0 || len(p.Sizes) == 0 {
		return fmt.Errorf("agent, check, lib, max_session_usd, session_timeout, arms, tasks and sizes are required")
	}
	if p.CheckSeconds < 0 || p.CheckSeconds > mostSeconds {
		return fmt.Errorf("check_seconds must be between 1 and %d", mostSeconds)
	}
	if len(p.Models) == 0 {
		return errors.New("the plan names no model")
	}
	for _, model := range p.Models {
		if p.Prices[model].Output <= 0 {
			return fmt.Errorf("the model %q has no price", model)
		}
	}
	for name, in := range p.Inputs {
		if (in.Kind == "git" && !hexCommit.MatchString(in.Commit)) || (in.Kind != "git" && !hexSum.MatchString(in.SHA256)) {
			return fmt.Errorf("input %s is not pinned", name)
		}
	}
	if slices.ContainsFunc(p.Reach, func(host string) bool { _, _, err := net.SplitHostPort(host); return err != nil }) {
		return fmt.Errorf("reach has %q, and it needs hosts with their port, such as api.anthropic.com:443", p.Reach)
	}
	if p.OrderSeed == "" {
		return errors.New("order_seed is needed, so that the random order of the arms can be repeated")
	}
	if p.Arms[0].Role != "baseline" {
		return fmt.Errorf("the first arm must be the baseline")
	}
	swallows := func(command string) bool { return strings.HasSuffix(strings.TrimSpace(command), "\\") }
	if swallows(p.Agent) || swallows(p.Talk) {
		return errors.New("the agent command ends with a backslash, which would swallow the flags of an arm")
	}
	if p.SignIn.Licence == "" || p.SignIn.Key == "" {
		return fmt.Errorf("sign_in needs the names of the variables for a licence and for a key")
	}
	names := map[string]bool{}
	for _, a := range p.Arms {
		for _, name := range slices.Concat([]string{p.SignIn.Licence, p.SignIn.Key}, p.SignIn.Never) {
			if p.Env[name]+a.Env[name] != "" {
				return fmt.Errorf("%s must come from the environment, not from the plan", name)
			}
		}
		if a.Name == "" || names[a.Name] {
			return fmt.Errorf("arm %q is empty or repeated", a.Name)
		}
		if a.Role == "tool" && len(a.Path)+len(a.Inputs) > 0 && a.Version != "" && a.Release == "" {
			return fmt.Errorf("arm %s prints its version, so it also needs the release that it must be", a.Name)
		}
		if (a.Beside == "") != (a.Ready == "") {
			return fmt.Errorf("arm %s needs beside and ready together", a.Name)
		}
		if err := p.validateSkill(a); err != nil {
			return err
		}
		names[a.Name] = true
		if err := p.known(slices.Concat(a.Inputs, p.AgentInputs, p.CheckInputs)); err != nil {
			return err
		}
	}
	if err := errors.Join(p.validateTasks(), p.validateParts()); err != nil {
		return err
	}
	return p.validateCaps()
}

func (p *Plan) known(inputs []string) error {
	for _, in := range inputs {
		if _, ok := p.Inputs[in]; !ok {
			return fmt.Errorf("input %q is not declared", in)
		}
	}
	return nil
}

func (p *Plan) validateTasks() error {
	ids := map[string]bool{}
	for _, t := range p.Queue {
		if (t.Dir != "" && t.ID != filepath.Base(t.Dir)) || ids[t.ID] || t.Group == "" || t.Prompt == "" && len(t.Requests) == 0 || len(t.Checks.Works) == 0 {
			return fmt.Errorf("task %q needs its own id, equal to its folder, a group, a prompt or requests.toml, and checks", t.ID)
		}
		if t.Repo != "" {
			if err := p.known([]string{t.Repo}); err != nil {
				return err
			}
		}
		if err := p.validateEnv(t); err != nil {
			return fmt.Errorf("task %s: %w", t.ID, err)
		}
		if err := p.validateMore(t); err != nil {
			return fmt.Errorf("task %s: %w", t.ID, err)
		}
		ids[t.ID] = true
	}
	for name, s := range p.Sizes {
		if s.Runs < 1 || s.MaxTotalUSD <= 0 {
			return fmt.Errorf("size %s needs runs and max_total_usd", name)
		}
		if s.TooEasyPct < 0 || s.TooEasyPct >= 100 {
			return fmt.Errorf("size %s: too_easy_pct is a share below 100", name)
		}
		for _, id := range slices.Concat(s.Tasks, slices.Collect(maps.Keys(s.RunsOf))) {
			if !ids[id] || s.RunsFor(id) < 1 {
				return fmt.Errorf("size %s names the unknown task %q, or gives it no run", name, id)
			}
		}
	}
	return nil
}

func (p *Plan) validateEnv(t Task) error {
	taken := slices.Concat([]string{"PATH", "HOME", p.SignIn.Licence, p.SignIn.Key}, p.SignIn.Never, slices.Collect(maps.Keys(p.Env)))
	for _, a := range p.Arms {
		taken = slices.AppendSeq(taken, maps.Keys(a.Env))
	}
	for name := range t.Env {
		if slices.Contains(taken, name) {
			return fmt.Errorf("env must not replace %s", name)
		}
	}
	return nil
}

func (p *Plan) validateMore(t Task) error {
	if err := t.validateRequests(); err != nil {
		return err
	}
	if t.Person != nil {
		if p.Talk == "" || speakers[p.Adapter] == nil {
			return errors.New("a person needs talk in the plan and an adapter that can pass on messages")
		}
		if err := t.Person.validate(); err != nil {
			return err
		}
	}
	if len(t.Then) > 0 && (t.Person != nil || len(t.Requests) > 0 || p.Talk == "" || speakers[p.Adapter] == nil) {
		return errors.New("questions that follow need talk in the plan and no person and no other wordings")
	}
	for _, s := range t.Second {
		if s.Prompt == "" || len(s.Checks.Works) == 0 || len(s.Keep) == 0 || (s.Side != "none" && s.Side != "same") {
			return errors.New("a second session needs keep, side, prompt and checks")
		}
		for _, name := range s.Keep {
			if _, err := filepath.Match(name, ""); err != nil || !filepath.IsLocal(name) {
				return fmt.Errorf("%q is no path below /work", name)
			}
		}
		if s.Patch != "" && (filepath.Base(s.Patch) != s.Patch || !t.has(s.Patch)) {
			return fmt.Errorf("the patch %q is no file of the task", s.Patch)
		}
	}
	return nil
}

func (t Task) sessions() int { return 1 + len(t.Second) }

// Work returns the tasks of one size; a size that names none takes all of them.
func (p *Plan) Work(s Size) []Task {
	return slices.Concat(p.stages(s)...)
}

func (p *Plan) stages(s Size) [][]Task {
	out := make([][]Task, 2)
	for _, t := range p.Queue {
		if len(s.Tasks) > 0 && !slices.Contains(s.Tasks, t.ID) {
			continue
		}
		stage := 0
		if slices.Contains(p.Later, t.ID) {
			stage = 1
		}
		out[stage] = append(out[stage], t)
	}
	return out
}

// Fingerprint covers all that can change a number of any session, but no task and no number of sessions.
func (p *Plan) Fingerprint() (string, error) {
	fixed, folders := p.fixed()
	return hashOf([]any{sandbox.Image, fixed}, slices.Concat([]string{p.lib()}, p.judges(), folders))
}

func (p *Plan) fixed() (fixed Plan, folders []string) {
	fixed = *p
	fixed.Sizes, fixed.Estimate, fixed.Dir, fixed.Queue, fixed.Models, fixed.Later, fixed.Parts, fixed.Order = nil, Estimate{}, "", nil, nil, nil, nil, nil
	fixed.Inputs = map[string]Input{}
	shared := slices.Concat(p.AgentInputs, p.CheckInputs)
	for _, a := range p.Arms {
		shared = append(shared, a.Inputs...)
		if a.Folder != "" {
			folders = append(folders, filepath.Join(p.Dir, a.Folder))
		}
	}
	for _, name := range shared {
		fixed.Inputs[name] = p.Inputs[name]
	}
	return fixed, folders
}

// Settings returns for each task what its sessions depend on, so a task can be added without touching the others.
func (p *Plan) Settings() (map[string]string, error) {
	shared, err := p.Fingerprint()
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, t := range p.Queue {
		dirs := []string{}
		if t.Dir != "" {
			dirs = append(dirs, t.Dir)
		}
		if out[t.ID], err = hashOf([]any{shared, t, p.Inputs[t.Repo]}, dirs); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func hashOf(values []any, dirs []string) (string, error) {
	raw, err := json.Marshal(values)
	if err != nil {
		return "", err
	}
	return hashText(raw, dirs)
}

func hashText(raw []byte, dirs []string) (string, error) {
	sum := sha256.New()
	sum.Write(raw)
	for _, dir := range dirs {
		if err := hashDir(sum, dir); err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

func (p *Plan) lib() string { return filepath.Join(p.Dir, p.Lib) }

func (p *Plan) promised() string {
	beside := filepath.Dir(p.lib())
	if dir := filepath.Join(beside, promisedFolder); isDir(dir) {
		return dir
	}
	return filepath.Join(filepath.Dir(beside), promisedFolder)
}

func isDir(name string) bool {
	info, err := os.Stat(name)
	return err == nil && info.IsDir()
}

func hashDir(sum interface{ Write([]byte) (int, error) }, dir string) error {
	root, hidden := os.DirFS(dir), filepath.Base(dir) == checkFolder
	kept := earlier.Folder + "/" + earlier.Kept
	_, none := fs.Stat(root, kept)
	return fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path == factsFile && !hidden || none == nil && path != kept && strings.HasPrefix(path, earlier.Folder+"/") {
			return err
		}
		raw, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		fmt.Fprintf(sum, "%s/%s %d\n%s", filepath.Base(dir), path, len(raw), raw)
		return nil
	})
}

// Cost prices tokens by model; ok is false when a model has no price in the plan.
func (p *Plan) Cost(byModel map[string]Tokens) (usd float64, ok bool) {
	for model, t := range byModel {
		price, found := p.Prices[model]
		if !found {
			return 0, false
		}
		usd += t.at(price)
	}
	return usd, len(byModel) > 0
}
