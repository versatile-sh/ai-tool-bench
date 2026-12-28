package session

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// The files of a published recording: the flat rows a case reads, and the rows of the recorder they come from.
const (
	MeasuresFile  = "measures.json"
	RecordingFile = "recording.json"
)

var (
	timeMetric  = regexp.MustCompile(`(?m)^field = "[a-z_]+_ms"$`)
	toolMetric  = regexp.MustCompile(`(?m)^field = "(tool_ms|phase_tool_ms|phase_rest_ms)"$`)
	metricHead  = regexp.MustCompile(`(?m)^\[\[metrics\]\]$`)
	caseID      = regexp.MustCompile(`(?m)^id = "([\w-]+)"$`)
	standsApart = regexp.MustCompile(`(?m)^apart = `)
	expected    = regexp.MustCompile(`(?m)^expect_items = (\d+)$`)
	warmMetric  = regexp.MustCompile(`(?m)^field = "cost_warm_usd"$`)
	toolRuns    = regexp.MustCompile(`(?m)^tool_runs = \{used = \d+, of = \d+, where = "(.*)"\}$`)
)

// Publication turns a recording into the folder of a case.
type Publication struct {
	Plan *Plan
	// Size is the one the case promises; with fewer sessions there is only a Progress.
	Size Size
	// Declared is the case file that was written before the recording.
	Declared string
	// Cases is the folder of all cases, and Root the one of the repository.
	Cases string
	Root  string
	// Readings are the files of the blind readers; a recording with free answers or unclear changes is not published without them.
	Readings []string
	// From is the folder of the recording, with the work of every session.
	From string
	// As is another id for the case. A second recording then stands beside the published one and counts nowhere.
	As string
}

// Declared is the case file of a plan, or of one part of it: case.toml beside plan.toml, cases/<part>.toml with parts.
// Another plan, such as reading.toml, has reading-case.toml or the folder reading/cases.
func Declared(plan, part string) string {
	dir, name := filepath.Dir(plan), strings.TrimSuffix(filepath.Base(plan), ".toml")
	if part == "" {
		return filepath.Join(dir, strings.TrimPrefix(name+"-case.toml", "plan-"))
	}
	if name == "plan" {
		name = ""
	}
	return filepath.Join(dir, name, "cases", part+".toml")
}

// ErrUnfinished means that sessions are missing, so nobody may look at a comparison yet.
var ErrUnfinished = errors.New("the recording is not finished")

// Progress says how far a recording is; it names no side, so nobody can choose when to stop by looking at a result.
type Progress struct {
	Case        string  `json:"case"`
	Provisional string  `json:"provisional"`
	Model       string  `json:"model"`
	Jobs        int     `json:"jobs"`
	PlannedJobs int     `json:"planned_jobs"`
	Sessions    int     `json:"sessions"`
	Planned     int     `json:"planned_sessions"`
	MeanUSD     float64 `json:"mean_list_price_usd"`
	Date        string  `json:"date"`
}

func (p Publication) text() ([]byte, error) {
	text, err := os.ReadFile(p.Declared)
	id := caseID.FindSubmatch(text)
	if err != nil || id == nil || p.As == "" || p.As == string(id[1]) {
		return text, err
	}
	name := fmt.Sprintf("id = %q", p.As)
	if !caseID.MatchString(name) {
		return nil, fmt.Errorf("the name %q may have letters, digits, - and _", p.As)
	}
	if !standsApart.Match(text) {
		name += fmt.Sprintf("\napart = \"This is another recording of %s, and the sums and charts of the benchmark have only that one.\"", id[1])
	}
	return caseID.ReplaceAllLiteral(text, []byte(name)), nil
}

func (p Publication) declared() (id string, jobs int, err error) {
	text, err := p.text()
	if err != nil {
		return "", 0, err
	}
	name := caseID.FindSubmatch(text)
	count := expected.FindSubmatch(text)
	if name == nil || count == nil {
		return "", 0, fmt.Errorf("%s needs an id and expect_items", p.Declared)
	}
	jobs, err = strconv.Atoi(string(count[1]))
	return string(name[1]), jobs, err
}

