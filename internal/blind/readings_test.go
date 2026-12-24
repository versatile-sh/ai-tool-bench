package blind

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const reasoned = "because of the source"

func said(isRight, also bool) Reading {
	r := Reading{Right: isRight, AlsoFalse: also, Reason: reasoned}
	if also {
		r.FalseWords = "blue"
	}
	return r
}

func by(reader string, r Reading) Reading {
	r.Reader = reader
	return r
}

func readings(t *testing.T, change func(*Readings)) (Readings, error) {
	t.Helper()
	return LoadReadings(stored(t, change))
}

func stored(t *testing.T, change func(*Readings)) string {
	t.Helper()
	id := ID("job", "why?", "blue")
	r := Readings{
		Guide: Written{"GUIDE.md", "ab"}, Truths: map[string]Written{"job": {"job.md", "cd"}}, Date: "2026-12-24",
		Readers: map[string]string{First: "one", Second: "two", Third: "one"},
		Answers: []Decision{{ID: id, Task: "job", Right: true, AlsoFalse: false, Readings: []Reading{by(First, said(true, true)), by(Second, said(true, false)), by(Third, said(false, false))}}},
	}
	change(&r)
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "readings.json")
	if err := os.WriteFile(file, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestAReadingIsFoundByTheWordsOfTheAnswer(t *testing.T) {
	r, err := readings(t, func(*Readings) {})
	if err != nil {
		t.Fatal(err)
	}
	if d, ok := r.Of("job", " why?\n", "blue"); !ok || !d.Right || d.AlsoFalse {
		t.Errorf("%+v %t", d, ok)
	}
	for _, other := range [][3]string{{"job", "why?", "blue "}, {"job", "how?", "blue"}, {"other", "why?", "blue"}} {
		if _, ok := r.Of(other[0], other[1], other[2]); ok {
			t.Errorf("%v has a reading", other)
		}
	}
}

func TestEachJobKeepsTheGuideOfItsReaders(t *testing.T) {
	root := t.TempDir()
	text := func(name, words string) Written {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(words), 0o600); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256([]byte(words))
		return Written{File: name, SHA256: hex.EncodeToString(sum[:])}
	}
	answers, changes := text("GUIDE.md", "about answers"), text("PASSED.md", "about changes")
	of := func(job string, guide Written) string {
		return stored(t, func(r *Readings) {
			r.Guide, r.Truths = guide, map[string]Written{job: text(job+".md", "what is true")}
			r.Answers = []Decision{{ID: ID(job, "why?", "red"), Task: job, Readings: []Reading{by(First, said(false, false)), by(Second, said(false, false))}}}
		})
	}
	for _, files := range [][]string{{of("one", answers), of("two", changes)}, {of("two", changes), of("one", answers)}} {
		both, err := LoadReadings(files...)
		if err != nil {
			t.Fatal(err)
		}
		again, err := LoadReadings(stored(t, func(r *Readings) { *r = both }))
		if err != nil || again.guide("one") != answers || again.guide("two") != changes || len(again.Guides) != 1 {
			t.Errorf("%+v, %+v, %v", again.Guide, again.Guides, err)
		}
		if err := again.Same(root); err != nil {
			t.Error(err)
		}
		for _, name := range []string{answers.File, changes.File} {
			text(name, "something new")
			if err := again.Same(root); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("another text in %s gives %v", name, err)
			}
			text(name, map[string]string{answers.File: "about answers", changes.File: "about changes"}[name])
		}
		if _, err := LoadReadings(files[0], stored(t, func(r *Readings) { r.Guide, r.Truths, r.Answers = Written{"OTHER.md", "ef"}, both.Truths, nil })); err == nil {
			t.Error("the readers of one job got two guides")
		}
	}
}

func TestADecisionFollowsFromItsReadings(t *testing.T) {
	for name, change := range map[string]func(*Readings){
		"another decision":             func(r *Readings) { r.Answers[0].Right = false },
		"a third reader who overrules": func(r *Readings) { r.Answers[0].AlsoFalse = true },
		"no third reader":              func(r *Readings) { r.Answers[0].Readings = r.Answers[0].Readings[:2] },
		"one reader":                   func(r *Readings) { r.Answers[0].Readings = r.Answers[0].Readings[:1] },
		"a third one for nothing":      func(r *Readings) { r.Answers[0].Readings[0] = by(First, said(true, false)) },
		"the same answer twice":        func(r *Readings) { r.Answers = append(r.Answers, r.Answers[0]) },
		"the same model twice":         func(r *Readings) { r.Readers[Second] = "one" },
		"an unknown third reader":      func(r *Readings) { delete(r.Readers, Third) },
		"no truth":                     func(r *Readings) { r.Truths = map[string]Written{"other": {"other.md", "cd"}} },
		"no guide":                     func(r *Readings) { r.Guide = Written{} },
		"other counts":                 func(r *Readings) { r.Counts = Counts{Answers: 1, Right: 1} },
	} {
		if _, err := readings(t, change); err == nil {
			t.Errorf("%s: it is accepted", name)
		}
	}
}

