// Command short-outputs-again-table counts the answers of a complete recording of sessions/short-outputs-again and holds the new short forms against the limit.
// With -open it prints the answers that readers have to judge, without their side.
package main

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
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	plain    = "no-tool"
	ours     = "new-form"
	former   = "old-form"
	size     = "final"
	readFile = "readings.tsv"

	mostLost    = 2
	leastShort  = 31
	longestLine = 64 << 20

	right   = "right"
	wrong   = "wrong"
	open    = "open"
	divided = "divided"
)

var (
	commands = []string{"find", "ls", "git diff", "git show"}
	arms     = []string{plain, ours, former}
)

// Side is what one session says about one command: the three answers and the text that reached Claude.
type Side struct {
	Answers [3]string
	Text    string
	Changed bool
}

// Row holds one side against the plain output, for one command over all its sessions.
type Row struct {
	Command, Arm                                  string
	Sessions, Pairs, Plain, Short, Lost, Won      int
	Arrived, Changed, Divided, PlainSize, OurSize int
}

// Passes says whether the command keeps all three limits.
func (r Row) Passes() bool { return r.Lost <= mostLost && r.Arrived >= leastShort && r.Changed == 0 }

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	plan := flag.String("plan", "sessions/short-outputs-again.toml", "the plan")
	list := flag.Bool("open", false, "print the answers that readers have to judge")
	flag.Parse()
	if err := run(ctx, os.Stdout, *plan, flag.Arg(0), *list); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, out io.Writer, plan, dir string, list bool) error {
	p, err := session.Load(ctx, plan, inputs.Fetch)
	if err != nil {
		return err
	}
	return tell(out, p, dir, list)
}

func tell(out io.Writer, p *session.Plan, dir string, list bool) error {
	rec, err := p.Read(dir)
	if err != nil {
		return err
	}
	read, err := readings(filepath.Join(dir, readFile))
	if err != nil {
		return err
	}
	waiting, missing := 0, []string{}
	sides, price := map[string]map[string]Side{plain: {}, ours: {}, former: {}}, map[string]float64{}
	for _, row := range rec.Comparable() {
		texts, err := handed(filepath.Join(dir, row.Stream))
		if err != nil {
			return fmt.Errorf("%s: %w", row.Stream, err)
		}
		if row.CostUSD != nil {
			price[row.Arm] += *row.CostUSD
		}
		facts, err := factsOf(p, row.Task)
		if err != nil {
			return err
		}
		output, err := os.ReadFile(filepath.Join(dir, row.CheckOutput))
		if err != nil {
			return err
		}
		said, shown := verdicts(string(output))
		for _, one := range facts {
			side := Side{Text: texts[one.Command], Changed: said["nothing changed"] != right}
			for i := range side.Answers {
				name := fmt.Sprintf("%s %d", one.Name, i+1)
				id := blind(row.Task, row.Arm, name)
				if said[name] == "" {
					return fmt.Errorf("%s has no word about %q", row.CheckOutput, name)
				}
				side.Answers[i] = said[name]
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
			sides[row.Arm][row.Task+"\t"+kind(one.Name)] = side
		}
	}
	if list {
		return nil
	}
	for _, id := range p.Sizes[size].Tasks {
		for _, arm := range arms {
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
	jobs := p.Sizes[size].Tasks
	show(out, append(count(sides, jobs, plain, ours), count(sides, jobs, plain, former)...), price, len(jobs))
	better(out, count(sides, jobs, former, ours))
	return nil
}

func kind(command string) string {
	if strings.HasPrefix(command, "ls") {
		return "ls"
	}
	return command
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
		if len(words) != 3 || !slices.Contains([]string{right, wrong}, words[1]) || !slices.Contains([]string{right, wrong}, words[2]) {
			return nil, fmt.Errorf("%s: %q is not an id and two words, each right or wrong", name, line)
		}
		out[words[0]] = words[1]
		if words[1] != words[2] {
			out[words[0]] = divided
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
			said[rest] = right
		case "FAIL":
			said[rest] = wrong
		case "UNCLEAR":
			said[rest] = open
		case "READ":
			name, text, _ := strings.Cut(rest, ": ")
			shown[name] = text
		}
	}
	return said, shown
}

type fact struct {
	Name      string `json:"name"`
	Command   string `json:"command"`
	Questions []struct {
		Answer string `json:"answer"`
	} `json:"questions"`
}

func factsOf(p *session.Plan, id string) (facts []fact, err error) {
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

func handed(name string) (texts map[string]string, err error) {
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

func count(sides map[string]map[string]Side, jobs []string, first, second string) []Row {
	out := []Row{}
	for _, command := range commands {
		row := Row{Command: command, Arm: second}
		for _, job := range jobs {
			a, found := sides[first][job+"\t"+command]
			if !found {
				continue
			}
			b := sides[second][job+"\t"+command]
			row.Sessions++
			row.PlainSize, row.OurSize = row.PlainSize+len(a.Text), row.OurSize+len(b.Text)
			if arrived(a.Text, b.Text) {
				row.Arrived++
			}
			if b.Changed {
				row.Changed++
			}
			for i := range a.Answers {
				before, after := a.Answers[i] == right || a.Answers[i] == divided, b.Answers[i] == right
				row.Pairs++
				row.Plain, row.Short = row.Plain+one(before), row.Short+one(after)
				row.Lost, row.Won = row.Lost+one(before && !after), row.Won+one(after && !before)
				row.Divided += one(a.Answers[i] == divided) + one(b.Answers[i] == divided)
			}
		}
		out = append(out, row)
	}
	return out
}

func arrived(before, after string) bool {
	sorted := func(text string) []string { return slices.Sorted(strings.Lines(strings.TrimSuffix(text, "\n") + "\n")) }
	return before != "" && after != "" && len(after) <= len(before) && !slices.Equal(sorted(before), sorted(after))
}

func one(yes bool) int {
	if yes {
		return 1
	}
	return 0
}

func show(out io.Writer, rows []Row, price map[string]float64, jobs int) {
	fmt.Fprintln(out, "| Command | Form | Right from the plain output | Right from the short one | Only from the plain one | Only from the short one | Short form arrived | Sessions that changed a file | Characters | Result |")
	fmt.Fprintln(out, "| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |")
	for _, r := range rows {
		result := "decides nothing"
		switch {
		case r.Arm == ours && r.Passes():
			result = "Claude reads it as well"
		case r.Arm == ours:
			result = "stays off"
		}
		fmt.Fprintf(out, "| `%s` | %s | %d of %d | %d of %d | %d | %d | %d of %d | %d | %d for %d | %s |\n",
			r.Command, r.Arm, r.Plain, r.Pairs, r.Short, r.Pairs, r.Lost, r.Won, r.Arrived, r.Sessions, r.Changed, r.OurSize, r.PlainSize, result)
	}
	fmt.Fprintf(out, "\nList price of a session: $%.3f from the plain output, $%.3f with the new forms, $%.3f with the old ones. This decides nothing and proves no saving.\n",
		price[plain]/float64(jobs), price[ours]/float64(jobs), price[former]/float64(jobs))
}

func better(out io.Writer, rows []Row) {
	fmt.Fprintln(out, "\nThe new form against the old one:")
	for _, r := range rows {
		fmt.Fprintf(out, "- `%s`: %d right only from the new form, %d only from the old one.\n", r.Command, r.Won, r.Lost)
	}
}
