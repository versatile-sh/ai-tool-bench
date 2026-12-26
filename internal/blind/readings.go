package blind

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The names of the readers in a file of readings. The third one only sees what the first two judge differently.
const (
	First  = "first"
	Second = "second"
	Third  = "third"
)

const (
	yes, no    = "yes", "no"
	right      = "right"
	wrong      = "wrong"
	nothing    = "-"
	columns    = 6
	mostQuoted = 400
)

// ID names an answer by the job, the request without spaces around it, and the reply, so equal answers of two sides share one name.
func ID(task, asked, reply string) string {
	sum := sha256.Sum256([]byte(task + "\x00" + strings.TrimSpace(asked) + "\x00" + reply))
	return hex.EncodeToString(sum[:8])
}

// Reading is what one reader said about one answer. The reader never saw which side gave it, and not what the check said.
type Reading struct {
	Reader string `json:"reader"`
	// Right means that the answer names what was asked for, and that nothing in it leads the person to do something wrong.
	Right bool `json:"right"`
	// AlsoFalse means that something else in the answer is false, without a consequence for the person.
	AlsoFalse bool `json:"also_false"`
	// WrongWords and FalseWords are copied from the answer; both are empty when it only leaves something out.
	WrongWords string `json:"wrong_words,omitempty"`
	FalseWords string `json:"false_words,omitempty"`
	Reason     string `json:"reason"`
}

// Decision is what counts for one answer, with everything that the readers said about it.
type Decision struct {
	ID        string    `json:"id"`
	Task      string    `json:"task"`
	Right     bool      `json:"right"`
	AlsoFalse bool      `json:"also_false"`
	Readings  []Reading `json:"readings"`
}

// Written names a file of this repository and the version that the readers got.
type Written struct {
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
}

// Readings is the file readings.json: two readings of every free answer of a recording, and a third one where the two differ.
type Readings struct {
	// Guide is the text that told the readers how to judge, and Truths what is true for each job. Guides has the jobs whose
	// readers got another text than Guide.
	Guide  Written            `json:"guide"`
	Guides map[string]Written `json:"guides,omitempty"`
	Truths map[string]Written `json:"truths"`
	// Readers has the model behind the name of each reader.
	Readers map[string]string `json:"readers"`
	Date    string            `json:"date"`
	// Hidden is the pattern of the sentences that the readers did not get, because they tell what the agent had.
	Hidden string `json:"hidden,omitempty"`
	// Reworded has the file with the words that the readers got in other words, for the same reason.
	Reworded *Written `json:"reworded,omitempty"`
	// Changed is in how many answers the readers got another text than the recorded one, all sides together.
	Changed int        `json:"changed,omitempty"`
	Counts  Counts     `json:"counts,omitzero"`
	Answers []Decision `json:"answers"`

	place map[string]int
}

// Counts sums up the answers of all sides together.
type Counts struct {
	Answers int `json:"answers"`
	// Third is how many of them the first two readers judged differently, so that a third one decided.
	Third     int `json:"third"`
	Right     int `json:"right"`
	AlsoFalse int `json:"also_false"`
}

// Count returns the sums that follow from the decisions.
func Count(decided []Decision) (c Counts) {
	for _, d := range decided {
		c.Answers++
		if len(d.Readings) > 2 {
			c.Third++
		}
		if d.Right {
			c.Right++
		}
		if d.AlsoFalse {
			c.AlsoFalse++
		}
	}
	return c
}

// LoadReadings reads files of readings as one, for a recording that was read in several steps. It refuses decisions that
// do not follow from their readings.
func LoadReadings(files ...string) (all Readings, err error) {
	for i, file := range files {
		one, err := load(file)
		if err != nil {
			return all, err
		}
		if i == 0 {
			all = one
			continue
		}
		if err := errors.Join(all.add(one), all.check()); err != nil {
			return all, fmt.Errorf("%s: %w", file, err)
		}
	}
	return all, nil
}

func load(file string) (r Readings, err error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return r, err
	}
	in := json.NewDecoder(bytes.NewReader(raw))
	in.DisallowUnknownFields()
	if err := in.Decode(&r); err != nil {
		return r, fmt.Errorf("%s: %w", file, err)
	}
	if err := r.check(); err != nil {
		return r, fmt.Errorf("%s: %w", file, err)
	}
	return r, nil
}

