// Package manifest reads cases/<id>/case.toml and refuses anything ambiguous.
package manifest

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// Kinds of evidence, from the one a reader has to trust least to the one trusted most.
const (
	Executed  = "executed"
	Recorded  = "recorded"
	Published = "published"
)

// Baseline is the role of the arm every other one is compared with.
const Baseline = "baseline"

// Made is the kind of an input that a command makes from other inputs.
const Made = "made"

const (
	project   = "project"
	ourselves = "this-bench"
)

// SmallestChange is the share of the value without the tool by which an example must move, up or down, to count as
// changed, unless the case names another. We chose it on 2026-12-24, before the first result that uses it was read.
const SmallestChange = 0.01

// Case is a valid case file. A Draft was declared before its first run, so it has no result yet.
type Case struct {
	Dir      string
	ID       string
	Draft    bool
	Title    string
	Short    string
	Note     string
	Question string
	Limits   string
	NoSaving string
	Pages    string
	// PublicWith names the release that makes the program of a case public. Until then verify does not measure it
	// again, and no page says that one can get it.
	PublicWith     string
	Apart          string
	Function       string
	Order          int
	ExpectItems    int
	SmallestChange float64
	Independent    string
	Harness        result.Harness
	Exhibits       []Exhibit
	Source         Source
	Inputs         result.Ordered[result.Input]
	Arms           []result.Arm
	Comparisons    []Pair
	Metrics        []result.Metric
	Answers        []result.AnswerCheck
	Items          []Item
	Overhead       []Overhead
	Claims         []Claim
	Promises       []Promise
}

// Source says where the measured texts or numbers come from.
type Source struct {
	Evidence      string   `toml:"evidence"`
	Cwd           string   `toml:"cwd"`
	Path          []string `toml:"path"`
	AllowOversize bool     `toml:"allow_oversize"`
	File          string   `toml:"file"`
	IDField       string   `toml:"id_field"`
	ArmField      string   `toml:"arm_field"`
	GroupField    string   `toml:"group_field"`
	FamilyField   string   `toml:"family_field"`
	// NoteField has a sentence of the source about an item, such as why there was nothing to compare.
	NoteField string `toml:"note_field"`
	// RunField numbers the runs: run n of one side and run n of another one had the same wording and belong together.
	RunField string `toml:"run_field"`
	// FirstPart marks a recording that has not reached the size that was fixed before it.
	FirstPart bool `toml:"first_part"`
}

// Pair is one comparison and the thesis stated before measuring it.
type Pair struct {
	Arm     string `toml:"arm"`
	Against string `toml:"against"`
	Thesis  string `toml:"thesis"`
	// Main marks a question that the case names before anything is recorded; the main ones are corrected apart.
	Main bool `toml:"main"`
}

// Item is one thing to measure; Fields fill the {field} marks of the commands.
// Items of one Family resemble each other, so together they are one piece of evidence.
type Item struct {
	ID        string
	Group     string
	Family    string
	Facts     []Kind
	Answers   []result.Answer
	Neutral   []result.Answer
	SortLines bool
	// Closed keeps every text of the item out of what is published, because of the licence of its source.
	Closed bool
	Fields map[string]string
}

// Kind is one sort of fact of an item; Name is empty when the item has a single pattern.
type Kind struct {
	Name    string
	Pattern *regexp.Regexp
}

// Exhibit is a command that prints a piece of a pinned source, such as a task or its hidden check.
type Exhibit struct {
	Title  string `toml:"title"`
	Item   string `toml:"item"`
	Source string `toml:"source"`
	Run    string `toml:"run"`
}

// Overhead is a command that prints the text a tool adds by itself, once per session or once per turn.
type Overhead struct {
	Name     string   `toml:"name"`
	Per      string   `toml:"per"`
	Run      string   `toml:"run"`
	Stdin    string   `toml:"stdin"`
	JSONPath []string `toml:"json_path"`
}

// Claim is a number published by the project of the tool.
type Claim struct {
	Arm       string  `toml:"arm"`
	Against   string  `toml:"against"`
	Metric    string  `toml:"metric"`
	Stat      string  `toml:"stat"`
	Published float64 `toml:"published"`
	Tolerance float64 `toml:"tolerance"`
	Where     string  `toml:"where"`
}

