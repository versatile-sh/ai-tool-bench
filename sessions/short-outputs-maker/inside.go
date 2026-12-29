package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	seed     = "short outputs 1"
	least    = 3_000
	leastLS  = 500
	most     = 28_000
	upstream = "upstream"
	letter   = 10
)

var (
	plainName = regexp.MustCompile(`^[\w./@+=-]+$`)
	noSpace   = regexp.MustCompile(`^[!-~]*$`)
	ascii     = regexp.MustCompile(`^[\t\n -~]*$`)
	address   = regexp.MustCompile(`[\w.+-]+@([\w-]+\.)+[A-Za-z]{2,}`)
)

// Question is one question about an output, with its answer and the two commands that computed it.
type Question struct {
	Ask string `json:"ask"`
	// Kind says how the judge compares: as a set, as lines or as fields in their order.
	Kind string `json:"kind"`
	// Form is what an answer looks like, right or wrong; a reply in another form goes to readers.
	Form        string `json:"form"`
	Answer      string `json:"answer"`
	FromOutput  string `json:"from_output"`
	FromProject string `json:"from_project"`
	// About says what the answer is made of; only sessions/new-forms counts that.
	About string `json:"about,omitempty"`
}

// Output is what one command prints without our program, and what is asked about it.
type Output struct {
	Name       string     `json:"name"`
	Command    string     `json:"command"`
	Characters int        `json:"characters"`
	SHA256     string     `json:"sha256"`
	Questions  []Question `json:"questions"`

	text string
	ctx  context.Context //nolint:containedctx // it lives as long as the search in one container
	key  string
}

// Found is what the search in one project gave; Missing names the first command without a fitting output.
type Found struct {
	Outputs []Output `json:"outputs"`
	Missing string   `json:"missing"`
}

type asker func(o *Output) []Question

type search struct {
	name    string
	least   int
	order   []string
	command func(string) string
	ask     func(string) asker
	or      []search
}

type finder func(folders, files, commits []string, tip string, turn int) []search

func inside(ctx context.Context, out io.Writer, project, place string, searches finder) error {
	turn, err := strconv.Atoi(place)
	if err != nil {
		return err
	}
	folders, err := folders(ctx)
	if err != nil {
		return err
	}
	files, err := listed(ctx, "git ls-tree -r --name-only HEAD")
	if err != nil {
		return err
	}
	commits, err := listed(ctx, "git log --no-merges --max-count=200 --format=%H "+upstream+" --not $(cat .git/shallow 2>/dev/null)")
	if err != nil {
		return err
	}
	tip, err := listed(ctx, "git rev-parse "+upstream)
	if err != nil {
		return err
	}
	found, taken := Found{}, ""
	for _, s := range searches(folders, files, commits, tip[0], turn) {
		one, at := first(ctx, project, s, taken)
		for i := 0; one == nil && i < len(s.or); i++ {
			one, at = first(ctx, project, s.or[i], taken)
		}
		if one == nil {
			found.Missing = s.name
			break
		}
		if s.name == "git diff" {
			taken = at
		}
		found.Outputs = append(found.Outputs, *one)
	}
	return json.NewEncoder(out).Encode(found)
}

func seven(folders, files, commits []string, tip string, turn int) []search {
	second := turn%2 == 1
	lists := lists(folders, second)
	return []search{
		{name: "find", least: least, order: folders, command: findIn, ask: askFind},
		lists[0], lists[1], lists[2],
		{name: "git diff", least: least, order: commits, command: diffOf, ask: func(c string) asker { return askDiff(before(c), cut(c)) }},
		{name: "git show", least: least, order: commits, command: showOf, ask: func(c string) asker { return askShow(before(c), cut(c), second) }},
		{name: "git blame", least: least, order: files, command: func(f string) string { return "git blame " + cut(tip) + " -- " + f }, ask: func(f string) asker { return askBlame(cut(tip), f) }},
	}
}

func lists(folders []string, second bool) [3]search {
	return [3]search{
		{name: "ls", least: leastLS, order: folders, command: func(d string) string { return "ls " + d }, ask: askList(second)},
		{name: "ls -R", least: least, order: folders, command: func(d string) string { return "ls -R " + d }, ask: askDeep},
		{name: "ls -l", least: least, order: folders, command: func(d string) string { return "ls -l " + d }, ask: askLong},
	}
}

