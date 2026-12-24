package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/questions"
	"github.com/versatile-sh/ai-tool-bench/sessions/graphify-lib/source"
)

const fewestPlaces = 2

var otherNames = map[string][]string{
	"whisper-callers-1 valid_model_name": {"cli"},
	"tailwindcss-breaks-2 ":              {"cache", "installedTailwindVersion"},
}

var leftOut = map[string]string{
	"code_server-breaks-1": "logError is called in a function inside of listen, so both names are right",
	"hugo-breaks-1":        "a caller of New is called New as well, in another package",
	"tailwindcss-breaks-1": "some callers are functions inside of others, so both names are right",
	"vue-breaks-1":         "resolveConstructorOptions is called in Vue.prototype._init inside of initMixin, so both names are right",
}

type place struct {
	File string   `toml:"file"`
	Line []string `toml:"line"`
	Name string   `toml:"name"`
}

type item struct {
	ID       string  `toml:"id"`
	Repo     string  `toml:"repo"`
	Question string  `toml:"question"`
	Answers  []place `toml:"answers"`
}

var asked = regexp.MustCompile(`^(Which functions call|What breaks when) (\S+), defined in ([^\s,?]+)`)

func inTests(t source.Text, file string, at int) bool {
	lines := t[file][:at]
	return strings.HasSuffix(file, ".rs") && slices.ContainsFunc(lines, func(line string) bool { return strings.HasPrefix(line, "mod ") && strings.HasSuffix(line, "{") }) &&
		strings.Contains(strings.Join(lines, "\n"), "#[cfg(test)]\nmod ")
}

type code struct {
	source.Text
	defined map[string]int
}

func read(dir string) (code, error) {
	t, err := source.Load(dir)
	return code{t, t.Index().Defined}, err
}

func (t code) trace(one item, tests *regexp.Regexp) (questions.Trace, []string, error) {
	said := asked.FindStringSubmatch(one.Question)
	if said == nil {
		return questions.Trace{}, nil, fmt.Errorf("%s asks something else", one.ID)
	}
	out := questions.Trace{Kind: "callers", Repository: one.Repo}
	if said[1] != "Which functions call" {
		out.Kind = "breaks"
	}
	parts := regexp.MustCompile(`::|\.`).Split(said[2], -1)
	out.Target = questions.Function{Name: parts[len(parts)-1], Owner: strings.Join(parts[:len(parts)-1], "."), File: said[3]}
	for i, line := range t.Text[said[3]] {
		if source.Defined(line) == out.Target.Name && out.Target.From == 0 {
			out.Target.From, out.Target.To = i+1, i+1
		}
	}
	for _, a := range one.Answers {
		f := questions.Function{Name: a.Name, Owner: t.Owner(a.File, firstLine(a)), File: a.File, Plain: t.plain(a.Name), Other: otherNames[one.ID+" "+a.Name]}
		for _, line := range a.Line {
			n, err := strconv.Atoi(line)
			if err != nil {
				return out, nil, err
			}
			f.Calls = append(f.Calls, n)
		}
		f.From, f.To = f.Calls[0], f.Calls[len(f.Calls)-1]
		if tests.MatchString(a.File) || inTests(t.Text, a.File, f.From) {
			out.Free = append(out.Free, f)
		} else {
			out.Need = append(out.Need, f)
		}
	}
	for i := range out.Need {
		out.Need[i].Twin = out.Need[i].Name != "" && slices.ContainsFunc(out.Need, func(f questions.Function) bool {
			return f.Name == out.Need[i].Name && f.From != out.Need[i].From
		}) || out.Need[i].Name == out.Target.Name
	}
	return out, t.wrong(&out, tests), nil
}

func firstLine(a place) int {
	n, err := strconv.Atoi(a.Line[0])
	if err != nil {
		return 1
	}
	return n
}

func (t code) plain(name string) bool {
	return name != "" && (t.defined[name] > 1 || strings.ToLower(name) == name && !strings.Contains(strings.Trim(name, "_"), "_"))
}

func (t code) wrong(out *questions.Trace, tests *regexp.Regexp) []string {
	var look []string
	several := t.defined[out.Target.Name] > 1
	known := slices.Concat(out.Need, out.Free, []questions.Function{out.Target})
	for _, line := range unexplained(t.Text, *out) {
		if !several {
			look = append(look, line.String())
		}
		around := t.Around(line.file)[line.at-1]
		name := source.Bare(around)
		if !several || name == "" || tests.MatchString(line.file) || slices.ContainsFunc(known, func(k questions.Function) bool { return k.Name == name }) {
			continue
		}
		f := questions.Function{Name: name, Owner: strings.TrimSuffix(strings.TrimSuffix(around, name), "."), File: line.file, From: line.at, To: line.at, Calls: []int{line.at}, Plain: t.plain(name)}
		out.Wrong = append(out.Wrong, f)
		known = append(known, f)
	}
	return look
}

func jobs(out io.Writer, folder, into string, fetched func(name string) (string, error)) error {
	plan, err := questions.Read(folder)
	if err != nil {
		return err
	}
	var c struct {
		Items []item `toml:"items"`
	}
	if _, err := toml.DecodeFile(filepath.Join(folder, "case.toml"), &c); err != nil {
		return err
	}
	count := 0
	for _, r := range plan.Repositories {
		tests, err := regexp.Compile(plan.Languages[r.Language].Tests)
		if err != nil {
			return err
		}
		dir, err := fetched(r.Name)
		if err != nil {
			return err
		}
		t, err := read(dir)
		if err != nil {
			return err
		}
		for _, one := range c.Items {
			if one.Repo != r.Name || !asked.MatchString(one.Question) {
				continue
			}
			if why := leftOut[one.ID]; why != "" {
				fmt.Fprintf(out, "%s is left out: %s\n", one.ID, why)
				continue
			}
			found, look, err := t.trace(one, tests)
			if err != nil {
				return err
			}
			if len(found.Need) < fewestPlaces {
				fmt.Fprintf(out, "%s is left out: %d places outside tests\n", one.ID, len(found.Need))
				continue
			}
			for _, line := range look {
				fmt.Fprintf(out, "%s: look at %s\n", one.ID, line)
			}
			count++
			if err := write(filepath.Join(into, strings.ReplaceAll(one.ID, "_", "-"), "check"), found); err != nil {
				return err
			}
		}
	}
	fmt.Fprintf(out, "%d jobs\n", count)
	return nil
}

func paths(ctx context.Context, folder, into, cache string, skip int, names []string) error {
	plan, err := questions.Read(folder)
	if err != nil {
		return err
	}
	for _, r := range plan.Repositories {
		if !slices.Contains(names, r.Name) {
			continue
		}
		found, err := questions.CallPath(ctx, plan, r, cache, skip, os.Stderr)
		if err != nil {
			return fmt.Errorf("%s: %w", r.Name, err)
		}
		job := strings.ReplaceAll(r.Name, "_", "-") + "-path"
		if skip > 0 {
			job += fmt.Sprintf("-%d", skip+1)
		}
		if err := write(filepath.Join(into, job, "check"), *found); err != nil {
			return err
		}
	}
	return nil
}

func write(folder string, one questions.Trace) error {
	raw, err := json.MarshalIndent(one, "", "  ")
	if err != nil {
		return err
	}
	return errors.Join(os.MkdirAll(folder, 0o755), os.WriteFile(filepath.Join(folder, "facts.json"), append(raw, '\n'), 0o644))
}
