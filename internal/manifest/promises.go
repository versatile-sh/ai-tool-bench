package manifest

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// The checks of a promise. Each one looks at the items whose command the tool changed.
const (
	// SameExit is kept when the exit code is the one of the original.
	SameExit = "exit-code"
	// NotLonger is kept when the output has no more bytes than the original.
	NotLonger = "not-longer"
	// Announced is asked when a fact is missing, and kept when the output holds the note.
	Announced = "announced"
	// BroughtBack is asked when a fact is missing and a note names a command, and kept when that command shows it.
	BroughtBack = "brought-back"
	// Identical is asked when a note names a command, and kept when that command prints the original.
	Identical = "identical"
	// InFull is kept when every fact of the named kinds is still visible.
	InFull = "in-full"
)

// Promise is something the project of a tool says about every command; Note finds the pattern in an output.
type Promise struct {
	result.Promise
	Note *regexp.Regexp
}

type promise struct {
	Name    string   `toml:"name"`
	Arm     string   `toml:"arm"`
	Check   string   `toml:"check"`
	Words   string   `toml:"words"`
	Where   string   `toml:"where"`
	Pattern string   `toml:"pattern"`
	Suffix  string   `toml:"suffix"`
	Kinds   []string `toml:"kinds"`
	Groups  []string `toml:"groups"`

	Except map[string]string `toml:"except"`
}

// Asks tells whether the check runs the command that a note names.
func (p Promise) Asks() bool { return p.Check == BroughtBack || p.Check == Identical }

// MayFail tells whether the exit code of an arm is itself a promise, so that a failure is a finding and no reason to stop.
func (c Case) MayFail(arm string) bool {
	return slices.ContainsFunc(c.Promises, func(p Promise) bool { return p.Arm == arm && p.Check == SameExit })
}

func compiled(all []promise) ([]Promise, error) {
	var out []Promise
	for _, p := range all {
		note, err := regexp.Compile("(?m)" + p.Pattern)
		if err != nil {
			return nil, fmt.Errorf("promise %q: %w", p.Name, err)
		}
		out = append(out, Promise{result.Promise(p), note})
	}
	return out, nil
}

func (c Case) checkPromises() error {
	taken := map[string]bool{}
	for _, m := range c.Metrics {
		taken[m.Name] = true
	}
	if len(c.Promises) > 0 && c.NoSaving == "" && !c.checksQuality() {
		return errors.New("a case that only checks promises claims no saving: say so in no_saving")
	}
	for _, p := range c.Promises {
		if err := errors.Join(c.checkPromise(p, taken[p.Name]), c.checkReach(p)); err != nil {
			return fmt.Errorf("promise %q: %w", p.Name, err)
		}
		taken[p.Name] = true
	}
	return nil
}

func (c Case) checksQuality() bool {
	return slices.ContainsFunc(c.Metrics, func(m result.Metric) bool { return m.YesNo }) ||
		slices.ContainsFunc(c.Items, func(i Item) bool { return len(i.Facts) > 0 })
}

func (c Case) checkPromise(p Promise, taken bool) error {
	switch {
	case c.Source.Evidence != Executed:
		return errors.New("only an executed case can check a promise")
	case p.Name == "" || taken:
		return errors.New("a name is needed, once, and no metric has it")
	case p.Words == "" || p.Where == "":
		return errors.New("quote the exact words and say where they stand")
	case !slices.Contains([]string{SameExit, NotLonger, Announced, BroughtBack, Identical, InFull}, p.Check):
		return fmt.Errorf("unknown check %q", p.Check)
	case (p.Check == Announced || p.Asks()) != (p.Pattern != ""):
		return errors.New("a check about a cut needs the pattern of the note, and no other check has one")
	case p.Note.NumSubexp() > 0:
		return errors.New("the pattern has no group, because the whole match is the command")
	case p.Suffix != "" && !p.Asks():
		return errors.New("a suffix completes the command of a note")
	case (p.Check == InFull) != (len(p.Kinds) > 0):
		return fmt.Errorf("%s names the kinds of fact, and no other check does", InFull)
	}
	return nil
}

func (c Case) checkReach(p Promise) error {
	if !slices.ContainsFunc(c.Arms, func(a result.Arm) bool { return a.Name == p.Arm && a.Role != Baseline }) {
		return fmt.Errorf("%q is not a side with a tool", p.Arm)
	}
	for _, kind := range p.Kinds {
		if !slices.ContainsFunc(c.Items, func(i Item) bool { return i.has(kind) }) {
			return fmt.Errorf("no item has the kind of fact %q", kind)
		}
	}
	for _, group := range p.Groups {
		if !slices.ContainsFunc(c.Items, func(i Item) bool { return i.Group == group }) {
			return fmt.Errorf("no item is in the group %q", group)
		}
	}
	for id, reason := range p.Except {
		if strings.TrimSpace(reason) == "" || !slices.ContainsFunc(c.Items, func(i Item) bool { return i.ID == id }) {
			return fmt.Errorf("except %q: name an item of the case and say why the promise is not about it", id)
		}
	}
	return nil
}

func (i Item) has(kind string) bool {
	return slices.ContainsFunc(i.Facts, func(k Kind) bool { return k.Name == kind })
}
