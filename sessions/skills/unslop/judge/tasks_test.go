package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/sessions/skills/unslop/judge/prose"
)

type task struct {
	id, dir string
	texts   []Text
	before  map[string]string
}

func tasks(t *testing.T) []task {
	t.Helper()
	files, err := filepath.Glob("../tasks/*/check/facts.toml")
	if err != nil || len(files) == 0 {
		t.Fatal("there are no tasks", err)
	}
	out := []task{}
	for _, file := range files {
		texts, err := load(file)
		if err != nil {
			t.Fatal(file, err)
		}
		dir := filepath.Dir(filepath.Dir(file))
		out = append(out, task{filepath.Base(dir), dir, texts, newFiles(t, filepath.Join(dir, "start.patch"))})
	}
	return out
}

func newFiles(t *testing.T, patch string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(patch)
	if err != nil {
		t.Fatal(err)
	}
	out, name := map[string]string{}, ""
	for line := range strings.Lines(string(raw)) {
		if file, ok := strings.CutPrefix(line, "+++ b/"); ok {
			name = strings.TrimSpace(file)
		} else if added, ok := strings.CutPrefix(line, "+"); ok {
			out[name] += added
		}
	}
	return out
}

func (k task) answer(t *testing.T, name string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for file, old := range k.before {
		raw, err := os.ReadFile(filepath.Join(k.dir, "answers", name, file))
		if errors.Is(err, fs.ErrNotExist) {
			out[file] = old
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		out[file] = string(raw)
	}
	return out
}

func TestEveryAnswerGetsWhatItDeserves(t *testing.T) {
	for _, k := range tasks(t) {
		answers, err := os.ReadDir(filepath.Join(k.dir, "answers"))
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range answers {
			t.Run(k.id+"/"+a.Name(), func(t *testing.T) {
				s, err := grade(k.texts, k.before, k.answer(t, a.Name()))
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("%v\n%s", s.result(), strings.Join(s.notes, "\n"))
				right := s.cut == s.marks && s.kept == s.facts && s.added == 0 && s.marks > 0
				wrong := 2*s.cut < s.marks || 2*s.kept < s.facts+s.added
				if strings.HasPrefix(a.Name(), "right") && !right || strings.HasPrefix(a.Name(), "wrong") && !wrong {
					t.Errorf("got %v", s.result())
				}
			})
		}
	}
}

func TestTheTableOfTheReadmeHasTheNumbersOfTheJobs(t *testing.T) {
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	all := tasks(t)
	if rows := strings.Count(string(readme), "\n| `"); rows != len(all) {
		t.Errorf("the table has %d rows, and there are %d jobs", rows, len(all))
	}
	for _, k := range all {
		s, err := grade(k.texts, k.before, k.before)
		if err != nil {
			t.Fatal(k.id, err)
		}
		words := 0
		for _, one := range k.texts {
			words += len(strings.Fields(document(t, one.File, k.before[one.File]).raw))
		}
		_, row, _ := strings.Cut(string(readme), "\n| `"+k.id+"` | ")
		row, _, _ = strings.Cut(row, "\n")
		_, row, _ = strings.Cut(row, " | ")
		if want := fmt.Sprintf("%d | %s | %d | %d |", len(k.texts), grouped(words), s.facts, s.marks); row != want {
			t.Errorf("%s: the table has %q, and the job has %q", k.id, row, want)
		}
	}
}

func grouped(n int) string {
	if n < 1000 {
		return strconv.Itoa(n)
	}
	return fmt.Sprintf("%d,%03d", n/1000, n%1000)
}

func TestTheReadersDecideHowOftenTheProgramWasWrong(t *testing.T) {
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	declared, err := os.ReadFile("../case.toml")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../readings/first.tsv")
	if err != nil {
		t.Fatal(err)
	}
	facts := map[string]int{}
	for _, k := range tasks(t) {
		for _, one := range k.texts {
			checks, err := one.checks(document(t, one.File, k.before[one.File]))
			if err != nil {
				t.Fatal(k.id, err)
			}
			for _, c := range checks {
				if c.name != "the code" {
					facts[k.id]++
				}
			}
		}
	}
	jobs, count := map[string]string{}, map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		cell := strings.Split(line, "\t")
		job, text, number, program, readers := cell[0], cell[1], cell[2], cell[4], cell[5]
		jobs[text] = job
		if number == "new" {
			count[readers]++
			continue
		}
		count[program]++
		if (program == "kept") != (readers == "still") {
			count[program+" and wrong"]++
		}
	}
	all := 0
	for _, job := range jobs {
		all += facts[job]
	}
	lost, kept := count["lost"], count["kept"]
	for _, want := range []string{
		fmt.Sprintf("| the fact is lost | %d | %d | %d |", lost, lost, count["lost and wrong"]),
		fmt.Sprintf("| the fact is kept | %s | %d | %d |", grouped(all-lost), kept, count["kept and wrong"]),
		fmt.Sprintf("is in %d of the %d texts", count["yes"], len(jobs)),
		fmt.Sprintf("About %d more they did not agree", count["differ"]),
	} {
		if !strings.Contains(string(readme), want) {
			t.Errorf("the page does not say %q", want)
		}
	}
	for _, want := range []string{
		fmt.Sprintf("read %d of the %s facts in the %d texts of the first part", lost+kept, grouped(all), len(jobs)),
		fmt.Sprintf("wrong about %d of the %d that it had called lost", count["lost and wrong"], lost),
		fmt.Sprintf("none of the %d others that they read, of %s;", kept, grouped(all-lost)),
		fmt.Sprintf("In %d of the %d texts both found something new", count["yes"], len(jobs)),
	} {
		if !strings.Contains(string(declared), want) {
			t.Errorf("the case does not say %q", want)
		}
	}
}

