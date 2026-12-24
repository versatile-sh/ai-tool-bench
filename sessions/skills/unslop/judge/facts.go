package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/sessions/skills/unslop/judge/prose"
)

const (
	sentencesApart  = 40
	wordsInsideOne  = 6
	almostUnchanged = 0.8
)

// Text is one file of a task with everything in it that must survive.
type Text struct {
	File  string  `toml:"file"`
	Facts []Fact  `toml:"facts"`
	Rows  []Table `toml:"tables"`
	// Fine are the first words of paragraphs that were good before. They must come back almost unchanged.
	Fine []string `toml:"fine"`
	// Also are numbers and names that follow from the text without standing in it, such as a difference.
	Also []string `toml:"also"`
	// Loose are numbers and names in the text that nobody has to keep, because they are said elsewhere too.
	Loose []string `toml:"loose"`
}

// Fact is one thing that the text says. It has either Needs, or a Quote, or something Exact.
type Fact struct {
	Name string `toml:"name"`
	// Needs are the parts of the fact, each with all ways to say it. They may stand in any order and in any wording around them.
	Needs []string `toml:"needs"`
	// Near is the longest stretch of words that may hold all parts; without it, about three sentences.
	Near int `toml:"near"`
	// Quote must come back word for word, so the words in it are never counted as marks.
	Quote string `toml:"quote"`
	// Exact must come back sign for sign, such as a command.
	Exact string `toml:"exact"`
}

// Table is a set of facts of one kind. A value that stands with the key of another row is lost.
type Table struct {
	Name   string   `toml:"name"`
	Keys   []string `toml:"keys"`
	Values []string `toml:"values"`
}

type check struct {
	name string
	kept func(page) bool
}

func (t Text) checks(before page) ([]check, error) {
	out := []check{}
	for _, f := range t.Facts {
		kept, err := f.kept()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		out = append(out, check{f.Name, kept})
	}
	for _, table := range t.Rows {
		rows, err := table.checks()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", table.Name, err)
		}
		out = append(out, rows...)
	}
	for _, first := range t.Fine {
		passage := prose.Read(paragraph(before.raw, first))
		out = append(out, check{"the paragraph: " + first, func(p page) bool { return prose.Share(p.words, passage) >= almostUnchanged }})
	}
	if before.code != "" {
		out = append(out, check{"the code", func(p page) bool { return p.code == before.code }})
	}
	for _, c := range out {
		if !c.kept(before) {
			return nil, fmt.Errorf("%q is not in the text that the agent gets", c.name)
		}
	}
	return out, nil
}

func (f Fact) kept() (func(page) bool, error) {
	if f.Quote != "" {
		quote := prose.Read(f.Quote)
		return func(p page) bool { return len(prose.Verbatim(p.words, quote, wordsInsideOne)) > 0 }, nil
	}
	if f.Exact != "" {
		return func(p page) bool { return strings.Contains(squeeze(p.raw), squeeze(f.Exact)) }, nil
	}
	parts, err := compile(f.Needs)
	if err != nil {
		return nil, err
	}
	near := f.Near
	if near == 0 {
		near = sentencesApart
	}
	return func(p page) bool {
		groups := [][]prose.Span{}
		for _, part := range parts {
			groups = append(groups, part.Find(p.words))
		}
		return prose.Together(groups, near)
	}, nil
}

func (t Table) checks() ([]check, error) {
	keys, err := compile(t.Keys)
	if err != nil {
		return nil, err
	}
	values, err := compile(t.Values)
	if err != nil {
		return nil, err
	}
	if len(keys) != len(values) {
		return nil, fmt.Errorf("%d keys and %d values", len(keys), len(values))
	}
	out := []check{}
	for i := range keys {
		name := fmt.Sprintf("%s: %s, %s", t.Name, firstWay(t.Keys[i]), firstWay(t.Values[i]))
		out = append(out, check{name, func(p page) bool { return prose.Attached(p.words, keys, values, sentencesApart)[i] }})
	}
	return out, nil
}

func firstWay(needs string) string {
	first, _, _ := strings.Cut(needs, "|")
	return strings.Trim(first, " *")
}

func compile(texts []string) ([]prose.Pattern, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("nothing to look for")
	}
	out := []prose.Pattern{}
	for _, text := range texts {
		p, err := prose.Compile(text)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func squeeze(s string) string { return strings.Join(strings.Fields(s), " ") }

var blankLine = regexp.MustCompile(`\n[ \t]*\n`)

func paragraph(raw, first string) string {
	for _, p := range blankLine.Split(raw, -1) {
		if strings.HasPrefix(squeeze(p), squeeze(first)) {
			return p
		}
	}
	return "there is no paragraph that begins with " + first
}
