package manifest

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/measure"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

var (
	commit    = regexp.MustCompile(`^[0-9a-f]{40}$`)
	digest    = regexp.MustCompile(`^[0-9a-f]{64}$`)
	inputName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	fileName  = regexp.MustCompile(`^\w[\w.-]*$`)
)

const (
	mostUnchanged = 0.05
	mostQuestions = 10
	longestShort  = 40
	longestNote   = 90
)

var askedMore = []string{"graphify-sessions", "work-esbuild-paste", "work-esbuild-repo"}

func (c Case) check() error {
	if c.Pages != "" && !kindOfPage(c.Pages) {
		return fmt.Errorf("pages is %q or %q", result.WithFields, result.WithoutFields)
	}
	if c.ID != filepath.Base(c.Dir) {
		return errors.New("id must equal the folder name")
	}
	for _, required := range []struct {
		key     string
		present bool
	}{
		{"title", c.Title != ""},
		{"question", c.Question != ""},
		{"limits", c.Limits != ""},
		{"expect_items", c.ExpectItems > 0},
		{"arms", len(c.Arms) > 0},
		{"comparisons", len(c.Comparisons) > 0},
		{"metrics", len(c.Metrics) > 0},
		{"source", c.Source.Evidence != ""},
	} {
		if !required.present {
			return fmt.Errorf("missing %q", required.key)
		}
	}
	if len(c.Short) > longestShort {
		return fmt.Errorf("short names the jobs in a table, so it has at most %d characters, got %d", longestShort, len(c.Short))
	}
	if len(c.Note) > longestNote {
		return fmt.Errorf("note stands beside a number, so it has at most %d characters, got %d", longestNote, len(c.Note))
	}
	if c.SmallestChange < 0 || c.SmallestChange > mostUnchanged {
		return fmt.Errorf("smallest_change is a share from 0 to %.2f of the value without the tool, got %g", mostUnchanged, c.SmallestChange)
	}
	return errors.Join(c.checkHarness(), c.checkInputs(), c.checkArms(), c.checkMetrics(), c.checkSource(), c.checkItems(), c.checkAnswers(), c.checkFamilies(), c.checkOverhead(), c.checkClaims(), c.checkPromises())
}

func (c Case) checkHarness() error {
	h := c.Harness
	for _, text := range []string{
		h.Board, h.Concept, h.Agent, h.Model, h.Tasks, h.Runs, h.Isolation, h.Judge, h.Quality, h.MeasuredBy, h.Example,
	} {
		if strings.TrimSpace(text) == "" {
			return errors.New("[harness] has an empty field")
		}
	}
	if kinds := []string{project, ourselves}; !slices.Contains(kinds, h.MeasuredByKind) {
		return fmt.Errorf("[harness] measured_by_kind is one of: %s", strings.Join(kinds, ", "))
	}
	if h.Sessions < 0 || (h.Sessions == 0) != (h.SessionsURL == "") {
		return errors.New("[harness] sessions and sessions_url go together")
	}
	for i, e := range c.Exhibits {
		if e.Title == "" || e.Source == "" || e.Run == "" {
			return fmt.Errorf("exhibit %d: needs title, source and run", i+1)
		}
	}
	return nil
}

func (c Case) checkInputs() error {
	for i, e := range c.Inputs {
		name, spec := e.Key, e.Value
		switch {
		case !inputName.MatchString(name):
			return fmt.Errorf("input %q: use small letters, digits and _, because the name becomes a variable", name)
		case spec.Kind == Made:
			if err := checkMade(name, spec, c.Inputs[:i]); err != nil {
				return err
			}
			continue
		case spec.From != nil || spec.Run != "":
			return fmt.Errorf("%s: only an input of the kind %s has from and run", name, Made)
		case spec.URL == "":
			return fmt.Errorf("%s: missing url", name)
		}
		switch spec.Kind {
		case "git":
			if !commit.MatchString(spec.Commit) || spec.SHA256 != "" {
				return fmt.Errorf("%s: pin a full commit, not a branch or a tag", name)
			}
		case "archive", "file":
			if !digest.MatchString(spec.SHA256) || spec.Commit != "" || spec.Depth != 0 {
				return fmt.Errorf("%s: a download needs a sha256, and only that", name)
			}
		default:
			return fmt.Errorf("%s: unknown input kind %q", name, spec.Kind)
		}
	}
	return nil
}