func TestEveryNumberAndNameOfATextBelongsToAFact(t *testing.T) {
	for _, k := range tasks(t) {
		for _, one := range k.texts {
			p := document(t, one.File, k.before[one.File])
			known, words := covered(t, one, p), []string{}
			for i, w := range p.words {
				words = append(words, w.Lower)
				if (w.Value != nil && w.Lower != "one" || w.Name) && !w.Quiet && !known[i] {
					t.Errorf("%s/%s: no fact holds the end of %q", k.id, one.File, strings.Join(words[max(0, i-5):], " "))
				}
			}
		}
	}
}

func TestEverySmallEditThatTakesAFactAwayIsSeen(t *testing.T) {
	for _, k := range tasks(t) {
		var edits struct {
			Changes [][]string `toml:"changes"`
		}
		if _, err := toml.DecodeFile(filepath.Join(k.dir, "check", "changes.toml"), &edits); err != nil {
			t.Fatal(k.id, err)
		}
		for _, c := range edits.Changes {
			now := k.answer(t, "right")
			if len(c) != 3 || strings.Count(now[c[0]], c[1]) != 1 {
				t.Errorf("%s: the right answer does not hold this once: %q", k.id, c)
				continue
			}
			now[c[0]] = strings.Replace(now[c[0]], c[1], c[2], 1)
			changed := slices.DeleteFunc(slices.Clone(k.texts), func(one Text) bool { return one.File != c[0] })
			s, err := grade(changed, k.before, now)
			if err != nil {
				t.Fatal(err)
			}
			lost := slices.DeleteFunc(s.notes, func(note string) bool { return !strings.HasPrefix(note, "LOST") })
			t.Logf("%s: %q became %q: %q", k.id, c[1], c[2], lost)
			if len(lost) == 0 {
				t.Errorf("%s: nobody sees that %q became %q", k.id, c[1], c[2])
			}
		}
	}
}

func TestANumberIsNotFoundInAnotherPlaceOfTheText(t *testing.T) {
	for _, k := range tasks(t) {
		for _, one := range k.texts {
			p := document(t, one.File, k.before[one.File])
			for _, f := range one.Facts {
				kept, err := f.kept()
				if err != nil {
					t.Fatal(err)
				}
				for _, part := range f.Needs {
					if now, ok := without(t, p, part); ok && kept(now) {
						t.Errorf("%s/%s: %q is still there without %q", k.id, one.File, f.Name, firstWay(part))
					}
				}
			}
			for _, table := range one.Rows {
				rows, err := table.checks()
				if err != nil {
					t.Fatal(err)
				}
				for i, value := range table.Values {
					if now, ok := without(t, p, value); ok && rows[i].kept(now) {
						t.Errorf("%s/%s: %q is still there without %q", k.id, one.File, rows[i].name, firstWay(value))
					}
				}
			}
		}
	}
}

func without(t *testing.T, p page, needs string) (page, bool) {
	t.Helper()
	pattern, err := prose.Compile(firstWay(needs))
	if err != nil {
		t.Fatal(err)
	}
	words := slices.Clone(p.words)
	for _, s := range pattern.Find(p.words) {
		for i := s.From; i < s.To; i++ {
			words[i] = prose.Word{Lower: "gone", Forms: []string{"gone"}}
		}
	}
	return page{raw: p.raw, words: words, code: p.code}, strings.ContainsAny(firstWay(needs), "0123456789")
}

func covered(t *testing.T, one Text, p page) map[int]bool {
	t.Helper()
	out := map[int]bool{}
	parts, quotes := slices.Clone(one.Loose), []string{}
	for _, first := range one.Fine {
		quotes = append(quotes, paragraph(p.raw, first))
	}
	for _, f := range one.Facts {
		parts, quotes = append(parts, f.Needs...), append(quotes, f.Quote, f.Exact)
	}
	for _, table := range one.Rows {
		parts = append(append(parts, table.Keys...), table.Values...)
	}
	for _, quote := range quotes {
		for _, at := range prose.Verbatim(p.words, prose.Read(quote), 0) {
			for _, i := range at {
				out[i] = true
			}
		}
	}
	for _, part := range parts {
		pattern, err := prose.Compile(part)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range pattern.Find(p.words) {
			for i := s.From; i < s.To; i++ {
				out[i] = true
			}
		}
	}
	return out
}
