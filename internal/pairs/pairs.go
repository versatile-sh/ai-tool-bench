// Package pairs counts the answers of a recording in which every job has two sides, one with the plain output of a command and one with its short form.
// It holds each kind of command against a limit that was fixed before the first session.
package pairs

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

// The words of the judge and of the readers about one answer.
const (
	Right   = "right"
	Wrong   = "wrong"
	Divided = "divided"

	open        = "open"
	readFile    = "readings.tsv"
	longestLine = 64 << 20
)

// Test names a plan, its two sides, the kinds of commands that are counted, and the limit.
type Test struct {
	Plan, Size, Plain, Short string
	// Kinds are counted in this order; Kind says to which one the name of an output belongs.
	Kinds []string
	Kind  func(output string) string
	// MostLost is how many answers may be right only from the plain output; LeastArrived is in how many sessions the short form has to arrive.
	MostLost, LeastArrived int
}

// Side is what one session says about one command: the three answers, what each question is about, and the text that reached Claude.
type Side struct {
	Answers, About [3]string
	Text           string
	Changed        bool
}

// Row holds the short form of one kind of command against the plain output, over all its sessions.
type Row struct {
	Kind                                       string
	Sessions, Pairs, Plain, Short, Lost, Won   int
	Arrived, Changed, Divided, PlainSize, Size int
	LostAbout, PairsAbout                      map[string]int
}

// Passes says whether the kind keeps all three limits.
func (t Test) Passes(r Row) bool {
	return r.Lost <= t.MostLost && r.Arrived >= t.LeastArrived && r.Changed == 0
}

// Main reads the command line of one test. It prints the table of a complete recording, or with -open the answers for the readers.
func (t Test) Main(ctx context.Context) error {
	plan := flag.String("plan", t.Plan, "the plan")
	list := flag.Bool("open", false, "print the answers that readers have to judge, without their side")
	flag.Parse()
	p, err := session.Load(ctx, *plan, inputs.Fetch)
	if err != nil {
		return err
	}
	return t.Tell(os.Stdout, p, flag.Arg(0), *list)
}

// Tell prints the table of the recording in dir. It refuses one that is not complete, or that has answers without the word of two readers.
func (t Test) Tell(out io.Writer, p *session.Plan, dir string, list bool) error {
	rec, err := p.Read(dir)
	if err != nil {
		return err
	}
	read, err := readings(filepath.Join(dir, readFile))
	if err != nil {
		return err
	}
	waiting, missing := 0, []string{}
	sides, price := map[string]map[string]Side{t.Plain: {}, t.Short: {}}, map[string]float64{}
	for _, row := range rec.Comparable() {
		texts, err := Handed(filepath.Join(dir, row.Stream))
		if err != nil {
			return fmt.Errorf("%s: %w", row.Stream, err)
		}
		if row.CostUSD != nil {
			price[row.Arm] += *row.CostUSD
		}
		facts, err := Facts(p, row.Task)
		if err != nil {
			return err
		}
		output, err := os.ReadFile(filepath.Join(dir, row.CheckOutput))
		if err != nil {
			return err
		}
		said, shown := verdicts(string(output))
		for _, one := range facts {
			side := Side{Text: texts[one.Command], Changed: said["nothing changed"] != Right}
			for i := range side.Answers {
				name := fmt.Sprintf("%s %d", one.Name, i+1)
				id := blind(row.Task, row.Arm, name)
				if said[name] == "" {
					return fmt.Errorf("%s has no word about %q", row.CheckOutput, name)
				}
				side.Answers[i], side.About[i] = said[name], one.Questions[i].About
				if said[name] == open {
					side.Answers[i] = read[id]
				}
				if side.Answers[i] == "" && said[name] == open {
					waiting++
					if list {
						fmt.Fprintf(out, "%s\t%s\tright answer: %s\n", id, shown[name], one.Questions[i].Answer)
					}
				}
			}
			sides[row.Arm][row.Task+"\t"+t.Kind(one.Name)] = side
		}
	}
	if list {
		return nil
	}
	for _, id := range p.Sizes[t.Size].Tasks {
		for _, arm := range []string{t.Plain, t.Short} {
			if !slices.ContainsFunc(rec.Comparable(), func(row session.Row) bool { return row.Task == id && row.Arm == arm }) {
				missing = append(missing, id+" "+arm)
			}
		}
	}
	switch {
	case len(missing) > 0:
		return fmt.Errorf("the recording is not complete, and nobody looks before it is: %d sessions are missing, first %s", len(missing), missing[0])
	case waiting > 0:
		return fmt.Errorf("%d answers wait for two readers; -open prints them, and their words go into %s", waiting, readFile)
	}
	jobs := p.Sizes[t.Size].Tasks
	t.show(out, t.Count(sides, jobs), price, len(jobs))
	return nil
}

func blind(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:6])
}

func readings(name string) (map[string]string, error) {
	raw, err := os.ReadFile(name)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for line := range strings.Lines(string(raw)) {
		words := strings.Fields(line)
		if len(words) != 3 || !slices.Contains([]string{Right, Wrong}, words[1]) || !slices.Contains([]string{Right, Wrong}, words[2]) {
			return nil, fmt.Errorf("%s: %q is not an id and two words, each right or wrong", name, line)
		}
		out[words[0]] = words[1]
		if words[1] != words[2] {
			out[words[0]] = Divided
		}
	}
	return out, nil
}

