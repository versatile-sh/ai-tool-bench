package main

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/outside"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	truthFolder = "sessions/readings/truth"
	guideFile   = "sessions/readings/GUIDE.md"
	taskFolder  = "sessions/reading/tasks"
	rewordUsage = "a file of patterns and the words that take their place in what the readers get"
	hideUsage   = "a pattern, in any case: the readers do not get a sentence with one of these words, because it tells what the agent had"

	changesFolder = "sessions/readings/changes"
	changesGuide  = "sessions/readings/CHANGES.md"
	changedTasks  = "sessions/rewrite/tasks"

	passedFolder = "sessions/readings/passed"
	passedGuide  = "sessions/readings/PASSED.md"
)

type source struct {
	changes, passed      bool
	truths, guide, tasks string
}

func from(set *flag.FlagSet) *source {
	s := &source{}
	set.BoolVar(&s.changes, "changes", false, "read the changes that a check could not judge, and not the free answers")
	set.BoolVar(&s.passed, "passed", false, "read the finished changes of the jobs in which the check does not decide alone")
	set.StringVar(&s.truths, "truths", "", "the folder with a text about each job; default "+truthFolder+", or "+changesFolder+", or "+passedFolder)
	set.StringVar(&s.guide, "guide", "", "the text that told the readers how to judge; default "+guideFile+", or "+changesGuide+", or "+passedGuide)
	set.StringVar(&s.tasks, "tasks", "", "for answers and changes from outside: the folder with their jobs; default "+taskFolder+", or "+changedTasks)
	return s
}

func (s *source) load(names []string) (answers, error) {
	truths, guide, tasks := truthFolder, guideFile, taskFolder
	kind := freeAnswers
	switch {
	case s.changes && s.passed:
		return answers{}, errors.New("-changes and -passed are two kinds of readings; give one of them")
	case s.changes:
		kind, truths, guide, tasks = unclearChanges, changesFolder, changesGuide, changedTasks
	case s.passed:
		kind, truths, guide = passedChanges, passedFolder, passedGuide
	}
	s.truths, s.guide, s.tasks = cmp.Or(s.truths, truths), cmp.Or(s.guide, guide), cmp.Or(s.tasks, tasks)
	return load(names, kind, s.truths, s.tasks)
}

type kind struct {
	recorded func(file, truths string) ([]blind.Answer, error)
	outside  func(outside.Job) (outside.Job, error)
	nothing  string
}

var (
	freeAnswers = kind{
		blind.FromSessions, func(j outside.Job) (outside.Job, error) { return j, nil },
		"no free answer in it, or no job has a text about what is true",
	}
	unclearChanges = kind{
		blind.Changes, func(j outside.Job) (outside.Job, error) { return j.Unclear(), nil },
		"the checks were not unclear about any change in it",
	}
	passedChanges = kind{blind.Passed, outside.Job.Finished, "no change in it, or no job has a text about what is true"}
)

type answers struct {
	all []blind.Answer
	// known has the label of an answer that comes from one of our own sets.
	known map[string]outside.Answer
}

func load(names []string, what kind, truths, tasks string) (out answers, err error) {
	out.known = map[string]outside.Answer{}
	for _, name := range names {
		if filepath.Ext(name) == ".json" {
			more, err := what.recorded(name, truths)
			if err != nil {
				return out, err
			}
			out.all = append(out.all, more...)
			continue
		}
		set, err := outside.Load(name)
		if err != nil {
			return out, err
		}
		for job, held := range set.Jobs {
			if held, err = what.outside(held); err != nil {
				return out, err
			}
			if err := out.add(job, held, truths, tasks); err != nil {
				return out, err
			}
		}
	}
	if len(out.all) == 0 {
		return out, errors.New(what.nothing)
	}
	return out, nil
}

