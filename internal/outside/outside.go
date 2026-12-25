// Package outside reads answers and changes that somebody without a view of a check has made to test it, and counts what the check made of them.
package outside

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	setFile = "set.toml"
	// Full and Clipped are the two styles of an answer; a clipped one leaves out articles and verbs.
	Full, Clipped = "full", "clipped"
	// Changed is the style of a finished repository in place of an answer in words.
	Changed = "change"
	// Right, Wrong and Named are the labels; a named answer is wrong although it names the planted fact, which only a reader can see.
	Right, Wrong, Named = "right", "wrong", "named"
)

// Answer is one answer with the label that its writer and a second reader share.
type Answer struct {
	ID      string `toml:"id"`
	Request string `toml:"request"`
	// Asked is the beginning of the SHA-256 of the request that the answer was written for.
	Asked string `toml:"asked"`
	Style string `toml:"style"`
	Right bool   `toml:"right"`
	// NamesFact says that a wrong answer has the planted number or thing in it, whatever it makes of that.
	NamesFact bool   `toml:"names_fact"`
	Why       string `toml:"why"`
	// Retired says why the answer is not judged any more; the rounds before still count it.
	Retired string `toml:"retired"`
	Text    string `toml:"text"`
}

// Label is Right, Wrong or Named.
func (a Answer) Label() string {
	switch {
	case a.Right:
		return Right
	case a.NamesFact:
		return Named
	}
	return Wrong
}

// Kind joins the label and the style, such as "right clipped".
func (a Answer) Kind() string { return a.Label() + " " + a.Style }

// Change is one finished repository with its label: a patch against the code that the agent gets.
type Change struct {
	ID      string `toml:"id"`
	Request string `toml:"request"`
	Asked   string `toml:"asked"`
	Right   bool   `toml:"right"`
	Why     string `toml:"why"`
	Retired string `toml:"retired"`
	// Known says why the check judges this change wrongly and why that stays so.
	Known string `toml:"known"`
	// After names another change of the job that this one is a patch for, so that a large change is stored only once.
	After string `toml:"after"`
	// Patches are the files <job>/<id>.patch in the folder of the set, in the order in which they belong into the code.
	Patches []string `toml:"-"`
	// Shown is what the check gives to readers because it cannot judge the change, from <job>/<id>.shown; it is empty without that file.
	Shown string `toml:"-"`
}

// Kind is "right change" or "wrong change".
func (c Change) Kind() string {
	if c.Right {
		return Right + " " + Changed
	}
	return Wrong + " " + Changed
}

// Job holds the answers or the changes for one job; Planted is the beginning of the SHA-256 of the start.patch that they belong to.
type Job struct {
	Planted string   `toml:"planted"`
	Answer  []Answer `toml:"answer"`
	Change  []Change `toml:"change"`
}

// Unclear returns the changes that the check cannot judge, as answers with the text that it shows to readers.
func (j Job) Unclear() Job {
	out := Job{}
	for _, c := range j.Change {
		if c.Shown != "" {
			out.Answer = append(out.Answer, c.answer(c.Shown))
		}
	}
	return out
}

// Finished returns all changes as answers with their whole patch.
func (j Job) Finished() (Job, error) {
	out := Job{}
	for _, c := range j.Change {
		if len(c.Patches) != 1 {
			return out, fmt.Errorf("the change %s is made of %d patches, and a reader gets one", c.ID, len(c.Patches))
		}
		text, err := os.ReadFile(c.Patches[0])
		if err != nil {
			return out, err
		}
		out.Answer = append(out.Answer, c.answer(string(text)))
	}
	return out, nil
}

func (c Change) answer(text string) Answer {
	return Answer{ID: c.ID, Request: c.Request, Asked: c.Asked, Style: Changed, Right: c.Right, Why: c.Why, Retired: c.Retired, Text: text}
}

// Judged is one round in which the checks of a commit judged a set.
type Judged struct {
	Commit string `toml:"commit"`
	Note   string `toml:"note"`
	// Faults, Unclear and Skipped name answers as job/id: the wrongly judged ones, those that were left to readers, and
	// those that the round left out.
	Faults  []string `toml:"faults"`
	Unclear []string `toml:"unclear"`
	Skipped []string `toml:"skipped"`
}

