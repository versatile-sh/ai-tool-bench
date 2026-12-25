package session

import (
	"bufio"
	"cmp"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/engine"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// ExamplesFile is the file in the evidence folder of a case with the sessions that a page shows.
const ExamplesFile = "sessions.json"

const (
	priceMetric = "cost in dollars"
	bareSide    = "no-tool"
	longCall    = 160
)

var sessionID = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}|toolu_\w+`)

// Examples are the sessions of one case that show what a tool did, chosen by a rule that reads no text.
type Examples struct {
	Case  string    `json:"case"`
	Tools []Example `json:"tools"`
}

// Example holds the pairs of one tool against the same agent without anything installed.
type Example struct {
	Tool           string        `json:"tool"`
	Against        string        `json:"against"`
	TotalChangePct float64       `json:"total_change_pct"`
	Pairs          []ExamplePair `json:"pairs"`
}

// ExamplePair is one job in its first run that can be compared, without and with the tool.
type ExamplePair struct {
	ChosenAs  []string    `json:"chosen_as"`
	Job       string      `json:"job"`
	ChangePct float64     `json:"change_pct"`
	Run       int         `json:"run"`
	Request   string      `json:"request"`
	Without   ExampleSide `json:"without"`
	With      ExampleSide `json:"with"`
}

// ExampleSide is one session as it happened.
type ExampleSide struct {
	Calls        []ExampleCall `json:"calls"`
	Answer       string        `json:"answer"`
	Diff         string        `json:"diff,omitempty"`
	WorkWithheld string        `json:"work_withheld,omitempty"`
	Tokens       Tokens        `json:"tokens"`
	PriceUSD     float64       `json:"price_usd"`
	Passed       bool          `json:"passed"`
	Correct      bool          `json:"correct"`
}

// ExampleCall is one call of a tool of the agent, with its command or file shortened to one line.
type ExampleCall struct {
	Tool string `json:"tool"`
	Call string `json:"call"`
}

type publishedCase struct {
	Comparisons []struct {
		Arm     string `json:"arm"`
		Against string `json:"against"`
		Metrics map[string]struct {
			TotalChangePct *float64 `json:"total_change_pct"`
		} `json:"metrics"`
	} `json:"comparisons"`
	Items []struct {
		ID      string                         `json:"id"`
		Metrics map[string]map[string]*float64 `json:"metrics"`
	} `json:"items"`
}

type shownCase struct {
	root, id string
	keep     []string
	rec      Recording
	measures []Measures
	result   publishedCase
}

type jobChange struct {
	job    string
	change float64
}

// ExamplesOf chooses the sessions of the published case id for each arm; the arms in changes keep the change to the
// code, and calls reads what one session called.
func ExamplesOf(root, id string, arms, changes []string, calls func(Row) ([]ExampleCall, error)) (*Examples, error) {
	from := shownCase{root: root, id: id, keep: changes}
	dir := filepath.Join(root, "cases", id)
	if err := errors.Join(
		readJSON(filepath.Join(dir, RecordingFile), &from.rec),
		readJSON(filepath.Join(dir, MeasuresFile), &from.measures),
		readJSON(filepath.Join(root, "results", id+".json"), &from.result),
	); err != nil {
		return nil, err
	}
	out := &Examples{Case: id}
	for _, arm := range arms {
		one, err := from.example(arm, calls)
		if err != nil {
			return nil, fmt.Errorf("%s of %s: %w", arm, id, err)
		}
		out.Tools = append(out.Tools, *one)
	}
	return out, nil
}

func readJSON(path string, into any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func (p *shownCase) total(arm string) (float64, error) {
	for _, one := range p.result.Comparisons {
		if price := one.Metrics[priceMetric].TotalChangePct; one.Arm == arm && one.Against == bareSide && price != nil {
			return *price, nil
		}
	}
	return 0, fmt.Errorf("no price is compared with %s", bareSide)
}

func (p *shownCase) changes(arm string) []jobChange {
	out := []jobChange{}
	for _, item := range p.result.Items {
		without, with := item.Metrics[priceMetric][bareSide], item.Metrics[priceMetric][arm]
		if without == nil || with == nil || *without == 0 {
			continue
		}
		if _, ok := p.firstRun(item.ID, arm); ok {
			out = append(out, jobChange{item.ID, 100 * (*with / *without - 1)})
		}
	}
	return out
}

func chosen(all []jobChange, total float64) ([]jobChange, map[string][]string) {
	if len(all) == 0 {
		return nil, nil
	}
	away := func(a jobChange) float64 { return math.Abs(a.change - total) }
	byChange := func(a, b jobChange) int { return cmp.Compare(a.change, b.change) }
	picks := []struct {
		as  string
		one jobChange
		is  bool
	}{
		{as: "typical", one: slices.MinFunc(all, func(a, b jobChange) int { return cmp.Compare(away(a), away(b)) }), is: true},
		{as: "largest saving", one: slices.MinFunc(all, byChange)},
		{as: "largest loss", one: slices.MaxFunc(all, byChange)},
	}
	picks[1].is, picks[2].is = picks[1].one.change < 0, picks[2].one.change > 0
	jobs, as := []jobChange{}, map[string][]string{}
	for _, pick := range picks {
		if !pick.is {
			continue
		}
		if _, ok := as[pick.one.job]; !ok {
			jobs = append(jobs, pick.one)
		}
		as[pick.one.job] = append(as[pick.one.job], pick.as)
	}
	return jobs, as
}

func (p *shownCase) measured(job, arm string, run int) (Measures, bool) {
	at := slices.IndexFunc(p.measures, func(m Measures) bool {
		return m.Task == job && m.Arm == arm && m.Run == run && m.CostUSD != nil && m.Passed != nil && m.Correct != nil
	})
	if at < 0 {
		return Measures{}, false
	}
	return p.measures[at], true
}

func (p *shownCase) firstRun(job, arm string) (int, bool) {
	first := 0
	for _, m := range p.measures {
		if m.Task != job || m.Arm != arm || first != 0 && m.Run >= first {
			continue
		}
		_, with := p.measured(job, arm, m.Run)
		if _, without := p.measured(job, bareSide, m.Run); with && without {
			first = m.Run
		}
	}
	return first, first != 0
}

func (p *shownCase) example(arm string, calls func(Row) ([]ExampleCall, error)) (*Example, error) {
	total, err := p.total(arm)
	if err != nil {
		return nil, err
	}
	jobs, as := chosen(p.changes(arm), total)
	out := &Example{Tool: arm, Against: bareSide, TotalChangePct: total, Pairs: []ExamplePair{}}
	for _, job := range jobs {
		run, _ := p.firstRun(job.job, arm)
		pair := ExamplePair{ChosenAs: as[job.job], Job: job.job, ChangePct: math.Round(100*job.change) / 100, Run: run}
		for _, side := range []struct {
			arm  string
			into *ExampleSide
		}{{bareSide, &pair.Without}, {arm, &pair.With}} {
			request, err := p.side(job.job, side.arm, run, slices.Contains(p.keep, arm), calls, side.into)
			if err != nil {
				return nil, fmt.Errorf("%s, %s, run %d: %w", job.job, side.arm, run, err)
			}
			if pair.Request != "" && pair.Request != request {
				return nil, fmt.Errorf("%s, run %d: the two sides got other requests", job.job, run)
			}
			pair.Request = request
		}
		out.Pairs = append(out.Pairs, pair)
	}
	return out, nil
}

func (p *shownCase) request(row Row) (string, error) {
	task, ok := p.rec.Tasks.Get(row.Task)
	if !ok {
		return "", errors.New("the recording has no such job")
	}
	if row.Request == nil {
		return task.Prompt, nil
	}
	at := slices.IndexFunc(task.Requests, func(w Wording) bool { return w.ID == row.Request.ID })
	if at < 0 {
		return "", fmt.Errorf("the recording has no request %s", row.Request.ID)
	}
	return task.Requests[at].Text, nil
}

func (p *shownCase) side(job, arm string, run int, changed bool, calls func(Row) ([]ExampleCall, error), into *ExampleSide) (string, error) {
	at := slices.IndexFunc(p.rec.Sessions, func(r Row) bool { return r.Task == job && r.Arm == arm && r.Run == run && r.SameTime })
	measure, ok := p.measured(job, arm, run)
	if at < 0 || !ok {
		return "", errors.New("the session is not in the published recording")
	}
	row := p.rec.Sessions[at]
	if len(row.Second) > 0 {
		return "", errors.New("a job with follow-up sessions cannot be shown yet")
	}
	request, err := p.request(row)
	if err != nil {
		return "", err
	}
	*into = ExampleSide{
		Answer: row.Reply, WorkWithheld: row.WorkWithheld, Tokens: row.Tokens,
		PriceUSD: *measure.CostUSD, Passed: *measure.Passed, Correct: *measure.Correct,
	}
	if changed && row.Diff != "" {
		diff, err := os.ReadFile(filepath.Join(p.root, "cases", p.id, row.Diff))
		if err != nil {
			return "", err
		}
		into.Diff = string(diff)
	}
	if into.Calls, err = calls(row); err != nil {
		return "", err
	}
	for _, text := range append([]string{request, into.Answer, into.Diff}, texts(into.Calls)...) {
		if engine.NamesPerson(text) {
			return "", errors.New("a text " + result.NamesPerson)
		}
	}
	return request, nil
}

func texts(calls []ExampleCall) []string {
	out := []string{}
	for _, one := range calls {
		out = append(out, one.Call)
	}
	return out
}

// StreamCalls reads what a session called from its saved stream in the recording folder from.
func StreamCalls(from string) func(Row) ([]ExampleCall, error) {
	return func(row Row) (out []ExampleCall, err error) {
		file, err := os.Open(filepath.Join(from, row.Stream))
		if err != nil {
			return nil, err
		}
		defer func() { err = errors.Join(err, file.Close()) }()
		packed, err := gzip.NewReader(file)
		if err != nil {
			return nil, err
		}
		sum := sha256.New()
		out, err = callsIn(bufio.NewReader(io.TeeReader(packed, sum)))
		if err != nil {
			return nil, err
		}
		if hex.EncodeToString(sum.Sum(nil)) != row.StreamSHA256 {
			return nil, errors.New("the saved stream is not the published one")
		}
		return out, nil
	}
}

type calledLine struct {
	Type    string          `json:"type"`
	Message json.RawMessage `json:"message"`
}

type calledBlock struct {
	Type  string         `json:"type"`
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Input map[string]any `json:"input"`
}

func callsIn(lines *bufio.Reader) ([]ExampleCall, error) {
	out, seen := []ExampleCall{}, map[string]bool{}
	for {
		raw, readErr := lines.ReadBytes('\n')
		var line calledLine
		var message struct {
			Content []calledBlock `json:"content"`
		}
		if json.Unmarshal(raw, &line) == nil && line.Type == "assistant" && json.Unmarshal(line.Message, &message) == nil {
			for _, block := range message.Content {
				if block.Type != "tool_use" || seen[block.ID] {
					continue
				}
				seen[block.ID] = true
				out = append(out, ExampleCall{Tool: block.Name, Call: callOf(block.Input)})
			}
		}
		if errors.Is(readErr, io.EOF) {
			return out, nil
		}
		if readErr != nil {
			return nil, readErr
		}
	}
}

func callOf(input map[string]any) string {
	for _, key := range []string{"command", "file_path", "pattern", "query", "skill", "description"} {
		if text, ok := input[key].(string); ok {
			return oneLine(text)
		}
	}
	return ""
}

func oneLine(command string) string {
	command = strings.ReplaceAll(command, "\\\n", " ")
	command = strings.ReplaceAll(strings.ReplaceAll(command, "/work/repo/", ""), "/work/repo", ".")
	command = sessionID.ReplaceAllString(strings.ReplaceAll(command, "/home/dev/", "~/"), "\u2026")
	command = strings.TrimSpace(command)
	for {
		rest, found := strings.CutPrefix(command, "cd .")
		if !found {
			break
		}
		rest = strings.TrimLeft(rest, " ")
		after, ok := strings.CutPrefix(rest, "&&")
		if !ok {
			after, ok = strings.CutPrefix(rest, ";")
		}
		if !ok {
			after, ok = strings.CutPrefix(rest, "\n")
		}
		if !ok {
			break
		}
		command = strings.TrimSpace(after)
	}
	first, _, more := strings.Cut(command, "\n")
	runes := []rune(strings.TrimSpace(first))
	if len(runes) > longCall {
		runes, more = runes[:longCall], true
	}
	if more {
		return strings.TrimSpace(string(runes)) + " \u2026"
	}
	return string(runes)
}