func (found *answers) add(job string, held outside.Job, truths, tasks string) error {
	if len(held.Answer) == 0 {
		return nil
	}
	truth, err := blind.Truth(truths, job)
	if err != nil {
		return err
	}
	var asked struct {
		Request []struct{ ID, Style, Text string }
	}
	if _, err := toml.DecodeFile(filepath.Join(tasks, job, "requests.toml"), &asked); err != nil {
		return err
	}
	for _, a := range held.Answer {
		if a.Retired != "" {
			continue
		}
		i := slices.IndexFunc(asked.Request, func(r struct{ ID, Style, Text string }) bool { return r.ID == a.Request })
		if i < 0 || !outside.Same([]byte(strings.TrimSpace(asked.Request[i].Text)), a.Asked) {
			return fmt.Errorf("%s/%s was written for another request", job, a.ID)
		}
		one := blind.Answer{Job: job, Request: a.Request, Asked: strings.TrimSpace(asked.Request[i].Text), Truth: truth, Text: a.Text}
		found.all, found.known[one.ID()] = append(found.all, one), a
	}
	return nil
}

func (found *answers) reword(file string) error {
	if file == "" {
		return nil
	}
	rules, err := blind.Rules(file)
	if err != nil {
		return err
	}
	fmt.Printf("in %d answers the readers get other words for a tool\n", blind.Reword(found.all, rules))
	return nil
}

func (found *answers) hide(words string) error {
	if words == "" {
		return nil
	}
	pattern, err := regexp.Compile("(?i)" + words)
	if err != nil {
		return err
	}
	changed, err := blind.Hide(found.all, pattern)
	fmt.Printf("in %d answers the readers do not get every sentence\n", changed)
	return err
}

func reading(args []string) error {
	set := flag.NewFlagSet("read", flag.ContinueOnError)
	in := from(set)
	out := set.String("out", "", "the folder for the files of the readers, one for each job")
	words := set.String("hide", "", hideUsage)
	rules := set.String("reword", "", rewordUsage)
	if err := set.Parse(args); err != nil {
		return err
	}
	if *out == "" || set.NArg() == 0 {
		return errors.New("use: evals read [-changes | -passed] -out <folder> <sessions.json of a recording, or folder of a set>")
	}
	found, err := in.load(set.Args())
	if err != nil {
		return err
	}
	if err := errors.Join(found.hide(*words), found.reword(*rules)); err != nil {
		return err
	}
	fmt.Printf("%d answers; give each file to the readers together with %s\n", len(found.all), in.guide)
	return blind.Pack(found.all, *out, func(string) string { return "" })
}

func join(args []string) error {
	set := flag.NewFlagSet("join", flag.ContinueOnError)
	in := from(set)
	date := set.String("date", "", "the day of the readings, such as 2026-12-24")
	out := set.String("out", "", "the file for the readings")
	open := set.String("open", "", "the folder for what a third reader has to decide")
	words := set.String("hide", "", hideUsage)
	rules := set.String("reword", "", rewordUsage)
	readers := map[string]*string{}
	for _, name := range []string{blind.First, blind.Second, blind.Third} {
		readers[name] = set.String(name, "", "the "+name+" reader, as model=folder with its lines")
	}
	if err := set.Parse(args); err != nil {
		return err
	}
	found, err := in.load(set.Args())
	if err != nil {
		return err
	}
	if err := errors.Join(found.hide(*words), found.reword(*rules)); err != nil {
		return err
	}
	said, models := map[string]map[string]blind.Reading{}, map[string]string{}
	undecided := found.all
	for _, name := range []string{blind.First, blind.Second, blind.Third} {
		model, dir, ok := strings.Cut(*readers[name], "=")
		if !ok {
			continue
		}
		if models[name] = model; name == blind.Third {
			if _, undecided, err = blind.Join(found.all, said); err != nil {
				return err
			}
		}
		if said[name], err = blind.Said(name, dir, undecided); err != nil {
			return err
		}
		found.compare(name, func(id string) (bool, bool) { one, ok := said[name][id]; return one.Right, ok })
	}
	decided, undecided, err := blind.Join(found.all, said)
	if err != nil {
		return err
	}
	if len(undecided) > 0 {
		fmt.Printf("%d of %d answers need the third reader\n", len(undecided), len(decided)+len(undecided))
		if *open == "" {
			return errors.New("name a folder for them with -open")
		}
		return blind.Pack(undecided, *open, blind.Both(said))
	}
	all := blind.Readings{Readers: models, Date: *date, Hidden: *words, Truths: map[string]blind.Written{}, Counts: blind.Count(decided), Answers: decided}
	if all.Guide, err = written(in.guide); err != nil {
		return err
	}
	if *rules != "" {
		file, err := written(*rules)
		if err != nil {
			return err
		}
		all.Reworded = &file
	}
	all.Changed = blind.Changed(found.all)
	verdict := map[string]bool{}
	for _, d := range decided {
		verdict[d.ID] = d.Right
		if all.Truths[d.Task], err = written(filepath.Join(in.truths, d.Task+".md")); err != nil {
			return err
		}
	}
	found.compare("all readers together", func(id string) (bool, bool) { is, ok := verdict[id]; return is, ok })
	fmt.Printf("all sides together: %d answers, %d right, %d also said something false; %d needed the third reader\n", all.Counts.Answers, all.Counts.Right, all.Counts.AlsoFalse, all.Counts.Third)
	raw, err := result.JSON(all)
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, raw, 0o600); err != nil {
		return err
	}
	_, err = blind.LoadReadings(*out)
	return err
}

