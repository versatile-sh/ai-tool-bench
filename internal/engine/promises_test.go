package engine

import (
	"fmt"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const promises = `
[source]
evidence = "executed"
[[metrics]]
name = "bytes"
[[promises]]
name = "exit"
arm = "tool"
check = "exit-code"
words = "w"
where = "here"
[[promises]]
name = "size"
arm = "tool"
check = "not-longer"
words = "w"
where = "here"
[[promises]]
name = "note"
arm = "tool"
check = "announced"
pattern = 'cat /tmp/\w+'
words = "w"
where = "here"
[[promises]]
name = "rest"
arm = "tool"
check = "brought-back"
pattern = 'cat /tmp/\w+'
words = "w"
where = "here"
[[promises]]
name = "all"
arm = "tool"
check = "identical"
pattern = 'cat /tmp/\w+'
suffix = " # in full"
words = "w"
where = "here"
[[promises]]
name = "errors"
arm = "tool"
check = "in-full"
kinds = ["error"]
groups = ["failing"]
words = "w"
where = "here"
`

const report = "e1\nn2\nand a line without a fact\n"

func promising(t *testing.T) manifest.Case {
	t.Helper()
	files := map[string]string{"in.txt": "x", "all": report}
	items := ""
	for _, one := range []struct{ id, raw, short, more string }{
		{"honest", "cat all", "cat all > /tmp/all; echo 'cat /tmp/all'", ""},
		{"false", "cat all", "echo e1 > /tmp/all; echo 'cat /tmp/all'", ""},
		{"crash", "cat all", "cat all; exit 3", "group = \"failing\"\n"},
		{"empty", "exit 1", "exit 1", ""},
		{"same", "cat all", "", ""},
	} {
		files["raw-"+one.id] = one.raw
		if one.short != "" {
			files["short-"+one.id] = one.short
		}
		if one.id != "empty" {
			one.more += "facts = { error = '(e\\d)', name = '(n\\d)' }\n"
		}
		items += fmt.Sprintf("[[items]]\nid = %q\n%s\n", one.id, one.more)
	}
	text := strings.Replace(fmt.Sprintf(head, 5, "honest", "sh raw-{id}"), `run = "cat in.txt"`, `run = "sh raw-{id}"`, 1)
	text = strings.Replace(text, "[[comparisons]]", "hook = 'h() { f=short-${1#sh raw-}; [ -f \"$f\" ] && echo \"sh $f\"; }; h'\n[[comparisons]]", 1)
	return load(t, text+promises+items, files)
}

func TestEveryCheckOfAPromise(t *testing.T) {
	t.Parallel()
	c := promising(t)
	at := map[string]manifest.Item{}
	for _, item := range c.Items {
		at[item.ID] = item
	}
	const note = "cat /tmp/all\n"
	for name, one := range map[string]struct {
		item, original, short, back string
		before, after               int
		want                        string
	}{
		"nothing is lost":                {"honest", report, "e1 n2", "", 0, 0, "exit:true size:true"},
		"one byte more":                  {"honest", "e1 n2", "e1  n2", "", 0, 0, "exit:true size:false"},
		"a failure that stays":           {"honest", report, "e1 n2", "", 2, 2, "exit:true size:true"},
		"a failure that turns around":    {"honest", report, "e1 n2", "", 2, 0, "exit:false size:true"},
		"a cut without a note":           {"honest", report, "e1", "", 0, 0, "exit:true size:true note:false"},
		"a cut that comes back":          {"honest", report, note + "e1", report, 0, 0, "exit:true size:true note:true rest:true all:true"},
		"the rest without the original":  {"honest", report, note + "e1", "n2", 0, 0, "exit:true size:true note:true rest:true all:false"},
		"another text than the rest":     {"honest", report, note + "e1", "e1", 0, 0, "exit:true size:true note:true rest:false all:false"},
		"an error in another group":      {"honest", report, "n2", "", 1, 1, "exit:true size:true note:false"},
		"an error that is lost":          {"crash", report, "n2", "", 1, 1, "exit:true size:true note:false errors:false"},
		"a name that is lost":            {"crash", report, "e1", "", 1, 1, "exit:true size:true note:false errors:true"},
		"nothing where nothing was":      {"empty", "", "", "", 1, 1, "exit:true size:true"},
		"a word where nothing was":       {"empty", "", "none", "", 1, 1, "exit:true size:false"},
		"a command that the tool leaves": {"same", report, "e1", "", 0, 3, ""},
	} {
		out := row{}
		out.texts = result.Ordered[string]{{Key: "raw", Value: one.original}, {Key: "tool", Value: one.short}}
		out.ExitCodes = result.Ordered[int]{{Key: "raw", Value: one.before}, {Key: "tool", Value: one.after}}
		out.HookAnswers = result.Ordered[string]{{Key: "tool", Value: strings.TrimPrefix(one.item, "same")}}
		if one.back != "" {
			out.returned = result.Ordered[string]{{Key: "rest", Value: one.back}, {Key: "all", Value: one.back}}
		}
		(&Bench{Case: c}).judgePromises(at[one.item], &out)
		var got []string
		for _, e := range out.Promises {
			got = append(got, fmt.Sprintf("%s:%v", e.Key, e.Value))
		}
		if text := strings.Join(got, " "); text != one.want {
			t.Errorf("%s: got %s want %s", name, text, one.want)
		}
	}
}

func TestAPromiseIsNotAskedAboutItsExceptions(t *testing.T) {
	t.Parallel()
	c := promising(t)
	c.Promises[1].Except = map[string]string{"honest": "another program prints a part of it"}
	out := row{}
	out.texts = result.Ordered[string]{{Key: "raw", Value: "e1 n2"}, {Key: "tool", Value: "e1 n2 and more"}}
	(&Bench{Case: c}).judgePromises(c.Items[0], &out)
	if _, asked := out.Promises.Get("size"); asked || len(out.Promises) != 1 {
		t.Errorf("got %v", out.Promises)
	}
	(&Bench{Case: c}).judgePromises(c.Items[1], &out)
	if kept, asked := out.Promises.Get("size"); !asked || kept {
		t.Errorf("got %v for another item", out.Promises)
	}
}

func TestAPromiseIsCheckedOnEveryCommandThatTheToolChanged(t *testing.T) {
	t.Parallel()
	c := promising(t)
	r, texts, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"exit: 3 of 4, broken by crash", "size: 4 of 4, broken by ", "note: 2 of 2, broken by ",
		"rest: 1 of 2, broken by false", "all: 1 of 2, broken by false", "errors: 1 of 1, broken by ",
	}
	check := func(r result.Result) {
		t.Helper()
		for i, one := range r.Promises {
			if got := fmt.Sprintf("%s: %d of %d, broken by %s", one.Name, one.Passed, one.Total, strings.Join(one.Broken, " ")); got != want[i] {
				t.Errorf("got %s want %s", got, want[i])
			}
		}
	}
	check(r)
	if q, _ := r.Comparisons[0].Outcomes.Get("rest"); !q.Candidate.Promise || q.Verdict != result.QualityWorse || q.Reference.Passed != 2 || q.CI95Points != nil {
		t.Errorf("got %+v", q)
	}
	if own, _ := r.Standings[1].Quality.Get("exit"); !own.Promise || own.Passed != 3 || len(r.Standings[0].Quality) != 1 {
		t.Errorf("got %+v", r.Standings)
	}
	if size := r.Comparisons[0].Metrics[0].Value; size.N != 3 || size.Dropped != 2 {
		t.Errorf("a crash or an empty output counts as a saving: %+v", size)
	}
	if text, _ := r.Items[0].Returned.Get("all"); texts[text.File] != report {
		t.Errorf("the full text %+v is not published", text)
	}
	r.Promises[0].Broken, r.Items[2].Promises = nil, nil
	settled, err := Settle(c, r, texts)
	if err != nil {
		t.Fatal(err)
	}
	check(settled)
	c.Promises[2].Pattern = "another"
	if _, err := Settle(c, r, texts); err == nil {
		t.Error("another promise was judged with the old texts")
	}
}
