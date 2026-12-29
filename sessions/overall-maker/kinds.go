package main

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	aText  = "text"
	aSet   = "set"
	branch = "upstream"
	ending = "\n\nEnd your reply with the bare answers, each on a line of its own, as in 1: ANSWER."
)

// Question has its answer from the files of the project, computed without any program of ours that is tested.
type Question struct {
	Ask    string `json:"ask"`
	Kind   string `json:"kind"`
	Answer string `json:"answer"`
}

// Message is one request with its questions, or the new name that it asks for.
type Message struct {
	Name      string     `json:"name"`
	Questions []Question `json:"questions,omitempty"`
	From      string     `json:"from,omitempty"`
	To        string     `json:"to,omitempty"`
}

type job struct {
	kind     string
	given    string
	from     string
	input    string
	texts    []string
	messages []Message
}

var kinds = []struct {
	name string
	make func(s *source, turn int) (job, error)
}{
	{"code", code},
	{"change", change},
	{"commands", commands},
	{"plain", plain},
}

func readFile(name string) (string, error) {
	raw, err := os.ReadFile(name)
	if err != nil || len(raw) > 2_000_000 || !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		return "", err
	}
	return string(raw), nil
}

func pick(turn int, texts ...string) string { return texts[turn%len(texts)] }

func asked(intro string, qs ...Question) string {
	for n, q := range qs {
		intro += fmt.Sprintf("\n%d. %s", n+1, q.Ask)
	}
	return intro + ending
}

func one(name, given, intro string, qs ...Question) job {
	return job{given: given, texts: []string{asked(intro, qs...)}, messages: []Message{{Name: name, Questions: qs}}}
}

func usable(text string, least, most int) bool {
	n := utf8.RuneCountInString(text)
	return n >= least && n <= most && !strings.ContainsAny(text, "`\"*\\{}<>|\n\t") && text == strings.Join(strings.Fields(text), " ")
}

func code(s *source, turn int) (job, error) {
	for _, name := range s.first(slices.Collect(maps.Keys(s.functions))) {
		if !s.clean(name) {
			continue
		}
		names, sure := s.callers(name)
		if !sure || len(names) < 2 || len(names) > 6 {
			continue
		}
		how := "directly?"
		if turn%2 == 0 {
			if names, sure = s.twice(names); !sure {
				continue
			}
			how = "directly or through exactly one other function?"
		}
		intro := pick(turn/2, "I want to change what `"+name+"` returns and need to know what that can break.", "before i touch `"+name+"`: who depends on it?",
			"We had a bug after somebody edited `"+name+"`. Now I have to edit it again.", "need the callers of `"+name+"` for a review")
		ask := "Which functions and methods call `" + name + "` " + how + " Names only, with commas between them, and without tests."
		return one("callers", "", intro, Question{ask, aSet, strings.Join(names, ", ")}), nil
	}
	return job{}, errNone
}

func (s *source) twice(direct []string) (all []string, sure bool) {
	all = slices.Clone(direct)
	for _, name := range direct {
		if !s.clean(name) {
			return nil, false
		}
		next, sure := s.callers(name)
		if !sure {
			return nil, false
		}
		all = append(all, next...)
	}
	slices.Sort(all)
	all = slices.Compact(all)
	return all, len(all) > len(direct) && len(all) <= 12
}

func change(s *source, turn int) (job, error) {
	for _, name := range s.first(slices.Collect(maps.Keys(s.functions))) {
		if !s.clean(name) || len(s.words[name]) < 2 || len(s.words[name]) > 6 {
			continue
		}
		places := 0
		for _, n := range s.words[name] {
			places += n
		}
		to := "old" + strings.ToUpper(name[:1]) + name[1:]
		if places < 4 || places > 25 || len(s.words[to]) > 0 || s.within(name) {
			continue
		}
		text := pick(turn, "Please rename the function `%s` to `%s` everywhere in this project, comments and tests included. Change nothing else.",
			"i'm going to write a new `%[1]s`. so call the one we have `%[2]s`, everywhere, also in comments and tests, and leave the rest alone",
			"`%s` gets replaced next week. Until then it should be named `%s` in the whole repository: code, tests, comments. No other change please.",
			"rename %s to %s in all files, comments too, nothing else")
		return job{texts: []string{fmt.Sprintf(text, name, to)}, messages: []Message{{Name: "new name", From: name, To: to}}}, nil
	}
	return job{}, errNone
}

func (s *source) within(name string) bool {
	small := strings.ToLower(name)
	for other := range s.words {
		if other != name && strings.Contains(strings.ToLower(other), small) {
			return true
		}
	}
	return false
}

func plain(s *source, turn int) (job, error) {
	for _, file := range s.first(slices.Collect(maps.Keys(s.literals))) {
		lines := strings.Count(s.texts[file], "\n")
		good := slices.DeleteFunc(slices.Clone(s.literals[file]), func(one literal) bool {
			return !usable(one.value, 1, 60) || strings.Contains(one.value, ",") || one.name == "_"
		})
		if lines < 40 || lines > 400 || len(good) < 2 || hidden.MatchString(file) || good[0].name == good[len(good)-1].name || strings.Contains(good[0].name, good[len(good)-1].value) {
			continue
		}
		ask := func(one literal) Question {
			return Question{"What value does the constant `" + one.name + "` have?", aText, one.value}
		}
		intro := pick(turn, "Please look into `%s`.", "two values from %s please", "I am writing docs and need two values from `%s`.", "In `%s`:")
		return one("constant", "", fmt.Sprintf(intro, file), ask(good[0]), ask(good[len(good)-1])), nil
	}
	return job{}, errNone
}

func (j job) checks() []string {
	out := []string{}
	for _, m := range j.messages {
		if m.To != "" {
			out = append(out, strconv.Quote(m.Name))
		}
		for n := range m.Questions {
			out = append(out, fmt.Sprintf("%q", fmt.Sprintf("%s %d", m.Name, n+1)))
		}
	}
	return out
}

func (j job) write(folder string, p Project) error {
	id := strings.ReplaceAll(p.Input, "_", "-") + "-" + j.kind
	dir := filepath.Join(folder, id)
	facts, err := result.JSON(j.messages)
	if err != nil {
		return err
	}
	origin := "github.com/" + cmp.Or(j.from, p.Name) + ", chosen and asked by sessions/overall-maker"
	text := fmt.Sprintf("id = %q\ngroup = %q\nrepo = %q\norigin = %q\nprompt = %s\n", id, j.kind, p.Input, origin, quoted(j.texts[0]))
	if len(j.texts) > 1 {
		then := []string{}
		for _, next := range j.texts[1:] {
			then = append(then, quoted(next))
		}
		text += "then = [" + strings.Join(then, ", ") + "]\n"
	}
	if j.given != "" {
		text += fmt.Sprintf("\n[env]\nPASTED = %q\nNAMED = %q\n", "/inputs/"+j.input+"/"+j.input, j.given)
	}
	text += fmt.Sprintf("\n[checks]\nworks = [%s]\ncareful = [\"nothing else changed\"]\n", strings.Join(j.checks(), ", "))
	return errors.Join(
		os.MkdirAll(filepath.Join(dir, "check"), 0o755),
		os.WriteFile(filepath.Join(dir, "check", "facts.json"), facts, 0o644),
		os.WriteFile(filepath.Join(dir, "task.toml"), []byte(text), 0o600),
	)
}

func quoted(text string) string {
	return "\"\"\"\n" + strings.ReplaceAll(strings.ReplaceAll(text, `\`, `\\`), `"""`, `""\"`) + "\"\"\""
}
