// Command short-outputs-maker picks the projects of sessions/short-outputs and writes its jobs. It needs gh, Docker and the network.
// With the word again it does the same for sessions/short-outputs-again, and with the words new forms for sessions/new-forms.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	fewest      = 200
	depth       = 201
	pilots      = 1
	makerFolder = "short-outputs-maker"
	chosenFile  = "chosen.json"
	skippedFile = "skipped.tsv"
	insideWord  = "inside"
	submodule   = "160000 "
)

var (
	codeFile = regexp.MustCompile(`\.(c|cc|cpp|cs|dart|ex|exs|go|h|hpp|java|jl|js|jsx|kt|lua|m|mjs|php|py|rb|rs|scala|sh|svelte|swift|ts|tsx|vue|zig)$`)
	notAName = regexp.MustCompile(`[^a-z0-9]+`)
	forAI    = []string{"CLAUDE.md", ".claude", ".mcp.json"}
)

type trial struct {
	jobs, side           string
	tests, mostKB, start int
	groups               []group
	searches             finder
	tools                []string
}

type group struct {
	name string
	size int
}

var trials = map[string]trial{
	"": {
		jobs: "short-outputs", side: "short-outputs-side", tests: 20, mostKB: 300_000,
		groups: []group{{"lists", 4}, {"git", 3}}, searches: seven,
	},
	"again": {
		jobs: "short-outputs-again", side: "short-outputs-again-side", tests: 34, mostKB: 200_000, start: 231,
		groups: []group{{"", 4}}, searches: again,
	},
	"new forms": {
		jobs: "new-forms", side: "new-forms-side", tests: 34, mostKB: 200_000, start: 582,
		groups: []group{{"", 4}}, searches: newForms, tools: []string{"claude"},
	},
}