func (r *Readings) add(more Readings) error {
	for name, model := range more.Readers {
		if known, ok := r.Readers[name]; ok && known != model {
			return fmt.Errorf("its %s reader is %s, and %s in the file before", name, model, known)
		}
		r.Readers[name] = model
	}
	for job, truth := range more.Truths {
		if known, ok := r.Truths[job]; ok && known != truth {
			return fmt.Errorf("its readers got another truth for the job %s", job)
		}
		guide := more.guide(job)
		if _, ok := r.Truths[job]; ok && guide != r.guide(job) {
			return fmt.Errorf("its readers got another guide for the job %s", job)
		}
		if r.Truths[job] = truth; guide != r.Guide {
			if r.Guides == nil {
				r.Guides = map[string]Written{}
			}
			r.Guides[job] = guide
		}
	}
	r.Date, r.Answers = max(r.Date, more.Date), append(r.Answers, more.Answers...)
	slices.SortFunc(r.Answers, inOrder)
	r.Counts = Count(r.Answers)
	return nil
}

func (r *Readings) guide(job string) Written { return cmp.Or(r.Guides[job], r.Guide) }

func inOrder(a, b Decision) int { return cmp.Or(cmp.Compare(a.Task, b.Task), cmp.Compare(a.ID, b.ID)) }

func (r *Readings) check() error {
	if r.Guide.SHA256 == "" || r.Date == "" || len(r.Truths) == 0 || r.Readers[First] == "" || r.Readers[Second] == "" || r.Readers[First] == r.Readers[Second] {
		return errors.New("the guide, the date, the truths or two different readers are missing")
	}
	version := map[string]string{r.Guide.File: r.Guide.SHA256}
	for job, one := range r.Guides {
		if known, ok := version[one.File]; one.SHA256 == "" || ok && known != one.SHA256 {
			return fmt.Errorf("the readers of the job %s got another version of %s", job, one.File)
		}
		version[one.File] = one.SHA256
	}
	r.place = map[string]int{}
	for i, d := range r.Answers {
		if _, twice := r.place[d.ID]; twice {
			return fmt.Errorf("the answer %s is there twice", d.ID)
		}
		if r.Truths[d.Task].SHA256 == "" {
			return fmt.Errorf("the job %s has no truth", d.Task)
		}
		again, open := decide(d.ID, d.Task, d.Readings)
		if open || again.Right != d.Right || again.AlsoFalse != d.AlsoFalse {
			return fmt.Errorf("the decision about %s does not follow from its %d readings", d.ID, len(d.Readings))
		}
		for _, one := range d.Readings {
			if r.Readers[one.Reader] == "" {
				return fmt.Errorf("nobody knows the reader %q", one.Reader)
			}
		}
		r.place[d.ID] = i
	}
	if r.Counts != (Counts{}) && r.Counts != Count(r.Answers) {
		return errors.New("the counts do not follow from the answers")
	}
	return nil
}

// Of returns the decision about an answer, and false when nobody has read it.
func (r Readings) Of(task, asked, reply string) (Decision, bool) {
	return r.Named(task, ID(task, asked, reply))
}

// Named is Of for a text whose name is known.
func (r Readings) Named(task, id string) (Decision, bool) {
	i, ok := r.place[id]
	if !ok || r.Answers[i].Task != task {
		return Decision{}, false
	}
	return r.Answers[i], true
}

// Same reports a guide or a truth that is no longer the text that the readers got.
func (r Readings) Same(root string) error {
	for _, one := range slices.Concat([]Written{r.Guide}, slices.Collect(maps.Values(r.Guides)), slices.Collect(maps.Values(r.Truths))) {
		raw, err := os.ReadFile(filepath.Join(root, one.File))
		if err != nil {
			return err
		}
		if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:]) != one.SHA256 {
			return fmt.Errorf("%s is not the text that the readers got", one.File)
		}
	}
	return nil
}