type file struct {
	ID          string           `toml:"id"`
	Draft       bool             `toml:"draft"`
	Title       string           `toml:"title"`
	Short       string           `toml:"short"`
	Note        string           `toml:"note"`
	Question    string           `toml:"question"`
	Limits      string           `toml:"limits"`
	NoSaving    string           `toml:"no_saving"`
	Apart       string           `toml:"apart"`
	Function    string           `toml:"function"`
	Pages       string           `toml:"pages"`
	PublicWith  string           `toml:"public_with"`
	Order       int              `toml:"order"`
	ExpectItems int              `toml:"expect_items"`
	Smallest    *float64         `toml:"smallest_change"`
	Independent string           `toml:"independent_items"`
	Harness     harness          `toml:"harness"`
	Exhibits    []Exhibit        `toml:"exhibits"`
	Source      Source           `toml:"source"`
	Inputs      map[string]input `toml:"inputs"`
	Arms        []arm            `toml:"arms"`
	Comparisons []Pair           `toml:"comparisons"`
	Metrics     []metric         `toml:"metrics"`
	Answers     []answerCheck    `toml:"answer_checks"`
	Items       []map[string]any `toml:"items"`
	Overhead    []Overhead       `toml:"overhead"`
	Claims      []Claim          `toml:"claims"`
	Promises    []promise        `toml:"promises"`
}

type harness struct {
	Board          string `toml:"board"`
	Concept        string `toml:"concept"`
	Agent          string `toml:"agent"`
	Model          string `toml:"model"`
	Tasks          string `toml:"tasks"`
	Runs           string `toml:"runs"`
	Isolation      string `toml:"isolation"`
	Judge          string `toml:"judge"`
	Quality        string `toml:"quality"`
	MeasuredBy     string `toml:"measured_by"`
	MeasuredByKind string `toml:"measured_by_kind"`
	Independent    bool   `toml:"-"`
	Date           string `toml:"date"`
	Example        string `toml:"example"`
	Sessions       int    `toml:"sessions"`
	SessionsURL    string `toml:"sessions_url"`
	Provisional    string `toml:"provisional"`
}

type input struct {
	Kind   string   `toml:"kind"`
	URL    string   `toml:"url"`
	Commit string   `toml:"commit"`
	SHA256 string   `toml:"sha256"`
	Depth  int      `toml:"depth"`
	From   []string `toml:"from"`
	Run    string   `toml:"run"`
}

type answerCheck struct {
	Name     string   `toml:"name"`
	Patterns []string `toml:"patterns"`
	Named    []string `toml:"named"`
	Wrong    string   `toml:"wrong"`
}

type arm struct {
	Name string `toml:"name"`
	Role string `toml:"role"`
	Key  string `toml:"key"`
	Run  string `toml:"run"`
	Hook string `toml:"hook"`
	Why  string `toml:"why"`

	Tool     *result.Tool     `toml:"tool"`
	Plain    string           `toml:"plain"`
	Sentence string           `toml:"sentence"`
	Asks     string           `toml:"asks"`
	Pasted   string           `toml:"pasted"`
	Ours     bool             `toml:"ours"`
	Pages    string           `toml:"pages"`
	Waits    string           `toml:"waits"`
	ToolRuns *result.ToolRuns `toml:"tool_runs"`
}

type metric struct {
	Name      string `toml:"name"`
	Better    string `toml:"better"`
	Field     string `toml:"field"`
	YesNo     bool   `toml:"yes_no"`
	Question  *bool  `toml:"question"`
	AskedLate bool   `toml:"asked_late"`
}

// Load reads the case file of a folder; the error names the folder and the first problem found.
func Load(dir string) (Case, error) {
	c, err := read(dir)
	if err == nil {
		err = c.check()
	}
	if err != nil {
		return Case{}, fmt.Errorf("%s: %w", filepath.Base(dir), err)
	}
	return c, nil
}

