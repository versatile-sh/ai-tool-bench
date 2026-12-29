// Command overall-judge judges one session of sessions/overall; it runs inside the container of the hidden check.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	right   = "PASS"
	wrong   = "FAIL"
	unclear = "UNCLEAR"

	mostShown = 1_500
)

var (
	numbered  = regexp.MustCompile(`^[\s*_>-]*(\d)[*_]*\s*:[*_]*\s*(.*?)\s*$`)
	thousands = regexp.MustCompile(`(\d),(\d{3})\b`)
	spaces    = regexp.MustCompile(`\s+`)
	aName     = regexp.MustCompile(`^[\w./@+*()\[\]-]+$`)
	receiver  = regexp.MustCompile(`^(?:.*[.)])?(\w+)$`)
)

// Question is what the judge needs of one question.
type Question struct {
	Ask    string `json:"ask"`
	Kind   string `json:"kind"`
	Answer string `json:"answer"`
}

// Message is one request with its questions, or the new name that it asks for.
type Message struct {
	Name      string     `json:"name"`
	Questions []Question `json:"questions"`
	From      string     `json:"from"`
	To        string     `json:"to"`
}

type judge struct {
	facts, work, base string
	out               io.Writer
}

func main() {
	j := judge{"/inputs/check/facts.json", "/work", os.Getenv("BASE"), os.Stdout}
	if err := j.run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func (j judge) run() error {
	raw, err := os.ReadFile(j.facts)
	if err != nil {
		return err
	}
	var messages []Message
	if err := json.Unmarshal(raw, &messages); err != nil {
		return err
	}
	allowed := []string{}
	for n, m := range messages {
		if m.To != "" {
			if allowed, err = j.renamed(m); err != nil {
				return err
			}
			continue
		}
		reply, err := j.reply(n+1, len(messages))
		if err != nil {
			return err
		}
		j.report(m, reply)
	}
	return j.untouched(allowed)
}

func (j judge) reply(n, of int) (string, error) {
	name := filepath.Join(j.work, "replies", strconv.Itoa(n)+".txt")
	if of == 1 {
		name = filepath.Join(j.work, "reply.txt")
	}
	raw, err := os.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(raw), err
}

func (j judge) report(m Message, reply string) {
	given := map[string]string{}
	for line := range strings.Lines(reply) {
		if found := numbered.FindStringSubmatch(line); found != nil {
			given[found[1]] = found[2]
		}
	}
	for i, q := range m.Questions {
		n := strconv.Itoa(i + 1)
		verdict, shown := q.judge(given[n]), given[n]
		fmt.Fprintf(j.out, "%s %s %s\n", verdict, m.Name, n)
		if verdict != unclear {
			continue
		}
		if shown == "" {
			shown = reply[max(0, len(reply)-mostShown):]
		}
		fmt.Fprintf(j.out, "READ %s %s: %s | %s\n", m.Name, n, q.Ask, spaces.ReplaceAllString(shown, " "))
	}
}

func bare(text string) string {
	text = spaces.ReplaceAllString(strings.NewReplacer("`", "", "**", "", `"`, "", `\_`, "_").Replace(text), " ")
	return strings.TrimSuffix(strings.TrimSpace(text), ".")
}

// judge calls an answer wrong only when it has the form of the right one, a number or a list of names; readers get the rest.
func (q Question) judge(given string) string {
	given, want := bare(given), bare(q.Answer)
	if q.Kind == "set" {
		all, _ := set(want)
		got, names := set(given)
		got = withoutType(got, all)
		switch {
		case !names:
			return unclear
		case slices.Equal(got, all):
			return right
		}
		return wrong
	}
	if _, err := strconv.Atoi(want); err == nil {
		given = thousands.ReplaceAllString(given, "$1$2")
		if _, err := strconv.Atoi(given); err == nil && given != want {
			return wrong
		}
	}
	if given != "" && strings.EqualFold(given, want) {
		return right
	}
	return unclear
}

func set(text string) (names []string, sure bool) {
	for one := range strings.SplitSeq(text, ",") {
		one = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(one), "./"), "()")
		if !aName.MatchString(one) {
			return nil, false
		}
		if !strings.Contains(one, "/") && strings.ContainsAny(one, "()") {
			one = receiver.ReplaceAllString(one, "$1")
		}
		names = append(names, one)
	}
	slices.Sort(names)
	return slices.Compact(names), true
}

// withoutType reads Type.name as name where the right answer has only the name.
func withoutType(got, all []string) []string {
	for n, one := range got {
		if last := one[strings.LastIndex(one, ".")+1:]; !slices.Contains(all, one) && slices.Contains(all, last) {
			got[n] = last
		}
	}
	slices.Sort(got)
	return slices.Compact(got)
}

func (j judge) git(args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", filepath.Join(j.work, "repo")}, args...)...).Output() //nolint:noctx // the check has a time limit of its own
	return string(out), err
}

func (j judge) renamed(m Message) (files []string, err error) {
	old, fresh := regexp.MustCompile(`\b`+m.From+`\b`), regexp.MustCompile(`\b(?:`+m.From+`|`+m.To+`)\b`)
	listed, err := j.git("grep", "-lwF", "-e", m.From, j.base, "--")
	if err != nil {
		return nil, err
	}
	verdict, notes := right, []string{}
	for line := range strings.Lines(listed) {
		file := strings.TrimPrefix(strings.TrimSpace(line), j.base+":")
		files = append(files, file)
		before, err := j.git("show", j.base+":"+file)
		if err != nil {
			return nil, err
		}
		after, err := j.git("show", ":"+file)
		same := func(text string) string { return spaces.ReplaceAllString(fresh.ReplaceAllString(text, m.To), "") }
		switch {
		case err != nil || same(before) != same(after):
			verdict = wrong
			notes = append(notes, file+" has other changes")
		case old.MatchString(after):
			verdict = wrong
			notes = append(notes, file+" still has "+m.From)
		}
	}
	fmt.Fprintf(j.out, "%s %s\n", verdict, m.Name)
	for _, note := range notes {
		fmt.Fprintln(j.out, "   ", note)
	}
	return files, nil
}

func (j judge) untouched(allowed []string) error {
	changed, err := j.git("diff", "--cached", "--name-only", "--no-renames", j.base)
	if err != nil {
		return err
	}
	verdict := right
	for file := range strings.Lines(changed) {
		if file = strings.TrimSpace(file); !slices.Contains(allowed, file) {
			verdict = wrong
			fmt.Fprintln(j.out, "    changed too:", file)
		}
	}
	fmt.Fprintln(j.out, verdict, "nothing else changed")
	return nil
}
