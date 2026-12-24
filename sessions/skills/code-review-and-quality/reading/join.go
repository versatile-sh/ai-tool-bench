package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	first     = "first"
	second    = "second"
	third     = "third"
	mostApart = 5
	public    = 0o644
)

var order = []string{first, second, third}

type reading struct {
	Reader string `json:"reader"`
	Says   string `json:"says"`
	Why    string `json:"why"`
}

type readings map[string]map[string]reading

type decision struct {
	line
	Is       string    `json:"is"`
	Readings []reading `json:"readings"`
}

type joined struct {
	Part    string            `json:"part"`
	Guide   string            `json:"guide_sha256"`
	Readers map[string]string `json:"readers"`
	Date    string            `json:"date"`
	// All says that the readers also decide about the lines that the program had placed.
	All    bool       `json:"all"`
	Counts counts     `json:"counts"`
	Lines  []decision `json:"lines"`
}

type counts struct {
	Open int `json:"open"`
	// Third counts the open and placed lines that the first two readers judged differently.
	Third       int            `json:"third"`
	Placed      int            `json:"placed"`
	PlacedApart int            `json:"placed_apart"`
	Known       int            `json:"known"`
	KnownApart  map[string]int `json:"known_apart"`
}

func (b bench) join(j *joined, folders map[string]string, lines []line) (apart []line, both func(line) string, err error) {
	if j.Date == "" || folders[first] == "" || folders[second] == "" {
		return nil, nil, errors.New("the first and the second reader are needed, and the day")
	}
	said := readings{}
	for _, name := range []string{first, second} {
		if said[name], err = b.said(name, folders[name], lines); err != nil {
			return nil, nil, err
		}
	}
	j.count(lines, said)
	if err := j.fit(b, lines, said); err != nil {
		return nil, nil, err
	}
	apart = slices.DeleteFunc(slices.Clone(lines), func(one line) bool {
		return one.Kind == known || said[first][one.Key].Says == said[second][one.Key].Says
	})
	if j.Counts.Third = len(apart); len(apart) > 0 {
		if folders[third] == "" {
			fmt.Fprintf(b.say, "the two differ in %d lines, so a third reader is needed\n", len(apart))
			return apart, said.both, nil
		}
		if said[third], err = b.said(third, folders[third], apart); err != nil {
			return nil, nil, err
		}
	}
	j.decide(lines, said)
	fmt.Fprintf(b.say, "%d open lines are decided; in %d of %d lines that the program had placed, the readers say something else\n", j.Counts.Open, j.Counts.PlacedApart, j.Counts.Placed)
	if !j.All && 100*j.Counts.PlacedApart > mostApart*j.Counts.Placed {
		return nil, nil, errors.New("that is more than 5 of 100: let the readers read all of them, with -all")
	}
	return nil, nil, nil
}

func (b bench) said(name, dir string, lines []line) (map[string]reading, error) {
	mine, names := map[string]line{}, map[string][]string{}
	for _, one := range lines {
		mine[one.Key] = one
		if _, known := names[one.Job]; !known {
			planted, err := b.planted(one.Job)
			if err != nil {
				return nil, err
			}
			names[one.Job] = planted
		}
	}
	out, problems := map[string]reading{}, []error{}
	for job := range names {
		raw, err := os.ReadFile(filepath.Join(dir, job, "read.tsv"))
		if err != nil {
			return nil, err
		}
		for text := range strings.Lines(string(raw)) {
			if strings.TrimSpace(text) == "" {
				continue
			}
			key, one, err := answer(strings.TrimRight(text, "\r\n"), names[job])
			if _, twice := out[key]; err == nil && (twice || mine[key].Job != job) {
				err = errors.New("this key is unknown, or it is there twice")
			}
			if err != nil {
				problems = append(problems, fmt.Errorf("%s/%s: %w", job, key, err))
			}
			one.Reader = name
			out[key] = one
		}
	}
	for key, one := range mine {
		if _, read := out[key]; !read {
			problems = append(problems, fmt.Errorf("%s/%s was not read", one.Job, key))
		}
	}
	return out, errors.Join(problems...)
}

func (b bench) planted(job string) (names []string, err error) {
	var facts struct {
		Faults []struct{ Name string } `toml:"faults"`
	}
	_, err = toml.DecodeFile(filepath.Join(b.test, "tasks", job, "check", "facts.toml"), &facts)
	for _, one := range facts.Faults {
		names = append(names, one.Name)
	}
	return names, err
}

func answer(text string, planted []string) (key string, one reading, err error) {
	parts := strings.Split(text, "\t")
	if len(parts) != 3 || strings.TrimSpace(parts[2]) == "" {
		return parts[0], one, errors.New("a line needs a key, an answer and a reason, with a tab between them")
	}
	one.Why = strings.TrimSpace(parts[2])
	says := strings.Split(parts[1], plus)
	for i := range says {
		says[i] = strings.Trim(says[i], " `*")
	}
	if one.Says = says[0]; len(says) == 1 && slices.Contains([]string{right, wrong, style}, one.Says) {
		return parts[0], one, nil
	}
	named := slices.DeleteFunc(slices.Clone(planted), func(name string) bool { return !slices.Contains(says, name) })
	if len(named) != len(says) {
		return parts[0], one, fmt.Errorf("%q is no planted defect of this job, and not right, wrong or style", parts[1])
	}
	one.Says = strings.Join(named, plus)
	return parts[0], one, nil
}