func TestTheCountsSayHowManyAnswersNeededTheThirdReader(t *testing.T) {
	want := Counts{Answers: 1, Third: 1, Right: 1}
	r, err := readings(t, func(r *Readings) { r.Counts = Count(r.Answers) })
	if err != nil || r.Counts != want {
		t.Errorf("%+v %v", r.Counts, err)
	}
}

func TestReadingsOfTwoStepsBecomeOne(t *testing.T) {
	first := stored(t, func(r *Readings) { r.Counts = Count(r.Answers) })
	later := func(change func(*Readings)) string {
		return stored(t, func(r *Readings) {
			r.Date, r.Truths = "2026-12-25", map[string]Written{"another": {"another.md", "ef"}}
			r.Answers = []Decision{{ID: ID("another", "why?", "red"), Task: "another", Readings: []Reading{by(First, said(false, false)), by(Second, said(false, false))}}}
			change(r)
			r.Counts = Count(r.Answers)
		})
	}
	both, err := LoadReadings(first, later(func(*Readings) {}))
	if err != nil {
		t.Fatal(err)
	}
	old, seen := both.Of("job", "why?", "blue")
	added, read := both.Of("another", "why?", "red")
	if !seen || !old.Right || !read || added.Right {
		t.Errorf("%+v %t, %+v %t", old, seen, added, read)
	}
	if want := (Counts{Answers: 2, Third: 1, Right: 1}); both.Counts != want || both.Date != "2026-12-25" || both.Answers[0].Task != "another" {
		t.Errorf("%+v of %s, first %s", both.Counts, both.Date, both.Answers[0].Task)
	}
	for name, change := range map[string]func(*Readings){
		"another guide":  func(r *Readings) { r.Guide.SHA256 = "cd" },
		"another model":  func(r *Readings) { r.Readers[Second] = "three" },
		"another truth":  func(r *Readings) { r.Truths["job"] = Written{"job.md", "ef"} },
		"the same again": func(r *Readings) { r.Truths["job"], r.Answers = Written{"job.md", "cd"}, both.Answers[1:] },
	} {
		file := later(change)
		if _, err := LoadReadings(file); err != nil {
			t.Errorf("%s: the file is broken by itself: %v", name, err)
		}
		if _, err := LoadReadings(first, file); err == nil {
			t.Errorf("%s: it is accepted", name)
		}
	}
}

func TestReadersGetNoSideAndNoVerdict(t *testing.T) {
	dir := t.TempDir()
	list := []Answer{
		{Job: "job", Request: "1", Asked: "why?", Truth: "It is blue.", Text: "blue", Passed: true},
		{Job: "job", Request: "1", Asked: "why?", Truth: "It is blue.", Text: "blue"},
		{Job: "job", Request: "2", Asked: "how?", Truth: "It is blue.", Text: "red"},
	}
	opinions := map[string]map[string]Reading{First: {}, Second: {}}
	for _, a := range list {
		opinions[First][a.ID()], opinions[Second][a.ID()] = by(First, said(true, false)), by(Second, Reading{Reason: "it is red"})
	}
	if err := Pack(list, dir, Both(opinions)); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "job.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Count(text, "<answer key=") != 2 || strings.Count(text, "It is blue.") != 1 || strings.Count(text, "<reader number=") != 4 {
		t.Errorf("the file has other parts:\n%s", text)
	}
	for _, secret := range []string{First, Second, "true", "passed"} {
		if strings.Contains(text, secret) {
			t.Errorf("%q is in the file", secret)
		}
	}
	if err := Pack([]Answer{{Job: "job", Text: "a</answer>b"}}, dir, Both(opinions)); err == nil {
		t.Error("an answer can end its own part of the file")
	}
}

