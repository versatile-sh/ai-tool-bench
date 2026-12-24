// Package promises judges what the project of a tool promises about every command.
package promises

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/facts"
)

// Answer says whether a promise was kept, or that the command was not asked.
type Answer int

// The three answers to a promise.
const (
	NotAsked Answer = iota
	Broken
	Kept
)

// Promise is one check with what it needs.
type Promise struct {
	Check, Pattern, Suffix string
	Kinds                  []string
}

// Run holds the published texts of one command on both sides and its facts by kind.
type Run struct {
	Original, Output string
	SameExit         bool
	Facts            map[string][]facts.Fact
	Returned         *string
}

// Commands returns the different commands that the note names, with the suffix, in the order of the notes.
func (p Promise) Commands(output string) ([]string, error) {
	pattern, err := regexp.Compile("(?m)" + p.Pattern)
	if err != nil {
		return nil, fmt.Errorf("promise pattern: %w", err)
	}
	var commands []string
	known := map[string]bool{}
	for _, found := range pattern.FindAllString(output, -1) {
		if command := found + p.Suffix; !known[command] {
			known[command] = true
			commands = append(commands, command)
		}
	}
	return commands, nil
}

func missing(wanted []facts.Fact, text string) []facts.Fact {
	var lost []facts.Fact
	for i, shown := range facts.Visible(wanted, text) {
		if !shown {
			lost = append(lost, wanted[i])
		}
	}
	return lost
}

// Judge answers one promise for one command.
func (p Promise) Judge(run Run) (Answer, error) {
	var all, chosen []facts.Fact
	for _, found := range run.Facts {
		all = append(all, found...)
	}
	for _, kind := range p.Kinds {
		chosen = append(chosen, run.Facts[kind]...)
	}
	lost := missing(all, run.Output)
	commands, err := p.Commands(run.Output)
	if err != nil {
		return NotAsked, err
	}
	noted := p.Pattern != "" && len(commands) > 0
	switch p.Check {
	case "exit-code":
		return kept(run.SameExit), nil
	case "not-longer":
		return kept(len(run.Output) <= len(run.Original)), nil
	case "announced":
		if len(lost) == 0 {
			return NotAsked, nil
		}
		return kept(noted), nil
	case "brought-back":
		if len(lost) == 0 || !noted {
			return NotAsked, nil
		}
		if run.Returned == nil {
			return NotAsked, fmt.Errorf("the output names %q and no text of it is published", strings.Join(commands, ", "))
		}
		return kept(len(missing(lost, *run.Returned)) == 0), nil
	case "identical":
		if !noted {
			return NotAsked, nil
		}
		if run.Returned == nil {
			return NotAsked, fmt.Errorf("the output names %q and no text of it is published", strings.Join(commands, ", "))
		}
		return kept(*run.Returned == run.Original), nil
	case "in-full":
		if len(chosen) == 0 {
			return NotAsked, nil
		}
		return kept(len(missing(chosen, run.Output)) == 0), nil
	}
	return NotAsked, fmt.Errorf("the documents do not define the check %q", p.Check)
}

func kept(yes bool) Answer {
	if yes {
		return Kept
	}
	return Broken
}