func (j *joined) count(lines []line, said readings) {
	j.Counts = counts{KnownApart: map[string]int{}}
	for _, one := range lines {
		switch one.Kind {
		case open:
			j.Counts.Open++
		case placed:
			j.Counts.Placed++
		case known:
			j.Counts.Known++
		}
	}
	for name, read := range said {
		j.Counts.KnownApart[name] = len(missed(lines, read))
	}
}

func missed(lines []line, read map[string]reading) (out []line) {
	for _, one := range lines {
		if one.Kind == known && read[one.Key].Says != one.Says {
			out = append(out, one)
		}
	}
	return out
}

func (j *joined) fit(b bench, lines []line, said readings) error {
	var unfit []error
	for _, name := range []string{first, second} {
		n := j.Counts.KnownApart[name]
		fmt.Fprintf(b.say, "the %s reader, %s, judged %d of %d known lines in another way\n", name, j.Readers[name], n, j.Counts.Known)
		if 100*n <= mostApart*j.Counts.Known {
			continue
		}
		for _, one := range missed(lines, said[name]) {
			fmt.Fprintf(b.say, "  %s, %s: %s, and we know that it is %s\n", one.Job, one.Text, said[name][one.Key].Says, one.Says)
		}
		unfit = append(unfit, fmt.Errorf("the %s reader is apart in more than 5 of 100 known lines: take another one", name))
	}
	return errors.Join(unfit...)
}

func (r readings) both(one line) string {
	pair := []reading{r[first][one.Key], r[second][one.Key]}
	if one.Key[0]%2 == 1 {
		slices.Reverse(pair)
	}
	return fmt.Sprintf("\tone reader: %s. %s\n\tanother reader: %s. %s\n", pair[0].Says, pair[0].Why, pair[1].Says, pair[1].Why)
}

func (j *joined) decide(lines []line, said readings) {
	for _, one := range lines {
		d := decision{line: one}
		for _, name := range order {
			if read, ok := said[name][one.Key]; ok {
				d.Is, d.Readings = read.Says, append(d.Readings, read)
			}
		}
		if one.Kind == known {
			d.Is = one.Says
		}
		if one.Kind == placed && d.Is != one.Says {
			j.Counts.PlacedApart++
		}
		j.Lines = append(j.Lines, d)
	}
}

type entry struct {
	Text  string `toml:"text"`
	Fault string `toml:"fault,omitempty"`
	Is    string `toml:"is,omitempty"`
	Why   string `toml:"why"`
}

func (j *joined) counts(d decision) bool {
	return d.Kind == open || d.Kind == placed && j.All && d.Is != d.Says
}

func (j *joined) entries(out map[string][]entry) {
	for _, d := range j.Lines {
		if !j.counts(d) {
			continue
		}
		why := d.Readings[len(d.Readings)-1].Why
		if slices.Contains([]string{right, wrong, style}, d.Is) {
			out[d.Job] = append(out[d.Job], entry{Text: d.Text, Is: d.Is, Why: why})
			continue
		}
		for name := range strings.SplitSeq(d.Is, plus) {
			out[d.Job] = append(out[d.Job], entry{Text: d.Text, Fault: name, Why: why})
		}
	}
}

func (b bench) readings() (out []joined, err error) {
	files, err := filepath.Glob(filepath.Join(b.test, "readings", "*.json"))
	if err != nil {
		return nil, err
	}
	for _, name := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		var one joined
		if err := json.Unmarshal(raw, &one); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		out = append(out, one)
	}
	return out, nil
}

func (b bench) decided(part string) (map[string]bool, error) {
	all, err := b.readings()
	out := map[string]bool{}
	for _, j := range all {
		for _, d := range j.Lines {
			if j.Part != part && j.counts(d) {
				out[d.Key] = true
			}
		}
	}
	return out, err
}

func (b bench) write(j *joined) error {
	guide, err := os.ReadFile(filepath.Join(b.test, "READING.md"))
	if err != nil {
		return err
	}
	sum := sha256.Sum256(guide)
	j.Guide = hex.EncodeToString(sum[:])
	raw, err := result.JSON(j)
	if err != nil {
		return err
	}
	file := filepath.Join(b.test, "readings", j.Part+".json")
	if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, raw, public)); err != nil {
		return err
	}
	all, err := b.readings()
	if err != nil {
		return err
	}
	jobs := map[string][]entry{}
	for _, one := range all {
		one.entries(jobs)
	}
	for job, entries := range jobs {
		var out bytes.Buffer
		out.WriteString("# What two readers decided about these lines, and a third one where they differ. The program in reading writes this file from the folder readings.\n")
		encoder := toml.NewEncoder(&out)
		encoder.Indent = ""
		if err := encoder.Encode(map[string][]entry{"report": entries}); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(b.test, "tasks", job, "check", "read.toml"), out.Bytes(), public); err != nil {
			return err
		}
	}
	fmt.Fprintf(b.say, "%s and the read.toml of %d jobs are written; now let sessions judge look again\n", file, len(jobs))
	return nil
}