// Finished reports whether every job that the case declares has all runs of the size on every side.
func (p Publication) Finished(rec *Recording) (bool, error) {
	_, jobs, err := p.declared()
	if err != nil {
		return false, err
	}
	work := p.Plan.Work(p.Size)
	if len(work) > jobs {
		return false, fmt.Errorf("the plan has %d jobs and %s declares %d", len(work), p.Declared, jobs)
	}
	for _, task := range work {
		for run := 1; run <= p.Size.RunsFor(task.ID); run++ {
			if _, done := rec.blocks(task.ID, run); !done {
				return false, nil
			}
		}
	}
	return len(work) == jobs, nil
}

// Progress writes how far the recording is and returns the path.
func (p Publication) Progress(rec *Recording, dir string) (string, error) {
	id, jobs, err := p.declared()
	if err != nil {
		return "", err
	}
	seen, usd, last := map[string]bool{}, 0.0, ""
	rows := rec.Comparable()
	for i := range rows {
		seen[rows[i].Task] = true
		usd += rows[i].charged()
		last = max(last, rows[i].TogetherSince)
	}
	out := Progress{
		Case: id, Model: rec.Model, Jobs: len(seen), PlannedJobs: jobs, Sessions: len(rows), Planned: (p.Plan.pairs(p.Size) + max(0, jobs-len(p.Plan.Work(p.Size)))*p.Size.Runs) * len(p.Plan.Arms),
		MeanUSD: usd / float64(max(1, len(rows))), Date: last[:min(len(last), len("2006-01-02"))],
	}
	out.Provisional = fmt.Sprintf("Still recording: %d of %d sessions. No comparison is shown before all %d jobs are there.", out.Sessions, out.Planned, jobs)
	raw, err := result.JSON(out)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, id+".json")
	return path, errors.Join(os.MkdirAll(dir, 0o755), os.WriteFile(path, raw, 0o600))
}

// Write creates or replaces the case of a finished recording and returns its id.
func (p Publication) Write(rec *Recording) (string, error) {
	text, err := p.text()
	if err != nil {
		return "", err
	}
	done, err := p.Finished(rec)
	if err != nil {
		return "", err
	}
	if !done {
		return "", ErrUnfinished
	}
	if err := rec.judged(); err != nil {
		return "", err
	}
	readings, err := p.readings(rec)
	if err != nil {
		return "", err
	}
	if err := rec.nameChanges(p.From, readings); err != nil {
		return "", err
	}
	rec.relabel(p.Plan.Work(p.Size))
	measures, err := rec.Read(readings)
	if err != nil {
		return "", err
	}
	filled, err := p.fill(string(text), rec, rec.Comparable(), measures)
	if err != nil {
		return "", fmt.Errorf("%s: %w", p.Declared, err)
	}
	if err := onlyCompared(measures, filled); err != nil {
		return "", fmt.Errorf("%s: %w", p.Declared, err)
	}
	onlyAsked(measures, filled)
	id := caseID.FindStringSubmatch(filled)
	if id == nil {
		return "", fmt.Errorf("%s has no id", p.Declared)
	}
	public := *rec
	public.Sessions = make([]Row, len(rec.Sessions))
	for i, row := range rec.Sessions {
		public.Sessions[i] = row.withoutAccount()
	}
	dir := filepath.Join(p.Cases, id[1])
	if err := publishWork(p.From, dir, public.Sessions); err != nil {
		return "", err
	}
	whole, err := result.JSON(&public)
	if err != nil {
		return "", err
	}
	flat, err := result.JSON(measures)
	if err != nil {
		return "", err
	}
	if err := errors.Join(
		os.MkdirAll(dir, 0o755),
		writeReadings(dir, readings),
		os.WriteFile(filepath.Join(dir, "case.toml"), []byte(filled), 0o600),
		os.WriteFile(filepath.Join(dir, MeasuresFile), flat, 0o600),
		os.WriteFile(filepath.Join(dir, RecordingFile), whole, 0o600),
	); err != nil {
		return "", err
	}
	c, err := manifest.Load(dir)
	if err != nil {
		return "", err
	}
	if c.Harness.Model != rec.Model {
		return "", fmt.Errorf("the case is declared for %s and %s was recorded", c.Harness.Model, rec.Model)
	}
	return id[1], writeStyles(dir, byStyle(measures, c.Comparisons))
}