func again(folders, _, commits []string, _ string, turn int) []search {
	kinds := lists(folders, turn%2 == 1)
	list := kinds[turn%3]
	list.or = []search{kinds[(turn+1)%3], kinds[(turn+2)%3]}
	return []search{
		{name: "find", least: least, order: folders, command: findIn, ask: askPaths},
		list,
		{name: "git diff", least: least, order: commits, command: diffOf, ask: func(c string) asker { return askBlocks(before(c), cut(c)) }},
		{name: "git show", least: least, order: commits, command: showOf, ask: func(c string) asker { return askNumbers(before(c), cut(c)) }},
	}
}

func findIn(folder string) string { return "find " + folder + " -type f" }

func before(commit string) string { return cut(commit) + "~1" }

func diffOf(commit string) string { return "git diff " + before(commit) + " " + cut(commit) }

func showOf(commit string) string { return "git show " + cut(commit) }

func cut(commit string) string { return commit[:letter] }

func folders(ctx context.Context) ([]string, error) {
	all, err := listed(ctx, "git ls-tree -r -d --name-only HEAD")
	return slices.DeleteFunc(all, func(name string) bool { return strings.HasPrefix(name, ".") || strings.Contains(name, "/.") }), err
}

func listed(ctx context.Context, command string) ([]string, error) {
	text, err := shell(ctx, command, "")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", command, err)
	}
	return slices.DeleteFunc(strings.Split(strings.TrimSpace(text), "\n"), func(name string) bool { return !plainName.MatchString(name) }), nil
}

func shell(ctx context.Context, command, stdin string) (string, error) {
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Stdin = strings.NewReader(stdin)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	return out.String(), err
}

func first(ctx context.Context, project string, s search, taken string) (out *Output, at string) {
	for _, item := range sorted(s.name, s.order, func(item string) string { return item }) {
		if item == taken {
			continue
		}
		command := s.command(item)
		text, err := shell(ctx, command, "")
		if err != nil || len(text) < s.least || len(text) > most || !ascii.MatchString(text) || foreign(text) || endsEmpty(text) {
			continue
		}
		sum := sha256.Sum256([]byte(text))
		o := &Output{Name: s.name, Command: command, Characters: len(text), SHA256: hex.EncodeToString(sum[:]), text: text, ctx: ctx, key: project + " " + command}
		if o.Questions = s.ask(item)(o); len(o.Questions) == 3 {
			return o, item
		}
	}
	return nil, ""
}

func endsEmpty(text string) bool {
	all := rows(text)
	return strings.TrimSpace(all[len(all)-1]) == ""
}

func foreign(text string) bool {
	return slices.ContainsFunc(address.FindAllString(text, -1), func(one string) bool { return !strings.HasSuffix(one, "@example.com") })
}

func sorted[T any](key string, items []T, name func(T) string) []T {
	sum := func(item T) string {
		all := sha256.Sum256([]byte(seed + "\x00" + key + "\x00" + name(item)))
		return string(all[:])
	}
	out := slices.Clone(items)
	slices.SortStableFunc(out, func(a, b T) int { return cmp.Compare(sum(a), sum(b)) })
	return out
}

func (o *Output) settle(q Question) (Question, bool) {
	clean := func(text string, err error) string {
		if err != nil {
			return ""
		}
		return strings.Join(strings.Split(strings.TrimSpace(text), "\n"), ", ")
	}
	q.Answer = clean(shell(o.ctx, q.FromOutput, o.text))
	other := clean(shell(o.ctx, q.FromProject, ""))
	return q, q.Answer != "" && q.Answer == other && regexp.MustCompile(q.Form).MatchString(q.Answer)
}

func pick[T any](o *Output, n int, items []T, name func(T) string, ask func(T) Question) (Question, bool) {
	const tries = 12
	for i, item := range sorted(fmt.Sprintf("%s %d", o.key, n), items, name) {
		if i == tries {
			break
		}
		if q, ok := o.settle(ask(item)); ok {
			return q, true
		}
	}
	return Question{}, false
}

func itself(text string) string { return text }

func three(found ...func() (Question, bool)) []Question {
	out := []Question{}
	for _, find := range found {
		q, ok := find()
		if !ok {
			return nil
		}
		out = append(out, q)
	}
	return out
}

func sq(text string) string { return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'" }

func tidy(name string) bool { return plainName.MatchString(name) }

func rows(text string) []string { return strings.Split(strings.TrimSuffix(text, "\n"), "\n") }

func byFolder(files []string) map[string][]string {
	out := map[string][]string{}
	for _, file := range files {
		out[path.Dir(file)] = append(out[path.Dir(file)], path.Base(file))
	}
	return out
}

func below(top, dir string) int { return strings.Count(strings.TrimPrefix(dir, top), "/") }