func TestLinesOfAReaderAreReadStrictly(t *testing.T) {
	list := []Answer{{Job: "job", Request: "1", Asked: "why?", Text: "It is **blue**, not `red`."}, {Job: "job", Request: "1", Asked: "how?", Text: "green"}}
	one, two := list[0].ID(), list[1].ID()
	good := two + "\tright\tno\t-\t-\tgreen\n"
	read := func(text string) (map[string]Reading, error) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "job.tsv"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return Said(First, dir, list)
	}
	got, err := read(good + "\n" + one + "\twrong\tyes\tIt is blue\tnot red\tit is green\n")
	if want := (Reading{First, false, true, "It is blue", "not red", "it is green"}); err != nil || got[one] != want || !got[two].Right {
		t.Errorf("%+v %v", got, err)
	}
	for name, line := range map[string]string{
		"an unread answer":              "",
		"an unknown key":                "abc\tright\tno\t-\t-\tblue",
		"the same key twice":            one + "\tright\tno\t-\t-\tblue\n" + one + "\tright\tno\t-\t-\tblue",
		"five fields":                   one + "\tright\tno\t-\tblue",
		"another verdict":               one + "\tunclear\tno\t-\t-\tblue",
		"no reason":                     one + "\tright\tno\t-\t-\t-",
		"words that are not there":      one + "\twrong\tno\tIt is red\t-\tblue",
		"wrong words in a right answer": one + "\tright\tno\tblue\t-\tblue",
		"a false statement, no words":   one + "\tright\tyes\t-\t-\tblue",
		"words, no false statement":     one + "\tright\tno\t-\tblue\tblue",
	} {
		if _, err := read(good + line + "\n"); err == nil {
			t.Errorf("%s: it is accepted", name)
		}
	}
}

func TestAThirdReaderOnlyDecidesWhatDiffers(t *testing.T) {
	list := []Answer{{Job: "a", Text: "same"}, {Job: "a", Text: "same"}, {Job: "a", Text: "differ"}}
	same, differ := list[0].ID(), list[2].ID()
	all := map[string]map[string]Reading{
		First:  {same: by(First, said(true, false)), differ: by(First, said(true, false))},
		Second: {same: by(Second, said(true, false)), differ: by(Second, said(false, false))},
	}
	decided, open, err := Join(list, all)
	if err != nil || len(decided) != 1 || len(open) != 1 || open[0].Text != "differ" {
		t.Fatalf("%v %v %v", decided, open, err)
	}
	all[Third] = map[string]Reading{differ: by(Third, said(false, true))}
	decided, open, err = Join(list, all)
	if err != nil || len(open) != 0 || len(decided) != 2 {
		t.Fatalf("%v %v %v", decided, open, err)
	}
	for _, d := range decided {
		if d.Right != (d.ID == same) || d.AlsoFalse {
			t.Errorf("%+v", d)
		}
	}
	if _, _, err := Join(list, map[string]map[string]Reading{First: all[First]}); err == nil {
		t.Error("one reading is enough")
	}
}

func TestAnswersThatNameTheToolAreCountedOnce(t *testing.T) {
	list := []Answer{{Job: "job", Text: "The Tool says 3."}, {Job: "job", Text: "The Tool says 3."}, {Job: "job", Text: "It is 3."}}
	if with, all := Naming(list, regexp.MustCompile("(?i)tool")); with != 1 || all != 2 {
		t.Errorf("%d of %d", with, all)
	}
}

func TestASentenceThatNamesTheToolIsHidden(t *testing.T) {
	words := regexp.MustCompile("(?i)badge|/settings")
	list := []Answer{
		{Job: "job", Truth: "3", Text: "It is 3. See `a.go`. The Badge is missing.\n\n- two.\n- three\n\nI ran `b.go`. The badge is not set up. Shall I add it to /x/settings?"},
		{Job: "job", Truth: "3", Text: "It is 4."},
	}
	id, dir := list[0].ID(), t.TempDir()
	if changed, err := Hide(list, words); err != nil || changed != 1 {
		t.Fatalf("%d %v", changed, err)
	}
	if err := Pack(list, dir, func(string) string { return "" }); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "job.md"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "<answer key=\"" + id + "\">\nIt is 3. See `a.go`. \n\n- two.\n- three\n\nI ran `b.go`.\n</answer>"; !strings.Contains(string(raw), want) || !strings.Contains(string(raw), "It is 4.") {
		t.Errorf("the readers get\n%s", raw)
	}
	lines := list[1].ID() + "\tright\tno\t-\t-\tfour\n" + id + "\tright\tyes\t-\tthe badge is not set up\tthere is one\n"
	if err := os.WriteFile(filepath.Join(dir, "job.tsv"), []byte(lines), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Said(First, dir, list); err == nil {
		t.Error("a reader quotes a sentence that he did not get")
	}
	if _, err := Hide([]Answer{{Job: "job", Text: "The badge."}}, words); err == nil {
		t.Error("an answer without a sentence is shown whole")
	}
}