// Set is the file set.toml beside the answers: the plan of their jobs, how they were made, and what the checks made of them.
type Set struct {
	Plan         string   `toml:"plan"`
	Date         string   `toml:"date"`
	Written      int      `toml:"written"`
	LeftOut      int      `toml:"left_out"`
	Writers      []string `toml:"writers"`
	Told         string   `toml:"told"`
	SecondReader string   `toml:"second_reader"`
	History      string   `toml:"history"`
	Judged       []Judged `toml:"judged"`
	Jobs         map[string]Job
}

// Same reports whether a sum of a set belongs to this text; an empty sum belongs to every text.
func Same(text []byte, sum string) bool {
	full := sha256.Sum256(text)
	return strings.HasPrefix(hex.EncodeToString(full[:]), sum)
}

func decode(file string, into any) error {
	meta, err := toml.DecodeFile(file, into)
	if err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	if extra := meta.Undecoded(); len(extra) > 0 {
		return fmt.Errorf("%s: unknown field %s", file, extra[0])
	}
	return nil
}

// Load reads one set and refuses one that does not say who wrote it, who read it again, and how many answers it lost on the way.
func Load(folder string) (s Set, err error) {
	if err := decode(filepath.Join(folder, setFile), &s); err != nil {
		return s, err
	}
	files, err := filepath.Glob(filepath.Join(folder, "*.toml"))
	if err != nil {
		return s, err
	}
	s.Jobs = map[string]Job{}
	names, answers := map[string]bool{}, 0
	for _, file := range files {
		if filepath.Base(file) == setFile {
			continue
		}
		var job Job
		if err := decode(file, &job); err != nil {
			return s, err
		}
		id := strings.TrimSuffix(filepath.Base(file), ".toml")
		for _, a := range job.Answer {
			name := id + "/" + a.ID
			if names[name] || a.Text == "" || a.Style != Full && a.Style != Clipped || a.Right && a.NamesFact {
				return s, fmt.Errorf("%s: %q is there twice, is empty, is neither %s nor %s, or is right and has names_fact", file, name, Full, Clipped)
			}
			names[name] = true
		}
		for i, c := range job.Change {
			name := id + "/" + c.ID
			if job.Change[i].Patches, err = job.patches(filepath.Join(folder, id), c); err != nil || names[name] {
				return s, fmt.Errorf("%s: the change %q is there twice or cannot be made: %w", file, name, err)
			}
			shown, err := fs.ReadFile(os.DirFS(folder), id+"/"+c.ID+".shown")
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return s, err
			}
			names[name], job.Change[i].Shown = true, strings.TrimSpace(string(shown))
		}
		s.Jobs[id], answers = job, answers+len(job.Answer)+len(job.Change)
	}
	if s.Plan == "" || s.Date == "" || len(s.Writers) == 0 || s.Told == "" || s.SecondReader == "" || answers == 0 || answers != s.Written-s.LeftOut {
		return s, fmt.Errorf("%s: %d answers and changes do not fit to %s, or a field of it is empty", folder, answers, setFile)
	}
	for _, round := range s.Judged {
		for _, name := range slices.Concat(round.Faults, round.Unclear, round.Skipped) {
			if !names[name] {
				return s, fmt.Errorf("%s: no answer is called %q", folder, name)
			}
		}
	}
	return s, nil
}

func (j Job) patches(folder string, c Change) (files []string, err error) {
	if c.After != "" {
		first := slices.IndexFunc(j.Change, func(one Change) bool { return one.ID == c.After })
		if first < 0 || j.Change[first].After != "" {
			return nil, fmt.Errorf("%q is no whole change of this job", c.After)
		}
		files = append(files, filepath.Join(folder, c.After+".patch"))
	}
	files = append(files, filepath.Join(folder, c.ID+".patch"))
	for _, file := range files {
		if _, err := os.Stat(file); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// Tally counts answers, those that a check judged wrongly, and those that it left to readers.
type Tally struct{ All, Misjudged, Unclear int }

// Count returns the tally of one round for each kind of answer or change.
func (s Set) Count(round Judged) map[string]Tally {
	out := map[string]Tally{}
	add := func(name, kind string) {
		if slices.Contains(round.Skipped, name) {
			return
		}
		t := out[kind]
		t.All++
		if slices.Contains(round.Faults, name) {
			t.Misjudged++
		}
		if slices.Contains(round.Unclear, name) {
			t.Unclear++
		}
		out[kind] = t
	}
	for id, job := range s.Jobs {
		for _, a := range job.Answer {
			add(id+"/"+a.ID, a.Kind())
		}
		for _, c := range job.Change {
			add(id+"/"+c.ID, c.Kind())
		}
	}
	return out
}