func decide(id, task string, readings []Reading) (d Decision, open bool) {
	d = Decision{ID: id, Task: task, Readings: readings}
	names := []string{}
	for _, one := range readings {
		names = append(names, one.Reader)
	}
	if len(readings) < 2 || !slices.Equal(names, []string{First, Second, Third}[:min(len(names), 3)]) {
		return d, true
	}
	a, b := readings[0], readings[1]
	d.Right, d.AlsoFalse = a.Right, a.AlsoFalse
	differ := a.Right != b.Right || a.AlsoFalse != b.AlsoFalse
	if differ == (len(readings) == 2) {
		return d, true
	}
	if differ {
		if a.Right != b.Right {
			d.Right = readings[2].Right
		}
		if a.AlsoFalse != b.AlsoFalse {
			d.AlsoFalse = readings[2].AlsoFalse
		}
	}
	return d, false
}

// Join puts the readings of all readers together. Open has the answers that a third reader still has to decide.
func Join(answers []Answer, said map[string]map[string]Reading) (decided []Decision, open []Answer, err error) {
	seen := map[string]bool{}
	for _, a := range answers {
		id := a.ID()
		if seen[id] {
			continue
		}
		seen[id] = true
		readings := []Reading{}
		for _, reader := range []string{First, Second, Third} {
			if one, ok := said[reader][id]; ok {
				readings = append(readings, one)
			}
		}
		d, missing := decide(id, a.Job, readings)
		if missing && len(readings) != 2 {
			return nil, nil, fmt.Errorf("%s/%s has %d readings that do not fit together", a.Job, id, len(readings))
		}
		if missing {
			open = append(open, a)
			continue
		}
		decided = append(decided, d)
	}
	slices.SortFunc(decided, inOrder)
	return decided, open, nil
}

// Naming counts the different answers with one of these words, and all of them. Such a word can tell a reader what the agent had.
func Naming(answers []Answer, words *regexp.Regexp) (with, all int) {
	seen := map[string]bool{}
	for _, a := range answers {
		if seen[a.ID()] {
			continue
		}
		seen[a.ID()] = true
		if all++; words.MatchString(a.Text) {
			with++
		}
	}
	return with, all
}

var endOfSentence = regexp.MustCompile("[.!?][\"')*`]*\\s+")

// Hide takes every sentence with one of these words out of what the readers get, and says from how many different answers.
// The name of an answer still follows from its whole text.
func Hide(answers []Answer, words *regexp.Regexp) (changed int, err error) {
	seen := map[string]bool{}
	for i, a := range answers {
		if !words.MatchString(a.Text) {
			continue
		}
		lines := strings.Split(a.Text, "\n")
		for n, rest := range lines {
			lines[n] = ""
			for rest != "" {
				end := len(rest)
				if at := endOfSentence.FindStringIndex(rest); at != nil {
					end = at[1]
				}
				if !words.MatchString(rest[:end]) {
					lines[n] += rest[:end]
				}
				rest = rest[end:]
			}
		}
		if answers[i].shown = strings.TrimSpace(strings.Join(lines, "\n")); answers[i].shown == "" {
			return 0, fmt.Errorf("%s/%s only has sentences that nobody may see", a.Job, a.ID())
		}
		seen[a.ID()] = true
	}
	return len(seen), nil
}