// Project is one chosen repository; Use is "test" or "pilot".
type Project struct {
	Name   string `json:"name"`
	Input  string `json:"input"`
	Commit string `json:"commit"`
	Use    string `json:"use"`
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	do := func() error { return choose(ctx, os.Stdout, strings.Join(os.Args[1:], " ")) }
	if len(os.Args) == 5 && os.Args[1] == insideWord {
		do = func() error {
			return inside(ctx, os.Stdout, os.Args[2], os.Args[3], trials[os.Args[4]].searches)
		}
	}
	if err := do(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func choose(ctx context.Context, out io.Writer, name string) error {
	t, known := trials[name]
	if !known {
		return fmt.Errorf("there is no test %q", name)
	}
	root, err := repo.Root()
	if err != nil {
		return err
	}
	folder := filepath.Join(root, "sessions")
	var list []struct{ Name string }
	raw, err := os.ReadFile(filepath.Join(folder, "flavors-confirm", "search.json"))
	if err := errors.Join(err, json.Unmarshal(raw, &list)); err != nil {
		return err
	}
	used, err := os.ReadFile(filepath.Join(folder, t.jobs, "used.txt"))
	if err != nil {
		return err
	}
	barred := map[string]bool{}
	for name := range strings.Lines(string(used)) {
		barred[letters(name)] = true
	}
	program, err := inputs.Keep("maker", time.Now().UTC().Format("20060102150405"), func(into string) error {
		return repo.Build(ctx, filepath.Join(folder, makerFolder), filepath.Join(into, "maker"))
	})
	if err != nil {
		return err
	}
	return walk(ctx, out, maker{trial: t, name: name, folder: folder, program: program, barred: barred}, list)
}

type maker struct {
	trial
	name, folder, program string
	barred                map[string]bool
}

func walk(ctx context.Context, out io.Writer, m maker, list []struct{ Name string }) error {
	before, reasons, err := earlier(filepath.Join(m.folder, m.jobs))
	if err != nil {
		return err
	}
	chosen := []Project{}
	for _, one := range list[m.start:] {
		if len(chosen) == m.tests+pilots {
			break
		}
		if reasons[one.Name] != "" {
			continue
		}
		p, reason, err := m.try(ctx, one.Name, before[one.Name], len(chosen))
		if err != nil {
			return fmt.Errorf("%s: %w", one.Name, err)
		}
		if reason != "" {
			fmt.Fprintf(out, "%s: %s\n", one.Name, reason)
			reasons[one.Name] = reason
		} else {
			p.Use = "test"
			if len(chosen) >= m.tests {
				p.Use = "pilot"
			}
			chosen = append(chosen, p)
			fmt.Fprintf(out, "%s: %s %d\n", one.Name, p.Use, len(chosen))
		}
		if len(chosen) >= len(before) {
			if err := keep(filepath.Join(m.folder, m.jobs), chosen, list, reasons); err != nil {
				return err
			}
		}
	}
	return nil
}

func earlier(folder string) (before map[string]string, reasons map[string]string, err error) {
	before, reasons = map[string]string{}, map[string]string{}
	raw, err := os.ReadFile(filepath.Join(folder, chosenFile))
	if errors.Is(err, fs.ErrNotExist) {
		return before, reasons, nil
	}
	var chosen []Project
	if err := errors.Join(err, json.Unmarshal(raw, &chosen)); err != nil {
		return nil, nil, err
	}
	for _, p := range chosen {
		before[p.Name] = p.Commit
	}
	raw, err = os.ReadFile(filepath.Join(folder, skippedFile))
	for line := range strings.Lines(string(raw)) {
		name, reason, _ := strings.Cut(strings.TrimSpace(line), "\t")
		reasons[name] = reason
	}
	return before, reasons, err
}

func keep(folder string, chosen []Project, list []struct{ Name string }, reasons map[string]string) error {
	text, err := result.JSON(chosen)
	if err != nil {
		return err
	}
	skipped := "project\treason\n"
	for _, one := range list {
		if reasons[one.Name] != "" {
			skipped += one.Name + "\t" + reasons[one.Name] + "\n"
		}
	}
	return errors.Join(
		os.WriteFile(filepath.Join(folder, chosenFile), text, 0o600),
		os.WriteFile(filepath.Join(folder, skippedFile), []byte(skipped), 0o600),
	)
}

func letters(name string) string { return notAName.ReplaceAllString(strings.ToLower(name), "") }

func (m maker) try(ctx context.Context, name, commit string, turn int) (p Project, reason string, err error) {
	owner, short, _ := strings.Cut(name, "/")
	if m.barred[letters(short)] {
		return p, "used before", nil
	}
	if commit == "" {
		if commit, reason, err = look(ctx, owner, short, m.mostKB); err != nil || reason != "" {
			return p, reason, err
		}
	}
	p = Project{Name: name, Input: strings.Trim(notAName.ReplaceAllString(strings.ToLower(short), "_"), "_"), Commit: commit}
	source, err := inputs.Fetch(ctx, p.Input, result.Input{Kind: "git", URL: "https://github.com/" + name, Commit: commit, Depth: depth})
	if err != nil {
		return p, "", err
	}
	files, err := exec.CommandContext(ctx, "git", "-C", source, "ls-files", "--stage").Output()
	if err != nil {
		return p, "", err
	}
	code := 0
	for file := range strings.Lines(string(files)) {
		if strings.HasPrefix(file, submodule) {
			return p, "has parts from other repositories", nil
		}
		if codeFile.MatchString(strings.TrimSpace(file)) {
			code++
		}
	}
	if code <= fewest {
		return p, fmt.Sprintf("%d files of code", code), nil
	}
	reason, err = m.write(ctx, source, p, turn)
	return p, reason, err
}

const query = `query($owner:String!,$name:String!){repository(owner:$owner,name:$name){diskUsage object(expression:"HEAD:"){... on Tree{entries{name}}} ` +
	`defaultBranchRef{target{oid ... on Commit{history{totalCount}}}}}}`

func look(ctx context.Context, owner, name string, mostKB int) (commit, reason string, err error) {
	raw, err := exec.CommandContext(ctx, "gh", "api", "graphql", "-f", "query="+query, "-f", "owner="+owner, "-f", "name="+name).Output()
	if err != nil {
		return "", "GitHub does not know it any more", nil //nolint:nilerr // a project that is gone is left out, and the list goes on
	}
	var got struct {
		Data struct {
			Repository struct {
				DiskUsage int
				Object    struct{ Entries []struct{ Name string } }
				Default   struct {
					Target struct {
						OID     string
						History struct{ TotalCount int }
					}
				} `json:"defaultBranchRef"`
			}
		}
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		return "", "", err
	}
	is := got.Data.Repository
	switch {
	case is.DiskUsage > mostKB:
		return "", fmt.Sprintf("%d MB", is.DiskUsage/1000), nil
	case is.Default.Target.History.TotalCount <= fewest:
		return "", fmt.Sprintf("%d commits", is.Default.Target.History.TotalCount), nil
	}
	for _, entry := range is.Object.Entries {
		if slices.Contains(forAI, entry.Name) {
			return "", "has " + entry.Name, nil
		}
	}
	return is.Default.Target.OID, "", nil
}

func (m maker) write(ctx context.Context, source string, p Project, turn int) (reason string, err error) {
	var plan session.Plan
	if _, err := toml.DecodeFile(filepath.Join(m.folder, m.jobs+".toml"), &plan); err != nil {
		return "", err
	}
	work, err := os.MkdirTemp("", "short-outputs-")
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(work)) }()
	if err := plan.Workspace(ctx, session.Containers, map[string]string{p.Input: source}, source, work); err != nil {
		if ctx.Err() == nil && m.name != "" {
			return "its history cannot be rebuilt", nil
		}
		return "", err
	}
	box := sandbox.Box{
		Work: work, Timeout: 20 * time.Minute, Path: plan.Path,
		Inputs: map[string]string{"maker": m.program, m.side: filepath.Join(m.folder, m.side)},
	}
	for _, tool := range m.tools {
		if box.Inputs[tool], err = inputs.Fetch(ctx, tool, plan.Inputs[tool].Pin()); err != nil {
			return "", err
		}
	}
	text, code, err := box.Run(ctx, "sh /inputs/"+m.side+"/times.sh && cd /work/repo && /inputs/maker/maker "+insideWord+" "+p.Input+" "+strconv.Itoa(turn)+" '"+m.name+"'", "")
	if err != nil {
		return "", err
	}
	if code != 0 {
		return "", errors.New(strings.TrimSpace(text))
	}
	var found Found
	if err := json.Unmarshal([]byte(text), &found); err != nil {
		return "", err
	}
	if found.Missing != "" {
		return "no output of " + found.Missing + " fits", nil
	}
	at := 0
	for _, g := range m.groups {
		err = errors.Join(err, writeJob(filepath.Join(m.folder, m.jobs), p, g.name, found.Outputs[at:at+g.size]))
		at += g.size
	}
	return "", err
}