func checkMade(name string, spec result.Input, before result.Ordered[result.Input]) error {
	if spec.URL != "" || spec.Commit != "" || spec.SHA256 != "" || spec.Depth != 0 || strings.TrimSpace(spec.Run) == "" || len(spec.From) == 0 {
		return fmt.Errorf("%s: an input of the kind %s needs from and run, and only them", name, Made)
	}
	for _, source := range spec.From {
		if _, known := before.Get(source); !known {
			return fmt.Errorf("%s: it is made from %q, which is not an input above it", name, source)
		}
	}
	return nil
}

func (c Case) checkArms() error {
	names := map[string]bool{}
	baselines := 0
	for _, a := range c.Arms {
		if a.Hook != "" && (a.Role == Baseline || c.Source.Evidence != Executed) {
			return fmt.Errorf("%s: a hook belongs to a tool in an executed case", a.Name)
		}
		if a.Why != "" && a.Role != Baseline {
			return fmt.Errorf("%s: why explains only the baseline", a.Name)
		}
		if u := a.ToolRuns; u != nil && (a.Role == Baseline || u.Used < 0 || u.Of < 1 || u.Used > u.Of || u.Where == "") {
			return fmt.Errorf("%s: tool_runs belongs to a tool and needs used, of and where", a.Name)
		}
		if err := c.checkTool(a); err != nil {
			return err
		}
		if !fileName.MatchString(a.Name) || names[a.Name] {
			return fmt.Errorf("arm %q: a name is unique and has no spaces", a.Name)
		}
		names[a.Name] = true
		switch a.Role {
		case Baseline:
			baselines++
		case "control", "candidate":
		default:
			return fmt.Errorf("%s: unknown arm role %q", a.Name, a.Role)
		}
	}
	if c.Function != "" && slices.ContainsFunc(c.Arms, func(a result.Arm) bool { return a.Role == "candidate" && a.Tool == nil }) {
		return errors.New("a case about one function names the tool of each candidate")
	}
	if baselines != 1 {
		return fmt.Errorf("%d baseline arms, one is needed", baselines)
	}
	seen := map[[2]string]bool{}
	for _, p := range c.Comparisons {
		key := [2]string{p.Arm, p.Against}
		switch {
		case !names[p.Arm] || !names[p.Against] || p.Arm == p.Against:
			return fmt.Errorf("comparison %s vs %s names an unknown arm", p.Arm, p.Against)
		case seen[key]:
			return fmt.Errorf("comparison %s vs %s is given twice", p.Arm, p.Against)
		case p.Thesis == "":
			return fmt.Errorf("say the thesis of %s vs %s before measuring it", p.Arm, p.Against)
		}
		seen[key] = true
	}
	return c.checkMain()
}

func (c Case) checkTool(a result.Arm) error {
	if a.Plain != "" && (a.Tool != nil || a.Role != "control") {
		return fmt.Errorf("%s: a plain way is a control and has no tool", a.Name)
	}
	if a.Sentence != "" && (a.Tool != nil || a.Plain != "" || a.Role != "control" || c.Source.Evidence != Recorded) {
		return fmt.Errorf("%s: a sentence for the instructions is a control of a recording and has no tool", a.Name)
	}
	if a.Asks != "" && (a.Tool == nil && a.Plain == "" || c.Function != "" || c.Source.Evidence != Recorded) {
		return fmt.Errorf("%s: only the tool or the plain way of a recording without a function can ask something of the whole job", a.Name)
	}
	if a.Ours && a.Tool == nil && a.Plain == "" {
		return fmt.Errorf("%s: ours stands on a tool or a plain way that we made", a.Name)
	}
	if a.Waits != "" && (!a.Ours || a.Waits != result.ForARecording && a.Waits != result.ForAPerson) {
		return fmt.Errorf("%s: only a way of ours waits, for a %q or a %q", a.Name, result.ForARecording, result.ForAPerson)
	}
	if a.Pages != "" && (a.Pasted == "" || c.Pages != "" && a.Pages != c.Pages || !kindOfPage(a.Pages)) {
		return fmt.Errorf("%s: pages is %q or %q, on a pasted side, and as the case says", a.Name, result.WithFields, result.WithoutFields)
	}
	if a.Pasted != "" {
		test, side, both := strings.Cut(a.Pasted, "/")
		if a.Tool == nil && a.Plain == "" || a.Asks != "" || c.Function != "" || c.Source.Evidence != Recorded || !both || test == "" || side == "" {
			return fmt.Errorf("%s: pasted names a test and its side, as test/side, on a tool or a plain way of a recording without a function", a.Name)
		}
	}
	if a.Tool == nil {
		return nil
	}
	_, known := c.Inputs.Get(a.Tool.Input)
	known = known || a.Tool.Input == "" && c.Source.Evidence == Recorded
	if a.Role == Baseline || a.Tool.Name == "" || a.Tool.Version == "" || !known {
		return fmt.Errorf("%s: a tool needs name, version and the input that holds it, which only a recording leaves out; the baseline has none", a.Name)
	}
	return nil
}

