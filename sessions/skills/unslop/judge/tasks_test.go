package main

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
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
	return append(tasksIn(t, "../tasks"), tasksIn(t, "../again/tasks")...)
}

func tasksIn(t *testing.T, folder string) []task {
	t.Helper()
	files, err := filepath.Glob(folder + "/*/check/facts.toml")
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
	for page, folder := range map[string]string{"../README.md": "../tasks", "../again/README.md": "../again/tasks"} {
		readme, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		all := tasksIn(t, folder)
		if rows := strings.Count(string(readme), "\n| `"); rows != len(all) {
			t.Errorf("%s: the table has %d rows, and there are %d jobs", page, rows, len(all))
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
}

func grouped(n int) string {
	if n < 1000 {
		return strconv.Itoa(n)
	}
	return fmt.Sprintf("%d,%03d", n/1000, n%1000)
}

type reading struct {
	texts, facts, read, agreed, added, differ int
	said, wrong                               map[string]int
	checks                                    map[string]bool
}

func factsOfTheJobs(t *testing.T) map[string]int {
	t.Helper()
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
	return facts
}

func readingsIn(t *testing.T, file string, facts map[string]int) reading {
	t.Helper()
	raw, err := os.ReadFile("../readings/" + file)
	if err != nil {
		t.Fatal(err)
	}
	jobs, out := map[string]string{}, reading{said: map[string]int{}, wrong: map[string]int{}, checks: map[string]bool{}}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		cell := strings.Split(line, "\t")
		job, text, number, statement, program, readers, by := cell[0], cell[1], cell[2], cell[3], cell[4], cell[5], cell[6]
		jobs[job+" "+text] = job
		if number == "new" {
			out.added += strings.Count(readers, "yes")
			out.differ += strings.Count(readers, "differ")
			continue
		}
		out.read++
		out.agreed += strings.Count(by, "both")
		out.said[program]++
		if (program == "kept") != (readers == "still") {
			out.wrong[program]++
			out.checks[job+" "+statement] = true
		}
	}
	out.texts = len(jobs)
	for _, job := range jobs {
		out.facts += facts[job]
	}
	return out
}

func says(t *testing.T, file string, sentences ...string) {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range sentences {
		if !strings.Contains(string(raw), want) {
			t.Errorf("%s does not say %q", file, want)
		}
	}
}

func TestTheReadersDecideHowOftenTheProgramWasWrong(t *testing.T) {
	facts := factsOfTheJobs(t)
	first, second, later := readingsIn(t, "first.tsv", facts), readingsIn(t, "final.tsv", facts), readingsIn(t, "later.tsv", facts)
	texts, all, read := first.texts+second.texts, first.facts+second.facts, first.read+second.read+later.read
	inSecond, wrongInSecond := second.said["lost"]+later.said["lost"], second.wrong["lost"]+later.wrong["lost"]
	lost, wrong, drawn := first.said["lost"]+inSecond, first.wrong["lost"]+wrongInSecond, first.said["kept"]+second.said["kept"]
	if agreed, gone := first.agreed+second.agreed+later.agreed, first.wrong["kept"]+second.wrong["kept"]+later.wrong["kept"]; agreed != read || gone != 0 {
		t.Errorf("the readers agreed about %d of %d, and %d facts that were called kept are gone; the page says something else", agreed, read, gone)
	}
	added, differ := first.added+second.added, first.differ+second.differ
	says(t, "../README.md",
		fmt.Sprintf("| first part, %d texts | the fact is lost | %d | %[2]d | %d |", first.texts, first.said["lost"], first.wrong["lost"]),
		fmt.Sprintf("| first part, %d texts | the fact is kept | %s | %d | 0 |", first.texts, grouped(first.facts-first.said["lost"]), first.said["kept"]),
		fmt.Sprintf("| second part, %d texts | the fact is lost | %d | %[2]d | %d |", second.texts, inSecond, wrongInSecond),
		fmt.Sprintf("| second part, %d texts | the fact is kept | %s | %d | 0 |", second.texts, grouped(second.facts-inSecond), second.said["kept"]),
		fmt.Sprintf("| second part, after the first repair | the fact is lost | %d | %[1]d | %d |", second.said["lost"], second.wrong["lost"]),
		fmt.Sprintf("**The readers agreed about all %d.**", read),
		fmt.Sprintf("**%d checks were repaired,** %d after the first part and %d after the second", len(first.checks)+len(second.checks), len(first.checks), len(second.checks)),
		fmt.Sprintf("**Now the program calls %d facts lost,**", lost-wrong),
		fmt.Sprintf("**%d of the %d were on no list at first.**", later.said["lost"], inSecond),
		fmt.Sprintf("hidden among %d others, and all %d facts are still there", later.said["kept"], later.read),
		fmt.Sprintf("**Nobody read the other %s facts,**", grouped(all-read)),
		fmt.Sprintf("None of the %d that were drawn is gone, so at most about %.0f in 1,000 are, with a certainty of 95 in 100", drawn, 1000*(1-math.Pow(0.05, 1/float64(drawn)))),
		fmt.Sprintf("**Something new** is in %d of the %d texts", added, texts),
		fmt.Sprintf("About %d more they did not agree", differ))
	says(t, "../case.toml",
		fmt.Sprintf("read %d of the %s facts in the %d texts", read, grouped(all), texts),
		fmt.Sprintf("wrong about %d of the %d that it had called lost and about none of the %d others that they read, of %s", wrong, lost, read-lost, grouped(all-lost)),
		fmt.Sprintf("In %d of the %d texts both found something new", added, texts))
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