func writeJob(folder string, p Project, group string, outputs []Output) error {
	id := strings.ReplaceAll(p.Input, "_", "-")
	if group == "" {
		group = "outputs"
	} else {
		id += "-" + group
	}
	dir := filepath.Join(folder, id)
	facts, err := result.JSON(outputs)
	if err != nil {
		return err
	}
	works, messages := []string{}, []string{}
	for _, one := range outputs {
		for n := range one.Questions {
			works = append(works, fmt.Sprintf("%q", fmt.Sprintf("%s %d", one.Name, n+1)))
		}
		messages = append(messages, quoted(message(one)))
	}
	var job bytes.Buffer
	fmt.Fprintf(&job, "id = %q\ngroup = %q\nrepo = %q\norigin = %q\nprompt = %s\n", id, group, p.Input,
		"github.com/"+p.Name+", chosen and asked by sessions/short-outputs-maker", messages[0])
	fmt.Fprintf(&job, "then = [%s]\n\n[checks]\nworks = [%s]\ncareful = [\"nothing changed\"]\n", strings.Join(messages[1:], ", "), strings.Join(works, ", "))
	return errors.Join(
		os.MkdirAll(filepath.Join(dir, "check"), 0o755),
		os.WriteFile(filepath.Join(dir, "check", "facts.json"), facts, 0o644),
		os.WriteFile(filepath.Join(dir, "task.toml"), job.Bytes(), 0o600),
	)
}

func message(one Output) string {
	text := "Run exactly this command, once:\n\n" + one.Command + "\n\nAnswer from what it prints, and run nothing else.\n"
	for n, q := range one.Questions {
		text += fmt.Sprintf("%d. %s\n", n+1, q.Ask)
	}
	return text + "\nEnd your reply with three lines that start with 1:, 2: and 3: and hold only the answers."
}

func quoted(text string) string {
	return "\"\"\"\n" + strings.ReplaceAll(strings.ReplaceAll(text, `\`, `\\`), `"""`, `""\"`) + "\"\"\""
}