func (c Case) checkMain() error {
	reference, marked := "", 0
	for _, p := range c.Comparisons {
		if !p.Main {
			continue
		}
		if marked++; marked > 1 && p.Against != reference {
			return fmt.Errorf("%s vs %s: all main questions of a case are asked against the same side, here %s", p.Arm, p.Against, reference)
		}
		reference = p.Against
	}
	if marked > 0 && marked == len(c.Comparisons) {
		return errors.New("every comparison is marked as main: leave the mark out, all questions are then corrected together")
	}
	return nil
}

func (c Case) checkMetrics() error {
	sessions := c.Source.ArmField != ""
	names := map[string]bool{}
	for _, m := range c.Metrics {
		if m.Name == "" || names[m.Name] {
			return fmt.Errorf("metric %q: a name is needed, once", m.Name)
		}
		names[m.Name] = true
		if m.Better != "" && m.Better != "lower" && m.Better != "higher" {
			return fmt.Errorf("metric %q: better is lower or higher", m.Name)
		}
		if sessions != (m.Field != "") {
			return fmt.Errorf("metric %q: a list of sessions needs a field for each metric, and only such a list has fields", m.Name)
		}
		if strings.HasSuffix(m.Field, "_pct") != strings.HasSuffix(m.Name, " in percent") {
			return fmt.Errorf("metric %q: a share has a field that ends with _pct and a name that ends with \"in percent\", because a page shows its average and the sum of all others", m.Name)
		}
		if err := checkCounts(m); err != nil {
			return fmt.Errorf("metric %q: %w", m.Name, err)
		}
		if m.YesNo {
			continue
		}
		if _, known := measure.Builtin(m.Name, ""); !known && m.Field == "" {
			return fmt.Errorf("metric %q is not built in", m.Name)
		}
	}
	if c.Metrics[0].Name == "tokens" && !c.hasMetric("tokens_cl100k") {
		return errors.New("a case that decides on tokens also needs the metric tokens_cl100k, so that no verdict hangs on one counter")
	}
	if c.Metrics[0].YesNo {
		return errors.New("the first metric is the saving, so it cannot be a yes or no")
	}
	return c.checkQuestions()
}

func (c Case) checkQuestions() error {
	if !c.Metrics[0].Asked() {
		return errors.New("the first metric is the saving, so it is always a question")
	}
	first := slices.IndexFunc(c.Metrics, func(m result.Metric) bool { return m.YesNo })
	if first >= 0 && !c.Metrics[first].Asked() {
		return fmt.Errorf("metric %q: the first yes or no says whether quality held, so it is always a question", c.Metrics[first].Name)
	}
	asked := 0
	for _, m := range c.Metrics {
		if m.AskedLate && (!m.YesNo || !m.Asked()) {
			return fmt.Errorf("metric %q: only a yes or no that is a question can be asked late", m.Name)
		}
		if m.Question != nil && c.Source.RunField == "" {
			return fmt.Errorf("metric %q: only a recording with a run_field corrects all of its metrics, so only there can one be left out", m.Name)
		}
		if m.Asked() {
			asked++
		}
	}
	if c.Source.RunField != "" && asked > mostQuestions && !slices.Contains(askedMore, c.ID) {
		return fmt.Errorf("a recording asks %d questions at most and this one asks %d: say question = false at each metric that is only shown", mostQuestions, asked)
	}
	return nil
}

