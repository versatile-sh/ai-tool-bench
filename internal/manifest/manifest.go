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

const (
	project   = "project"
	ourselves = "this-bench"
)

// Case is a valid case file.
type Case struct {
	Dir         string
	ID          string
	Title       string
	Question    string
	Limits      string
	NoSaving    string
	Order       int
	ExpectItems int
	Independent string
	Harness     result.Harness
	Exhibits    []Exhibit
	Source      Source
	Inputs      result.Ordered[result.Input]
	Arms        []result.Arm
	Comparisons []Pair
	Metrics     []result.Metric
	Items       []Item
	Overhead    []Overhead
	Claims      []Claim
	Promises    []Promise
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
	SortLines bool
	Fields    map[string]string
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
	Title       string           `toml:"title"`
	Question    string           `toml:"question"`
	Limits      string           `toml:"limits"`
	NoSaving    string           `toml:"no_saving"`
	Order       int              `toml:"order"`
	ExpectItems int              `toml:"expect_items"`
	Independent string           `toml:"independent_items"`
	Harness     harness          `toml:"harness"`
	Exhibits    []Exhibit        `toml:"exhibits"`
	Source      Source           `toml:"source"`
	Inputs      map[string]input `toml:"inputs"`
	Arms        []arm            `toml:"arms"`
	Comparisons []Pair           `toml:"comparisons"`
	Metrics     []metric         `toml:"metrics"`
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
	Kind   string `toml:"kind"`
	URL    string `toml:"url"`
	Commit string `toml:"commit"`
	SHA256 string `toml:"sha256"`
	Depth  int    `toml:"depth"`
}

type arm struct {
	Name string `toml:"name"`
	Role string `toml:"role"`
	Key  string `toml:"key"`
	Run  string `toml:"run"`
	Hook string `toml:"hook"`
	Why  string `toml:"why"`

	ToolRuns *result.ToolRuns `toml:"tool_runs"`
}

type metric struct {
	Name   string `toml:"name"`
	Better string `toml:"better"`
	Field  string `toml:"field"`
	YesNo  bool   `toml:"yes_no"`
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
		Dir: dir, ID: f.ID, Title: f.Title, Question: f.Question, Limits: f.Limits, NoSaving: strings.TrimSpace(f.NoSaving), Order: f.Order, ExpectItems: f.ExpectItems, Independent: strings.TrimSpace(f.Independent),
		Harness: result.Harness(f.Harness), Exhibits: f.Exhibits, Source: f.Source, Comparisons: f.Comparisons, Overhead: f.Overhead, Claims: f.Claims,
	}
	c.Harness.Independent = c.Harness.MeasuredByKind == ourselves
	for _, key := range meta.Keys() {
		if len(key) == 2 && key[0] == "inputs" {
			c.Inputs.Set(key[1], result.Input(f.Inputs[key[1]]))
		}
	}
	for _, a := range f.Arms {
		c.Arms = append(c.Arms, result.Arm(a))
	}
	for _, m := range f.Metrics {
		c.Metrics = append(c.Metrics, result.Metric(m))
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
		if key == "sort_lines" {
			sorted, ok := value.(bool)
			if !ok {
				return Item{}, fmt.Errorf("%s must be true or false", key)
			}
			item.SortLines = sorted
			continue
		}
		if table, ok := value.(map[string]any); ok && key == "facts" {
			if err := item.readKinds(table, kinds); err != nil {
				return Item{}, err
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
