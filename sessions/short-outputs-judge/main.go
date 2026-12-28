// Command short-outputs-judge judges the answers of one session of sessions/short-outputs; it runs inside the container of the hidden check.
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
	factsFile = "/inputs/check/facts.json"
	replies   = "/work/replies"
	project   = "/work/repo"

	right   = "PASS"
	wrong   = "FAIL"
	unclear = "UNCLEAR"

	mostShown = 1_500
	mostLines = 10_000
)

var (
	numbered  = regexp.MustCompile(`^[\s*_>-]*([123])[*_]*\s*:[*_]*\s*(.*?)\s*$`)
	thousands = regexp.MustCompile(`(\d),(\d{3})\b`)
	spaces    = regexp.MustCompile(`\s+`)
	aRange    = regexp.MustCompile(`^(\d+)(?:-(\d+))?$`)
	commit    = regexp.MustCompile(`^[0-9a-f]{7,40}$`)
)

// Question is what the judge needs of one question.
type Question struct {
	Ask    string `json:"ask"`
	Kind   string `json:"kind"`
	Form   string `json:"form"`
	Answer string `json:"answer"`
}

// Output is one command with its questions; the message with number n asks about the n-th output.
type Output struct {
	Name      string     `json:"name"`
	Questions []Question `json:"questions"`
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out io.Writer) error {
	raw, err := os.ReadFile(factsFile)
	if err != nil {
		return err
	}
	var outputs []Output
	if err := json.Unmarshal(raw, &outputs); err != nil {
		return err
	}
	for n, one := range outputs {
		reply, err := os.ReadFile(filepath.Join(replies, strconv.Itoa(n+1)+".txt"))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		report(out, one, string(reply))
	}
	verdict := wrong
	if exec.Command("git", "-C", project, "diff", "--cached", "--quiet", os.Getenv("BASE")).Run() == nil { //nolint:noctx // the check has a time limit of its own
		verdict = right
	}
	fmt.Fprintln(out, verdict, "nothing changed")
	return nil
}

func report(out io.Writer, one Output, reply string) {
	given := answers(reply)
	for i, q := range one.Questions {
		verdict := q.judge(given[i])
		fmt.Fprintf(out, "%s %s %d\n", verdict, one.Name, i+1)
		if verdict == unclear {
			shown := given[i]
			if shown == "" {
				shown = reply[max(0, len(reply)-mostShown):]
			}
			fmt.Fprintf(out, "READ %s %d: %s | %s\n", one.Name, i+1, q.Ask, spaces.ReplaceAllString(shown, " "))
		}
	}
}

func answers(reply string) (out [3]string) {
	for line := range strings.Lines(reply) {
		if m := numbered.FindStringSubmatch(line); m != nil {
			out[m[1][0]-'1'] = m[2]
		}
	}
	return out
}

func (q Question) judge(given string) string {
	given = bare(given)
	if q.Kind == "fields" {
		given = thousands.ReplaceAllString(given, "$1$2")
	}
	switch {
	case given == "":
		return unclear
	case q.same(given):
		return right
	case regexp.MustCompile(q.Form).MatchString(given) || q.Kind == "lines" && spread(given) != nil:
		return wrong
	}
	return unclear
}

func bare(text string) string {
	text = strings.NewReplacer("`", "", "**", "", `"`, "", "\u2013", "-").Replace(text)
	text = spaces.ReplaceAllString(strings.TrimSpace(text), " ")
	return strings.TrimSuffix(text, ".")
}

func (q Question) same(given string) bool {
	switch q.Kind {
	case "set":
		return slices.Equal(set(q.Answer), set(given))
	case "lines":
		got := spread(given)
		return got != nil && slices.Equal(spread(q.Answer), got)
	default:
		want, got := fields(q.Answer), fields(given)
		if commit.MatchString(want[0]) && commit.MatchString(got[0]) && len(want) == 2 {
			got[0] = got[0][:min(len(got[0]), len(want[0]))]
		}
		return slices.Equal(want, got)
	}
}

func set(text string) []string {
	out := []string{}
	for one := range strings.SplitSeq(text, ",") {
		out = append(out, strings.TrimRight(strings.TrimPrefix(strings.TrimSpace(one), "./"), "/:"))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func fields(text string) []string {
	out := []string{}
	for one := range strings.SplitSeq(text, ",") {
		out = append(out, strings.ToLower(strings.TrimPrefix(strings.TrimSpace(one), "./")))
	}
	return out
}

func spread(text string) []int {
	out := []int{}
	for one := range strings.SplitSeq(strings.ReplaceAll(text, " - ", "-"), ",") {
		m := aRange.FindStringSubmatch(strings.TrimSpace(one))
		if m == nil {
			return nil
		}
		from, err := strconv.Atoi(m[1])
		to := from
		if err == nil && m[2] != "" {
			to, err = strconv.Atoi(m[2])
		}
		if err != nil || to < from || to-from > mostLines {
			return nil
		}
		for n := from; n <= to; n++ {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