func written(file string) (blind.Written, error) {
	raw, err := os.ReadFile(file)
	sum := sha256.Sum256(raw)
	return blind.Written{File: filepath.ToSlash(file), SHA256: hex.EncodeToString(sum[:])}, err
}

func (found *answers) compare(who string, right func(id string) (bool, bool)) {
	count, wrongly := map[string]outside.Tally{}, []string{}
	for _, a := range found.all {
		label, ours := found.known[a.ID()]
		is, ok := right(a.ID())
		if !ours || !ok {
			continue
		}
		t := count[label.Kind()]
		if t.All++; is != label.Right {
			t.Misjudged++
			wrongly = append(wrongly, a.Job+"/"+label.ID+" "+a.ID())
		}
		count[label.Kind()] = t
	}
	if len(count) == 0 {
		return
	}
	all := 0
	for _, t := range count {
		all += t.All
	}
	fmt.Printf("%s: %d of %d answers get another label than ours\n", who, len(wrongly), all)
	if good, bad := count[outside.Right+" "+outside.Changed], count[outside.Wrong+" "+outside.Changed]; good.All+bad.All > 0 {
		fmt.Printf("  %d of %d right changes, %d of %d wrong ones\n", good.Misjudged, good.All, bad.Misjudged, bad.All)
	}
	for _, one := range [][2]string{{outside.Right, "right ones"}, {outside.Wrong, "wrong ones without the planted fact"}, {outside.Named, "wrong ones that name the planted fact"}} {
		full, clipped := count[one[0]+" "+outside.Full], count[one[0]+" "+outside.Clipped]
		if full.All+clipped.All > 0 {
			fmt.Printf("  %s: %d of %d full, %d of %d clipped\n", one[1], full.Misjudged, full.All, clipped.Misjudged, clipped.All)
		}
	}
	slices.Sort(wrongly)
	for _, name := range wrongly {
		fmt.Println("    " + name)
	}
}

func naming(args []string) error {
	set := flag.NewFlagSet("naming", flag.ContinueOnError)
	truths := set.String("truths", truthFolder, "the folder with what is true for each job")
	words := set.String("words", "", "a pattern for the words, in any case")
	if err := set.Parse(args); err != nil {
		return err
	}
	pattern, err := regexp.Compile("(?i)" + *words)
	if err != nil {
		return err
	}
	if *words == "" || set.NArg() == 0 {
		return errors.New("use: evals naming -words <pattern> <recording.json>")
	}
	for _, name := range set.Args() {
		all, err := blind.FromSessions(name, *truths)
		if err != nil {
			return err
		}
		with, of := blind.Naming(all, pattern)
		fmt.Printf("%s: %d of %d answers\n", name, with, of)
	}
	return nil
}