func read(dir string) (Case, error) {
	var f file
	meta, err := toml.DecodeFile(filepath.Join(dir, "case.toml"), &f)
	if err != nil {
		return Case{}, err
	}
	for _, unknown := range meta.Undecoded() {
		if inItem := len(unknown) > 2 && unknown[0] == "items"; !inItem {
			return Case{}, fmt.Errorf("unknown key %q", unknown.String())
		}
	}
	for _, key := range []string{
		"board", "concept", "agent", "model", "tasks", "runs", "isolation", "judge", "quality", "measured_by", "measured_by_kind", "example",
	} {
		if !meta.IsDefined("harness", key) {
			return Case{}, fmt.Errorf("[harness] needs %q", key)
		}
	}
	c := Case{
		Dir: dir, ID: f.ID, Draft: f.Draft, Title: f.Title, Short: strings.TrimSpace(f.Short), Note: strings.TrimSpace(f.Note), Question: f.Question, Limits: f.Limits, NoSaving: strings.TrimSpace(f.NoSaving), Apart: strings.TrimSpace(f.Apart), Function: strings.TrimSpace(f.Function), Order: f.Order, Pages: f.Pages, PublicWith: f.PublicWith, ExpectItems: f.ExpectItems, Independent: strings.TrimSpace(f.Independent),
		Harness: result.Harness(f.Harness), Exhibits: f.Exhibits, Source: f.Source, Comparisons: f.Comparisons, Overhead: f.Overhead, Claims: f.Claims,
	}
	c.SmallestChange = SmallestChange
	if f.Smallest != nil {
		c.SmallestChange = *f.Smallest
	}
	c.Harness.Independent = c.Harness.MeasuredByKind == ourselves
	for _, key := range meta.Keys() {
		if len(key) == 2 && key[0] == "inputs" {
			c.Inputs.Set(key[1], result.Input(f.Inputs[key[1]]))
		}
	}
	for _, a := range f.Arms {
		if a.Pasted != "" && a.Pages == "" {
			a.Pages = f.Pages
		}
		c.Arms = append(c.Arms, result.Arm(a))
	}
	for _, m := range f.Metrics {
		c.Metrics = append(c.Metrics, result.Metric(m))
	}
	for _, a := range f.Answers {
		c.Answers = append(c.Answers, result.AnswerCheck(a))
	}
	if c.Promises, err = compiled(f.Promises); err != nil {
		return Case{}, err
	}
	kinds := kindsOfItems(meta)
	for i, raw := range f.Items {
		item, err := readItem(raw, kinds[i])
		if err != nil {
			return Case{}, fmt.Errorf("item %d: %w", i+1, err)
		}
		c.Items = append(c.Items, item)
	}
	return c, nil
}

func kindsOfItems(meta toml.MetaData) map[int][]string {
	kinds := map[int][]string{}
	at := -1
	for _, key := range meta.Keys() {
		switch {
		case key[0] != "items":
		case len(key) == 1:
			at++
		case len(key) == 3 && key[1] == "facts":
			kinds[at] = append(kinds[at], key[2])
		}
	}
	return kinds
}

func readItem(raw map[string]any, kinds []string) (Item, error) {
	item := Item{Fields: map[string]string{}}
	for key, value := range raw {
		if key == "sort_lines" || key == "closed_texts" {
			is, ok := value.(bool)
			if !ok {
				return Item{}, fmt.Errorf("%s must be true or false", key)
			}
			if key == "sort_lines" {
				item.SortLines = is
			} else {
				item.Closed = is
			}
			continue
		}
		if table, ok := value.(map[string]any); ok && key == "facts" {
			if err := item.readKinds(table, kinds); err != nil {
				return Item{}, err
			}
			continue
		}
		if key == "answers" || key == "neutral" {
			known, err := readAnswers(value)
			if err != nil {
				return Item{}, fmt.Errorf("%s %w", key, err)
			}
			if key == "answers" {
				item.Answers = known
			} else {
				item.Neutral = known
			}
			continue
		}
		text, ok := value.(string)
		if !ok {
			return Item{}, fmt.Errorf("%s must be a text", key)
		}
		item.Fields[key] = text
	}
	item.ID, item.Group, item.Family = item.Fields["id"], item.Fields["group"], item.Fields["family"]
	if facts, given := item.Fields["facts"]; given {
		if err := item.addKind("", facts); err != nil {
			return Item{}, err
		}
	}
	return item, nil
}

func (i *Item) readKinds(table map[string]any, order []string) error {
	if len(table) == 0 || len(order) != len(table) {
		return errors.New("facts needs one pattern for each kind")
	}
	for _, kind := range order {
		pattern, ok := table[kind].(string)
		if !ok {
			return fmt.Errorf("facts.%s must be a text", kind)
		}
		if err := i.addKind(kind, pattern); err != nil {
			return err
		}
	}
	return nil
}

func (i *Item) addKind(name, facts string) error {
	pattern, err := regexp.Compile("(?m)" + facts)
	if err != nil {
		return err
	}
	if pattern.NumSubexp() > 1 {
		return fmt.Errorf("the facts pattern %s has more than one group", facts)
	}
	i.Facts = append(i.Facts, Kind{name, pattern})
	return nil
}

// Baseline returns the name of the arm that shows the original.
func (c Case) Baseline() string {
	at := slices.IndexFunc(c.Arms, func(a result.Arm) bool { return a.Role == Baseline })
	return c.Arms[at].Name
}

var mark = regexp.MustCompile(`\{(\w+)\}`)

// Commands returns what each arm runs for one item, before any hook changes it.
func (c Case) Commands(item Item) result.Ordered[string] {
	out := make(result.Ordered[string], 0, len(c.Arms))
	for _, a := range c.Arms {
		run := mark.ReplaceAllStringFunc(a.Run, func(m string) string { return item.Fields[m[1:len(m)-1]] })
		out.Set(a.Name, run)
	}
	return out
}