func onlyAsked(rows []Measures, declared string) {
	if warmMetric.MatchString(declared) {
		return
	}
	for i := range rows {
		rows[i].WarmUSD = nil
	}
}

func (r *Recording) judged() error {
	rows := r.Comparable()
	for i := range rows {
		for _, row := range rows[i].parts() {
			if row.Status == Ended && (row.CheckBroken != "" || len(row.Checks) == 0) {
				return fmt.Errorf("%s ended, and it has no verdict: %s", row.folder(), cmp.Or(row.CheckBroken, "no check has judged it"))
			}
		}
	}
	return nil
}

func writeStyles(dir string, report *StyleReport) error {
	path := filepath.Join(dir, StylesFile)
	if report == nil {
		return ignoreMissing(os.Remove(path))
	}
	raw, err := result.JSON(report)
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

func (p Publication) fill(text string, rec *Recording, rows []Row, measures []Measures) (string, error) {
	if len(rows) == 0 {
		return "", errors.New("no session counts")
	}
	tasks, last := map[string]int{}, ""
	for _, row := range rows {
		last = max(last, row.TogetherSince)
		if row.Arm == p.Plan.baseline() {
			tasks[row.Task]++
		}
	}
	counts := slices.Sorted(maps.Values(tasks))
	runs := strconv.Itoa(counts[0])
	if most := counts[len(counts)-1]; most > counts[0] {
		runs = fmt.Sprintf("%s to %d", runs, most)
	}
	runs = fmt.Sprintf("%s per job and side, %d sessions", runs, len(rows))
	if len(last) < len("2006-01-02") {
		return "", errors.New("the sessions have no date")
	}
	for _, one := range []struct{ field, value string }{
		{"date", strconv.Quote(last[:len("2006-01-02")])},
		{"runs", strconv.Quote(runs)},
		{"expect_items", strconv.Itoa(len(tasks))},
	} {
		line := regexp.MustCompile(`(?m)^` + one.field + ` = .*$`)
		if len(line.FindAllString(text, -1)) != 1 {
			return "", fmt.Errorf("%s must be there once", one.field)
		}
		text = line.ReplaceAllLiteralString(text, one.field+" = "+one.value)
	}
	text, err := p.firstPart(text, len(rec.loaded()))
	if err != nil {
		return "", err
	}
	limits := regexp.MustCompile(`(?m)^limits = "(.*)"$`).FindStringSubmatchIndex(text)
	if limits == nil {
		return "", errors.New("limits must be one line")
	}
	text = text[:limits[3]] + p.more(rec, rows) + p.overruled(measures) + p.tooNew(measures) + text[limits[3]:]
	lost := untimed(rows)
	blocks := strings.Split(text, "\n\n")
	kept := blocks[:0]
	for _, block := range blocks {
		if metricHead.MatchString(block) && (lost.every() && timeMetric.MatchString(block) || lost.everyTool() && toolMetric.MatchString(block)) {
			continue
		}
		name, where := regexp.MustCompile(`(?m)^name = "([\w-]+)"$`).FindStringSubmatch(block), toolRuns.FindStringSubmatch(block)
		if name != nil && where != nil {
			used, of := toolUsed(rows, name[1])
			block = toolRuns.ReplaceAllLiteralString(block, fmt.Sprintf(`tool_runs = {used = %d, of = %d, where = "%s%s"}`, used, of, where[1], p.Plan.arm(name[1]).ran(rows)))
		}
		kept = append(kept, block)
	}
	return strings.TrimRight(strings.Join(kept, "\n\n"), "\n") + "\n", nil
}

func (p Publication) firstPart(text string, loaded int) (string, error) {
	own, whole := p.Plan.pairs(p.Size), p.Plan.wholePairs()
	if own >= whole {
		return text, nil
	}
	for _, one := range []struct{ after, line string }{
		{"measured_by_kind", fmt.Sprintf("provisional = \"first part, %d of %d pairs\"", own-loaded, whole)},
		{"run_field", "first_part = true"},
	} {
		at := regexp.MustCompile(`(?m)^`+one.after+` = ".*"$`).FindAllStringIndex(text, -1)
		if len(at) != 1 {
			return "", fmt.Errorf("%d of %d pairs are a first part, and %s must be there once to say it", own, whole, one.after)
		}
		text = text[:at[0][1]] + "\n" + one.line + text[at[0][1]:]
	}
	return text, nil
}

func (p Publication) more(rec *Recording, rows []Row) string {
	var out strings.Builder
	if lost := untimed(rows); len(lost.tools) > 0 {
		fmt.Fprintf(&out, " The computer was busy at times: %s. Everything else of these rounds counts.", lost)
	}
	broken, late, read := []string{}, []string{}, []string{}
	for _, arm := range p.Plan.Arms {
		noCheck, stopped, unclear := 0, 0, 0
		for i := range rows {
			if rows[i].Arm != arm.Name {
				continue
			}
			if rows[i].total().CheckBroken {
				noCheck++
			}
			if rows[i].Status != Ended {
				stopped++
			}
			if rows[i].Unclear != "" {
				unclear++
			}
		}
		if noCheck > 0 {
			broken = append(broken, fmt.Sprintf("%s %d", arm.Name, noCheck))
		}
		if stopped > 0 {
			late = append(late, fmt.Sprintf("%s %d", arm.Name, stopped))
		}
		if unclear > 0 {
			read = append(read, fmt.Sprintf("%s %d", arm.Name, unclear))
		}
	}
	if len(broken) > 0 {
		fmt.Fprintf(&out, " In some sessions the hidden check did not finish, so nobody knows whether the job was right: %s.", strings.Join(broken, ", "))
	}
	if len(read) > 0 {
		fmt.Fprintf(&out, " In some sessions the check found a change that it does not know, and readers who did not see the side decided whether it is right: %s.", strings.Join(read, ", "))
	}
	if len(late) > 0 {
		fmt.Fprintf(&out, " Some sessions ended in an error or ran out of time and count as not right: %s.", strings.Join(late, ", "))
	}
	if found := p.Plan.foundAll(rows); found != "" {
		out.WriteString(" " + found)
	}
	out.WriteString(notJudged(rows))
	out.WriteString(rec.repairs(p.Plan.Arms))
	again, gone := 0, map[string]bool{}
	for i := range rec.Sessions {
		if rec.Sessions[i].SameTime {
			gone[rec.Sessions[i].Task] = true
		} else if rec.Sessions[i].LeftOut == "" {
			again++
		}
	}
	for i := range rows {
		delete(gone, rows[i].Task)
	}
	if again > 0 {
		fmt.Fprintf(&out, " Sessions left out on every side, because their group was interrupted: %d.", again)
	}
	if loaded := len(rec.loaded()); loaded > 0 {
		fmt.Fprintf(&out, " Rounds left out on every side, because a side loaded the library of its job from the internet: %d.", loaded)
	}
	if len(gone) > 0 {
		fmt.Fprintf(&out, " No round is left of: %s.", strings.Join(slices.Sorted(maps.Keys(gone)), ", "))
	}
	return out.String()
}

func notJudged(rows []Row) string {
	of := map[string]int{}
	for i := range rows {
		if rows[i].NotJudged && rows[i].Request != nil {
			of[rows[i].Task+" "+rows[i].Request.ID]++
		}
	}
	if len(of) == 0 {
		return ""
	}
	named := []string{}
	for _, name := range slices.Sorted(maps.Keys(of)) {
		named = append(named, fmt.Sprintf("%s, %d sessions", name, of[name]))
	}
	return " The words of this request can be understood as a question, so its sessions count for price, tokens and time, but not for right and wrong, on every side: " + strings.Join(named, "; ") + "."
}

func (p Publication) overruled(rows []Measures) string {
	passed, wrong := 0, []string{}
	for _, arm := range p.Plan.Arms {
		refused := 0
		for _, m := range rows {
			if m.Arm != arm.Name || m.PassesCheck == nil || !*m.PassesCheck {
				continue
			}
			if passed++; !*m.Correct {
				refused++
			}
		}
		if refused > 0 {
			wrong = append(wrong, fmt.Sprintf("%s %d", arm.Name, refused))
		}
	}
	switch {
	case passed == 0:
		return ""
	case len(wrong) == 0:
		return fmt.Sprintf(" The checks let %d changes pass, and readers who did not see the side called all of them right.", passed)
	}
	return fmt.Sprintf(" The checks let %d changes pass, and readers who did not see the side called some of them wrong: %s.", passed, strings.Join(wrong, ", "))
}

func toolUsed(rows []Row, arm string) (used, of int) {
	for _, row := range rows {
		if row.Arm != arm {
			continue
		}
		of++
		if row.RewrittenChars > 0 || row.Started != nil && *row.Started || row.used() > 0 {
			used++
		}
	}
	return used, of
}

func (row Row) withoutAccount() Row {
	row.PlanLimit = nil
	second := make([]Row, len(row.Second))
	for i, next := range row.Second {
		second[i] = next.withoutAccount()
	}
	row.Second = second
	return row
}

// Shell returns the sides of a declared case whose tool works on the output of commands.
func Shell(declared string) ([]string, error) {
	raw, err := os.ReadFile(declared)
	if err != nil {
		return nil, err
	}
	var out []string
	for block := range strings.SplitSeq(string(raw), "\n\n") {
		name := regexp.MustCompile(`(?m)^name = "([\w-]+)"$`).FindStringSubmatch(block)
		if name != nil && toolRuns.MatchString(block) {
			out = append(out, name[1])
		}
	}
	return out, nil
}

// Recount computes the flat rows of a published case and its effects by style again from its recording and compares them.
func Recount(dir string) error {
	raw, err := os.ReadFile(filepath.Join(dir, RecordingFile))
	if err != nil {
		return err
	}
	rec := &Recording{}
	if err := json.Unmarshal(raw, rec); err != nil {
		return err
	}
	if err := rec.judged(); err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}
	readings, err := published(dir)
	if err != nil {
		return err
	}
	named := slices.Clone(rec.Sessions)
	if err := rec.nameChanges(dir, readings); err != nil {
		return err
	}
	if !slices.EqualFunc(named, rec.Sessions, func(a, b Row) bool { return a.ReadAs == b.ReadAs }) {
		return fmt.Errorf("%s: a change is not the one that its readers got", dir)
	}
	rows, err := rec.Read(readings)
	if err != nil {
		return err
	}
	declared, err := os.ReadFile(filepath.Join(dir, "case.toml"))
	if err != nil {
		return err
	}
	onlyAsked(rows, string(declared))
	if err := errors.Join(onlyCompared(rows, string(declared)), follows(dir, MeasuresFile, rows)); err != nil {
		return err
	}
	c, err := manifest.Load(dir)
	if err != nil {
		return err
	}
	if report := byStyle(rows, c.Comparisons); report != nil {
		return follows(dir, StylesFile, report)
	}
	return nil
}

func follows(dir, name string, value any) error {
	again, err := result.JSON(value)
	if err != nil {
		return err
	}
	kept, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return err
	}
	if !bytes.Equal(again, kept) {
		return fmt.Errorf("%s: %s does not follow from %s", dir, name, RecordingFile)
	}
	return nil
}