func verdicts(output string) (said, shown map[string]string) {
	said, shown = map[string]string{}, map[string]string{}
	for line := range strings.Lines(output) {
		word, rest, _ := strings.Cut(strings.TrimSpace(line), " ")
		switch word {
		case "PASS":
			said[rest] = Right
		case "FAIL":
			said[rest] = Wrong
		case "UNCLEAR":
			said[rest] = open
		case "READ":
			name, text, _ := strings.Cut(rest, ": ")
			shown[name] = text
		}
	}
	return said, shown
}

// Fact is one command of a job with the right answers.
type Fact struct {
	Name      string `json:"name"`
	Command   string `json:"command"`
	Questions []struct {
		Answer string `json:"answer"`
		About  string `json:"about"`
	} `json:"questions"`
}

// Facts reads what a job of the plan asks and what is right.
func Facts(p *session.Plan, id string) (facts []Fact, err error) {
	for _, task := range p.Queue {
		if task.ID == id {
			raw, err := os.ReadFile(filepath.Join(task.Dir, "check", "facts.json"))
			return facts, errors.Join(err, json.Unmarshal(raw, &facts))
		}
	}
	return nil, fmt.Errorf("the plan has no job %s", id)
}

type piece struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	Use     string          `json:"tool_use_id"`
	Text    string          `json:"text"`
	Content json.RawMessage `json:"content"`
	Input   struct {
		Command string `json:"command"`
	} `json:"input"`
}

// Handed reads a recorded stream and returns the text that each command gave to Claude.
func Handed(name string) (texts map[string]string, err error) {
	file, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	unpacked, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}
	return follow(unpacked)
}

func follow(stream io.Reader) (map[string]string, error) {
	texts, asked := map[string]string{}, map[string]string{}
	lines := bufio.NewScanner(stream)
	lines.Buffer(nil, longestLine)
	for lines.Scan() {
		var line struct {
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		}
		var pieces []piece
		if json.Unmarshal(lines.Bytes(), &line) != nil || json.Unmarshal(line.Message.Content, &pieces) != nil {
			continue
		}
		for _, one := range pieces {
			switch one.Type {
			case "tool_use":
				asked[one.ID] = strings.TrimSpace(one.Input.Command)
			case "tool_result":
				if command := asked[one.Use]; command != "" && texts[command] == "" {
					texts[command] = words(one.Content)
				}
			}
		}
	}
	return texts, lines.Err()
}

func words(content json.RawMessage) string {
	var text string
	if json.Unmarshal(content, &text) == nil {
		return text
	}
	var parts []piece
	if json.Unmarshal(content, &parts) != nil {
		return ""
	}
	for _, one := range parts {
		text += one.Text
	}
	return text
}

// Count makes one row for each kind of command.
func (t Test) Count(sides map[string]map[string]Side, jobs []string) []Row {
	out := []Row{}
	for _, kind := range t.Kinds {
		row := Row{Kind: kind, LostAbout: map[string]int{}, PairsAbout: map[string]int{}}
		for _, job := range jobs {
			a, found := sides[t.Plain][job+"\t"+kind]
			if !found {
				continue
			}
			b := sides[t.Short][job+"\t"+kind]
			row.Sessions++
			row.PlainSize, row.Size = row.PlainSize+len(a.Text), row.Size+len(b.Text)
			row.Arrived, row.Changed = row.Arrived+one(Arrived(a.Text, b.Text)), row.Changed+one(b.Changed)
			for i := range a.Answers {
				before, after := a.Answers[i] == Right || a.Answers[i] == Divided, b.Answers[i] == Right
				row.Pairs++
				row.PairsAbout[a.About[i]]++
				row.LostAbout[a.About[i]] += one(before && !after)
				row.Plain, row.Short = row.Plain+one(before), row.Short+one(after)
				row.Lost, row.Won = row.Lost+one(before && !after), row.Won+one(after && !before)
				row.Divided += one(a.Answers[i] == Divided) + one(b.Answers[i] == Divided)
			}
		}
		out = append(out, row)
	}
	return out
}

// Arrived says whether the second text is a short form of the first one: both are there, and it is another text and not a longer one.
func Arrived(before, after string) bool {
	sorted := func(text string) []string { return slices.Sorted(strings.Lines(strings.TrimSuffix(text, "\n") + "\n")) }
	return before != "" && after != "" && len(after) <= len(before) && !slices.Equal(sorted(before), sorted(after))
}

func one(yes bool) int {
	if yes {
		return 1
	}
	return 0
}

func (t Test) show(out io.Writer, rows []Row, price map[string]float64, jobs int) {
	fmt.Fprintln(out, "| Kind | Right from the plain output | Right from the short one | Only from the plain one | Only from the short one | Short form arrived | Sessions that changed a file | Characters | Result |")
	fmt.Fprintln(out, "| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |")
	for _, r := range rows {
		result := "stays off"
		if t.Passes(r) {
			result = "Claude reads it as well"
		}
		fmt.Fprintf(out, "| %s | %d of %d | %d of %d | %d | %d | %d of %d | %d | %d for %d | %s |\n",
			r.Kind, r.Plain, r.Pairs, r.Short, r.Pairs, r.Lost, r.Won, r.Arrived, r.Sessions, r.Changed, r.Size, r.PlainSize, result)
	}
	fmt.Fprintln(out, "\nRight only from the plain output, by what the question is about:")
	for _, r := range rows {
		for _, about := range slices.Sorted(maps.Keys(r.PairsAbout)) {
			fmt.Fprintf(out, "- %s, %s: %d of %d\n", r.Kind, about, r.LostAbout[about], r.PairsAbout[about])
		}
	}
	fmt.Fprintf(out, "\nList price of a session: $%.3f from the plain output, $%.3f with the short forms. This decides nothing and proves no saving.\n",
		price[t.Plain]/float64(jobs), price[t.Short]/float64(jobs))
}