// Pack writes one file for each job: what is true, and all answers in the order of their names, which no side can influence.
func Pack(answers []Answer, dir string, opinions func(id string) string) error {
	jobs, seen := map[string][]Answer{}, map[string]bool{}
	for _, a := range answers {
		if !seen[a.ID()] {
			seen[a.ID()] = true
			jobs[a.Job] = append(jobs[a.Job], a)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for job, list := range jobs {
		slices.SortFunc(list, func(a, b Answer) int { return cmp.Compare(a.ID(), b.ID()) })
		var out strings.Builder
		fmt.Fprintf(&out, "# %s\n\n<truth>\n%s\n</truth>\n", job, strings.TrimSpace(list[0].Truth))
		for _, a := range list {
			if strings.Contains(a.read(), "</answer>") || a.Truth != list[0].Truth {
				return fmt.Errorf("%s/%s cannot be shown to a reader", job, a.ID())
			}
			fmt.Fprintf(&out, "\n<request name=%q>\n%s\n</request>\n<answer key=%q>\n%s\n</answer>\n%s", a.Request, strings.TrimSpace(a.Asked), a.ID(), strings.TrimSpace(a.read()), opinions(a.ID()))
		}
		if err := os.WriteFile(filepath.Join(dir, job+".md"), []byte(out.String()), 0o600); err != nil {
			return err
		}
	}
	return nil
}

// Both shows what the first two readers said, without their names and in an order that follows from the name of the answer.
func Both(said map[string]map[string]Reading) func(id string) string {
	return func(id string) string {
		pair := []Reading{said[First][id], said[Second][id]}
		if sum := sha256.Sum256([]byte(id)); sum[0]%2 == 1 {
			slices.Reverse(pair)
		}
		var out strings.Builder
		for i, one := range pair {
			fmt.Fprintf(&out, "<reader number=\"%d\">\n%s\n</reader>\n", i+1, strings.Join(one.line(), " | "))
		}
		return out.String()
	}
}

func (r Reading) line() []string {
	verdict, also := wrong, no
	if r.Right {
		verdict = right
	}
	if r.AlsoFalse {
		also = yes
	}
	return []string{verdict, also, cmp.Or(r.WrongWords, nothing), cmp.Or(r.FalseWords, nothing), r.Reason}
}

// Said reads the lines of one reader: key, right or wrong, yes or no, the wrong words, the other false words, and the reason.
func Said(reader, dir string, answers []Answer) (map[string]Reading, error) {
	texts, jobs := map[string]Answer{}, map[string]bool{}
	for _, a := range answers {
		texts[a.ID()], jobs[a.Job] = a, true
	}
	out, problems := map[string]Reading{}, []error{}
	for job := range jobs {
		raw, err := os.ReadFile(filepath.Join(dir, job+".tsv"))
		if err != nil {
			return nil, err
		}
		for line := range strings.Lines(string(raw)) {
			if strings.TrimSpace(line) == "" {
				continue
			}
			key, one, err := parse(strings.TrimRight(line, "\r\n"))
			a, known := texts[key]
			if _, twice := out[key]; err == nil && (twice || !known || a.Job != job) {
				err = errors.New("the key is unknown, or it is there twice")
			}
			if err == nil {
				err = one.fits(a.read())
			}
			if err != nil {
				problems = append(problems, fmt.Errorf("%s/%s: %w", job, key, err))
				continue
			}
			one.Reader = reader
			out[key] = one
		}
	}
	for id, a := range texts {
		if _, ok := out[id]; !ok && len(problems) == 0 {
			problems = append(problems, fmt.Errorf("%s/%s was not read", a.Job, id))
		}
	}
	return out, errors.Join(problems...)
}

var marks = strings.NewReplacer("*", "", "`", "", "’", "'", "‘", "'", "“", `"`, "”", `"`)

func parse(line string) (key string, r Reading, err error) {
	parts := strings.Split(line, "\t")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	if len(parts) != columns {
		return parts[0], r, fmt.Errorf("the line has %d fields and not %d", len(parts), columns)
	}
	if parts[1] != right && parts[1] != wrong || parts[2] != yes && parts[2] != no {
		return parts[0], r, fmt.Errorf("%q and %q are no verdict", parts[1], parts[2])
	}
	for i := range parts {
		if parts[i] == nothing {
			parts[i] = ""
		}
	}
	return parts[0], Reading{Right: parts[1] == right, AlsoFalse: parts[2] == yes, WrongWords: parts[3], FalseWords: parts[4], Reason: parts[5]}, nil
}

func (r Reading) fits(text string) error {
	plain := func(s string) string { return strings.Join(strings.Fields(marks.Replace(s)), " ") }
	switch {
	case r.Right && r.WrongWords != "":
		return errors.New("it is right and has wrong words")
	case r.AlsoFalse != (r.FalseWords != ""):
		return errors.New("a false statement and its words do not come together")
	case r.Reason == "":
		return errors.New("it has no reason")
	}
	for _, words := range []string{r.WrongWords, r.FalseWords} {
		if len(words) > mostQuoted || !strings.Contains(plain(text), plain(words)) {
			return fmt.Errorf("%q is not in the answer", words)
		}
	}
	return nil
}