func checkCounts(m result.Metric) error {
	switch {
	case m.YesNo && m.Better != "":
		return errors.New("a yes or no has no better")
	case m.YesNo && m.Field == "":
		return errors.New("a yes or no comes from a list of sessions")
	}
	return nil
}

func (c Case) checkSource() error {
	s := c.Source
	for _, name := range append(slices.Clone(s.Path), s.Cwd) {
		top, _, _ := strings.Cut(name, "/")
		if _, known := c.Inputs.Get(top); name != "" && !known {
			return fmt.Errorf("source names the unknown input %q", top)
		}
	}
	switch s.Evidence {
	case Executed:
		if s.File != "" || s.ArmField != "" {
			return errors.New("an executed case has items, not a file")
		}
		return nil
	case Recorded, Published:
	default:
		return fmt.Errorf("evidence must be %s, %s or %s", Executed, Recorded, Published)
	}
	switch {
	case s.File == "":
		return errors.New("source.file is missing")
	case s.ArmField == "" || s.IDField == "":
		return errors.New("a list of sessions needs id_field and arm_field")
	case s.FirstPart && s.RunField == "":
		return errors.New("only a recording with a run_field has a first part")
	}
	return nil
}

func (c Case) checkItems() error {
	if c.Source.Evidence != Executed {
		if len(c.Items) > 0 {
			return errors.New("only an executed case lists items")
		}
		return nil
	}
	seen := map[string]bool{}
	for _, item := range c.Items {
		if !fileName.MatchString(item.ID) || seen[item.ID] {
			return fmt.Errorf("item %q: an id is unique and has no spaces", item.ID)
		}
		seen[item.ID] = true
		for _, a := range c.Arms {
			if a.Run == "" {
				return fmt.Errorf("%s: missing run", a.Name)
			}
			for _, field := range mark.FindAllStringSubmatch(a.Run, -1) {
				if _, given := item.Fields[field[1]]; !given {
					return fmt.Errorf("%s: %s needs the field %q", item.ID, a.Name, field[1])
				}
			}
		}
	}
	return nil
}

func (c Case) checkFamilies() error {
	families := slices.ContainsFunc(c.Items, func(i Item) bool { return i.Family != "" }) ||
		c.Source.FamilyField != ""
	switch {
	case families && c.Independent != "":
		return errors.New("the items have families, so independent_items cannot be true as well")
	case !families && c.Independent == "":
		return errors.New("no item has a family: give similar items the same family, " +
			"or say why each item is its own evidence, such as independent_items = \"each item is another repository\"")
	}
	return nil
}

func (c Case) declared(arm, against string) error {
	if slices.ContainsFunc(c.Comparisons, func(p Pair) bool { return p.Arm == arm && p.Against == against }) {
		return nil
	}
	return fmt.Errorf("%s vs %s is not one of the comparisons", arm, against)
}

func (c Case) hasMetric(name string) bool {
	return slices.ContainsFunc(c.Metrics, func(m result.Metric) bool { return m.Name == name && !m.YesNo })
}

func (c Case) checkOverhead() error {
	for _, o := range c.Overhead {
		if o.Name == "" || o.Run == "" || (o.Per != "session" && o.Per != "turn") {
			return fmt.Errorf("overhead %q: needs name, run, and per as session or turn", o.Name)
		}
	}
	return nil
}

func (c Case) checkClaims() error {
	for _, claim := range c.Claims {
		if err := c.declared(claim.Arm, claim.Against); err != nil {
			return fmt.Errorf("claim: %w", err)
		}
		if !c.hasMetric(claim.Metric) {
			return fmt.Errorf("claim about the unknown metric %q", claim.Metric)
		}
		if claim.Where == "" {
			return errors.New("claim: say where it was published")
		}
	}
	return nil
}

func kindOfPage(kind string) bool { return kind == result.WithFields || kind == result.WithoutFields }
