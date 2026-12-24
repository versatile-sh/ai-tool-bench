package session

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const factsFile = "facts.toml"

// Facts lists what a job needs from its source: Read in the output of tools, Answer in the last message, and Mistake as
// statements there that are wrong.
type Facts struct {
	Read    []Evidence `toml:"read"`
	Answer  []Evidence `toml:"answer"`
	Mistake []Evidence `toml:"mistake"`

	sum string
}

// Evidence is one fact. It is found by a pattern that ignores upper and lower case. Quote must stand at Place, which is a file of the pinned
// library, or of the job after "task:", and can end in the number of a line.
type Evidence struct {
	ID      string   `toml:"id"`
	Pattern string   `toml:"pattern"`
	Place   string   `toml:"place"`
	Quote   string   `toml:"quote"`
	Right   []string `toml:"right"`
	Wrong   []string `toml:"wrong"`
	// Requests names the wordings that ask for this fact; empty means all of them.
	Requests []string `toml:"requests"`

	find *regexp.Regexp
}

// FactsKept says what one session kept of its facts. A part is missing when the job has no facts of that kind.
type FactsKept struct {
	// SHA256 is the one of facts.toml, which can be written after the recording.
	SHA256   string    `json:"sha256"`
	Read     *Kept     `json:"read,omitempty"`
	Answer   *Kept     `json:"answer,omitempty"`
	Mistakes *Mistakes `json:"mistakes,omitempty"`
}

// Kept counts facts and names the missing ones.
type Kept struct {
	Kept    int      `json:"kept"`
	Of      int      `json:"of"`
	Missing []string `json:"missing"`
}

// Mistakes names the wrong statements that were found, out of those that somebody looked for.
type Mistakes struct {
	Found []string `json:"found"`
	Of    int      `json:"of"`
}

func (t *Task) loadFacts() error {
	if !t.has(factsFile) {
		return nil
	}
	path := filepath.Join(t.Dir, factsFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	t.Facts = &Facts{sum: hex.EncodeToString(sum[:])}
	if err := strict(path, t.Facts); err != nil {
		return err
	}
	if len(t.Facts.Read)+len(t.Facts.Answer) == 0 {
		return fmt.Errorf("%s has no fact", path)
	}
	for _, list := range [][]Evidence{t.Facts.Read, t.Facts.Answer, t.Facts.Mistake} {
		ids := map[string]bool{}
		for i := range list {
			if err := list[i].prepare(t); err != nil {
				return fmt.Errorf("%s: %q: %w", path, list[i].ID, err)
			}
			if ids[list[i].ID] {
				return fmt.Errorf("%s: %q is there twice", path, list[i].ID)
			}
			ids[list[i].ID] = true
		}
	}
	return nil
}

func (f *Evidence) prepare(t *Task) (err error) {
	if f.ID == "" || f.Pattern == "" || f.Place == "" || f.Quote == "" || len(f.Right) == 0 || len(f.Wrong) == 0 {
		return errors.New("a fact needs id, pattern, place, quote, and right and wrong examples")
	}
	if f.find, err = regexp.Compile("(?i)" + f.Pattern); err != nil {
		return err
	}
	for _, text := range f.Right {
		if !f.find.MatchString(text) {
			return fmt.Errorf("the pattern does not find the right example %q", text)
		}
	}
	for _, text := range f.Wrong {
		if f.find.MatchString(text) {
			return fmt.Errorf("the pattern finds the wrong example %q", text)
		}
	}
	for _, id := range f.Requests {
		if !slices.ContainsFunc(t.Requests, func(w Wording) bool { return w.ID == id }) {
			return fmt.Errorf("the job has no request %q", id)
		}
	}
	return nil
}

// Proven checks that every quote stands at its place in the pinned library in source.
func (t Task) Proven(source string) error {
	if t.Facts == nil {
		return nil
	}
	var failed []error
	for _, fact := range slices.Concat(t.Facts.Read, t.Facts.Answer, t.Facts.Mistake) {
		if err := fact.proven(source, t.Dir); err != nil {
			failed = append(failed, fmt.Errorf("%s: %q: %w", t.ID, fact.ID, err))
		}
	}
	return errors.Join(failed...)
}

func (f Evidence) proven(source, task string) error {
	name, line, numbered := strings.Cut(f.Place, "#")
	if own, ok := strings.CutPrefix(name, "task:"); ok {
		source, name = task, own
	}
	if source == "" {
		return errors.New("the job has no library, so its place begins with task: and a file")
	}
	raw, err := readBelow(source, name)
	if err != nil {
		return err
	}
	quote := []byte(strings.TrimSpace(f.Quote))
	if !numbered {
		if !bytes.Contains(raw, quote) {
			return fmt.Errorf("%s does not hold the quote", name)
		}
		return nil
	}
	n, err := strconv.Atoi(line)
	lines := bytes.SplitAfter(raw, []byte("\n"))
	if err != nil || n < 1 || n > len(lines) {
		return fmt.Errorf("%s has no line %q", name, line)
	}
	from := bytes.Join(lines[n-1:], nil)
	if at := bytes.Index(from, quote); at < 0 || at >= len(lines[n-1]) {
		return fmt.Errorf("line %d of %s does not begin the quote", n, name)
	}
	return nil
}

func (f *Facts) judge(read, answer, request string) *FactsKept {
	out := &FactsKept{SHA256: f.sum, Read: kept(f.Read, read, request), Answer: kept(f.Answer, answer, request)}
	if wrong := kept(f.Mistake, answer, request); wrong != nil {
		out.Mistakes = &Mistakes{Found: []string{}, Of: wrong.Of}
		for _, fact := range f.Mistake {
			if fact.asked(request) && !slices.Contains(wrong.Missing, fact.ID) {
				out.Mistakes.Found = append(out.Mistakes.Found, fact.ID)
			}
		}
	}
	return out
}

func (f Evidence) asked(request string) bool {
	return len(f.Requests) == 0 || slices.Contains(f.Requests, request)
}

func kept(facts []Evidence, text, request string) *Kept {
	out := &Kept{Missing: []string{}}
	for _, fact := range facts {
		if !fact.asked(request) {
			continue
		}
		out.Of++
		if fact.find.MatchString(text) {
			out.Kept++
		} else {
			out.Missing = append(out.Missing, fact.ID)
		}
	}
	if out.Of == 0 {
		return nil
	}
	return out
}

func (b claudeBlock) words() string {
	var text string
	if json.Unmarshal(b.Content, &text) == nil {
		return text
	}
	parts := []string{}
	for _, part := range blocks(b.Content, "text") {
		parts = append(parts, part.Text)
	}
	return strings.Join(parts, "\n")
}

func (p *Plan) judgeFacts(rec *Recording, dir string) error {
	jobs := map[string]Task{}
	for _, task := range p.Queue {
		jobs[task.ID] = task
	}
	for i := range rec.Sessions {
		row := &rec.Sessions[i]
		facts := jobs[row.Task].Facts
		if facts == nil || row.Stream == "" {
			continue
		}
		seen, err := follow(filepath.Join(dir, row.Stream), row.StreamSHA256, p.noGo())
		if err != nil {
			return fmt.Errorf("%s: %w", row.Stream, err)
		}
		row.Facts = facts.judge(seen.handed.String(), row.Reply, cmp.Or(row.Request, &Asked{}).ID)
	}
	return nil
}
