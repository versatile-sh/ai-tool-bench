// Command evals measures how requests are written and how well the checks of this project judge.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/wording"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("use: evals check <plan.toml or folder of jobs>..., evals sheet, evals agree, evals outside <folder of a set>..., evals read, evals join, evals naming, evals thirds, evals draws, evals places <plan.toml>, evals commands, evals ways <main result> <result of another way>..., or evals people|sizes|marks|words|openings -sample <file.jsonl>")
	}
	switch args[0] {
	case "check":
		return check(args[1:])
	case "sheet":
		return sheet(args[1:])
	case "agree":
		return agree(args[1:])
	case "outside":
		return outsiders(args[1:])
	case "read":
		return reading(args[1:])
	case "join":
		return join(args[1:])
	case "naming":
		return naming(args[1:])
	case "thirds":
		return thirds(args[1:])
	case "draws":
		return draws(args[1:])
	case "places":
		return places(args[1:])
	case "commands":
		return commands(args[1:])
	case "ways":
		return ways(args[1:], os.Stdout)
	}
	set := flag.NewFlagSet(args[0], flag.ContinueOnError)
	sample := set.String("sample", "", "a file with one request on each line, as {\"text\": ...}; without it the pinned files of AgentLogs are read")
	least := set.Int("least", 20, "how many requests must have a word")
	slips := set.Bool("slips", false, "list the words that count as typing errors")
	if err := set.Parse(args[1:]); err != nil {
		return err
	}
	raw, typed, err := requests(*sample)
	if err != nil {
		return err
	}
	texts := english(raw)
	switch {
	case args[0] == "words":
		words(texts, *least)
	case *slips:
		listSlips(texts)
	case args[0] == "marks":
		for _, t := range texts {
			has := []string{}
			for _, m := range wording.Marks {
				if m.Has(t) {
					has = append(has, m.ID)
				}
			}
			fmt.Printf("%s %d [%s] %q\n", t.Size(), len(t.Words), strings.Join(has, " "), t.Raw[:min(len(t.Raw), 420)])
		}
	case args[0] == "sizes":
		group := map[wording.Size][]wording.Text{}
		for _, t := range texts {
			group[t.Size()] = append(group[t.Size()], t)
		}
		for _, size := range []wording.Size{wording.Short, wording.Middle, wording.Detailed} {
			s := wording.Measure(group[size])
			if s.Requests == 0 {
				continue
			}
			fmt.Println(size, s.Requests, s.Words[10], s.Words[50], s.Words[90])
			for _, m := range wording.Marks {
				fmt.Printf("  %-9s %.1f\n", m.ID, 100*s.Shares[m.ID])
			}
		}
	case args[0] == "openings":
		count := map[string]int{}
		for _, t := range texts {
			count[strings.ToLower(t.Words[0])]++
		}
		for w, n := range count {
			if n >= *least {
				fmt.Println(n, w)
			}
		}
	case args[0] == "people":
		s := wording.Describe(texts)
		if s.Typed = typed; typed > 0 {
			s.People = len(raw)
		}
		out := json.NewEncoder(os.Stdout)
		out.SetIndent("", " ")
		return out.Encode(s)
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
	return nil
}

func check(args []string) error {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	wordings := flags.Int("wordings", 0, "how many requests each job needs, instead of one for each run of the plan or five for a folder")
	if err := flags.Parse(args); err != nil {
		return err
	}
	sets := []wording.Set{}
	for _, name := range flags.Args() {
		if filepath.Ext(name) == ".toml" {
			more, err := wording.Sets(name)
			if err != nil {
				return err
			}
			sets = append(sets, more...)
			continue
		}
		jobs, err := wording.Load(name)
		if err != nil {
			return err
		}
		sets = append(sets, wording.Set{Name: name, Jobs: jobs, Wordings: wording.Fewest})
	}
	var problem error
	found := 0
	for _, set := range sets {
		if len(set.Jobs) == 0 {
			continue
		}
		found++
		bad, notes := wording.Check(set.Jobs, cmp.Or(*wordings, set.Wordings))
		for _, note := range notes {
			fmt.Printf("%s: note: %s\n", set.Name, note)
		}
		if err := wording.Problem(bad); err != nil {
			problem = errors.Join(problem, fmt.Errorf("%s:\n%w", set.Name, err))
			continue
		}
		fmt.Printf("%s: %d jobs, and their requests are as varied as those of real people\n", set.Name, len(set.Jobs))
	}
	if found == 0 {
		return errors.New("no requests.toml found")
	}
	return problem
}

func words(texts []wording.Text, least int) {
	count := map[string]int{}
	for _, t := range texts {
		mine := map[string]bool{}
		for _, w := range t.Words {
			if strings.IndexFunc(w, func(r rune) bool { return r < 'a' || r > 'z' }) < 0 && len(w) > 2 {
				mine[w] = true
			}
		}
		for w := range mine {
			count[w]++
		}
	}
	out := []string{}
	for w, n := range count {
		if n >= least {
			out = append(out, w)
		}
	}
	slices.Sort(out)
	fmt.Println(strings.Join(out, "\n"))
}

func listSlips(texts []wording.Text) {
	count := map[string]int{}
	for _, t := range texts {
		for _, w := range wording.Slips(t) {
			count[w]++
		}
	}
	for w, n := range count {
		fmt.Println(n, w)
	}
}
