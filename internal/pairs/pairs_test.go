package pairs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var some = Test{
	Plain: "plain", Short: "short", Kinds: []string{"lists", "logs"}, MostLost: 2, LeastArrived: 31,
	Kind: func(output string) string { return output },
}

func jobsOf34(change func(job int, a, b *Side)) (map[string]map[string]Side, []string) {
	sides, jobs := map[string]map[string]Side{"plain": {}, "short": {}}, []string{}
	for n := range 34 {
		about := [3]string{"words", "words", "number"}
		a := Side{Answers: [3]string{Right, Right, Right}, About: about, Text: "a long text"}
		b := Side{Answers: [3]string{Right, Right, Right}, About: about, Text: "short"}
		change(n, &a, &b)
		job := fmt.Sprintf("job-%d", n)
		jobs = append(jobs, job)
		sides["plain"][job+"\tlists"], sides["short"][job+"\tlists"] = a, b
	}
	return sides, jobs
}

func TestTheLimitsDecide(t *testing.T) {
	for _, one := range []struct {
		about  string
		change func(job int, a, b *Side)
		lost   int
		passes bool
	}{
		{"all right", func(int, *Side, *Side) {}, 0, true},
		{"two lost", func(n int, _, b *Side) {
			if n < 2 {
				b.Answers[1] = Wrong
			}
		}, 2, true},
		{"three lost", func(n int, _, b *Side) {
			if n < 3 {
				b.Answers[1] = Wrong
			}
		}, 3, false},
		{"three lost, and wins do not make up for them", func(n int, a, b *Side) {
			if n < 3 {
				b.Answers[1] = Wrong
			} else {
				a.Answers[2] = Wrong
			}
		}, 3, false},
		{"wrong on both sides", func(n int, a, b *Side) {
			if n < 9 {
				a.Answers[0], b.Answers[0] = Wrong, Wrong
			}
		}, 0, true},
		{"readers are divided about three short answers", func(n int, _, b *Side) {
			if n < 3 {
				b.Answers[0] = Divided
			}
		}, 3, false},
		{"readers are divided about three plain answers, and the short ones are wrong", func(n int, a, b *Side) {
			if n < 3 {
				a.Answers[0], b.Answers[0] = Divided, Wrong
			}
		}, 3, false},
		{"the short form came in 31 sessions", func(n int, a, b *Side) {
			if n < 3 {
				b.Text = a.Text
			}
		}, 0, true},
		{"the short form came in 30 sessions", func(n int, a, b *Side) {
			if n < 4 {
				b.Text = a.Text
			}
		}, 0, false},
		{"the command did not run in four sessions", func(n int, _, b *Side) {
			if n < 4 {
				b.Text = ""
			}
		}, 0, false},
		{"one session changed a file", func(n int, _, b *Side) { b.Changed = n == 7 }, 0, false},
	} {
		sides, jobs := jobsOf34(one.change)
		row := some.Count(sides, jobs)[0]
		if row.Lost != one.lost || some.Passes(row) != one.passes || row.Pairs != 102 || row.PairsAbout["words"] != 68 {
			t.Errorf("%s: %+v, passes %t", one.about, row, some.Passes(row))
		}
	}
}

func TestTheTableSaysWhatWasLostAndAboutWhat(t *testing.T) {
	sides, jobs := jobsOf34(func(n int, _, b *Side) {
		if n < 3 {
			b.Answers[2] = Wrong
		}
	})
	var out strings.Builder
	some.show(&out, some.Count(sides, jobs), map[string]float64{"plain": 3.4, "short": 1.7}, len(jobs))
	for _, want := range []string{
		"| lists | 102 of 102 | 99 of 102 | 3 | 0 | 34 of 34 | 0 | 170 for 374 | stays off |",
		"- lists, number: 3 of 34", "- lists, words: 0 of 68", "$0.100 from the plain output, $0.050 with the short forms",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no line %q in %s", want, out.String())
		}
	}
}

func TestAnotherOrderOfTheLinesIsNoShortForm(t *testing.T) {
	for _, one := range []struct {
		before, after string
		want          bool
	}{
		{"a/x\na/y\n", "a/: x y", true},
		{"a\nb", "b\na\n", false},
		{"a", "longer", false},
		{"a", "", false},
		{"", "a", false},
	} {
		if got := Arrived(one.before, one.after); got != one.want {
			t.Errorf("%q and then %q: %t", one.before, one.after, got)
		}
	}
}

func TestAReadingHasTwoWordsAndTwoReadersCanDisagree(t *testing.T) {
	name := filepath.Join(t.TempDir(), readFile)
	if have, err := readings(name); err != nil || len(have) != 0 {
		t.Errorf("a file that is not there gives %v, %v", have, err)
	}
	for text, want := range map[string]string{"id right right\n": Right, "id wrong wrong\n": Wrong, "id right wrong\n": Divided, "id right\n": "", "id right maybe\n": ""} {
		if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if have, err := readings(name); have["id"] != want || (err != nil) != (want == "") {
			t.Errorf("%q gives %v, %v", text, have, err)
		}
	}
}

func TestTheTextOfACommandIsTheFirstOneThatItGave(t *testing.T) {
	stream := `{"message":{"content":[{"type":"tool_use","id":"1","input":{"command":" ls "}}]}}
no JSON
{"message":{"content":[{"type":"tool_result","tool_use_id":"1","content":[{"type":"text","text":"a"},{"type":"text","text":"b"}]}]}}
{"message":{"content":[{"type":"tool_use","id":"2","input":{"command":"ls"}}]}}
{"message":{"content":[{"type":"tool_result","tool_use_id":"2","content":"later"}]}}
`
	if got, err := follow(strings.NewReader(stream)); err != nil || got["ls"] != "ab" {
		t.Errorf("%v, %v", got, err)
	}
}
