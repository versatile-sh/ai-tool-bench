package main

import (
	"bytes"
	"testing"
)

const (
	path         = `^[\w./@+=-]+$`
	list         = `^[\w./@+=-]+(, [\w./@+=-]+)*$`
	number       = `^\d+$`
	block        = `^\d+-\d+$`
	numbers      = `^\d+(, \d+)*$`
	sizeTime     = `^\d+, [A-Z][a-z]{2} \d+ \d\d:\d\d$`
	letterFile   = `^(?i:[ABC]), [\w./@+=-]+$`
	nameDay      = `^[A-Z][a-z]+ [A-Z][a-z]+, \d{4}-\d\d-\d\d$`
	commitAuthor = `^[0-9a-f]{7,40}, [A-Z][a-z]+ [A-Z][a-z]+$`
	yesNo        = `^(?i:yes|no)$`
	addedRemoved = `^(?i:added|removed)$`
	oneDay       = `^\d{4}-\d\d-\d\d$`
	oneLetter    = `^(?i:[AMD])$`
	codeLine     = `^return a, b\[0\]; // the first$`
)

var written = []struct{ about, kind, form, answer, given, want string }{
	{"the path", "set", path, "src/a/main.go", "src/a/main.go", right},
	{"the path in a code mark, with a dot before it", "set", path, "src/a/main.go", "`./src/a/main.go`", right},
	{"the same name in a wrong folder", "set", path, "src/a/main.go", "src/b/main.go", wrong},
	{"the path without its first folder", "set", path, "src/a/main.go", "a/main.go", wrong},
	{"a sentence about the path", "set", path, "src/a/main.go", "it is in src/a", unclear},
	{"nothing", "set", path, "src/a/main.go", "", unclear},
	{"a count", "set", number, "12", "12", right},
	{"a wrong count", "set", number, "12", "13", wrong},
	{"a count with a word", "set", number, "12", "12 files", unclear},
	{"the files in another order", "set", list, "a.go, b.go", "`b.go`, `a.go`", right},
	{"one file too few", "set", list, "a.go, b.go", "a.go", wrong},
	{"one file too many", "set", list, "a.go, b.go", "a.go, b.go, c.go", wrong},
	{"folders with a slash behind them", "set", list, "docs, docs/api", "docs/, docs/api/", right},
	{"yes with a big letter", "fields", yesNo, "yes", "**Yes**", right},
	{"no for yes", "fields", yesNo, "yes", "no", wrong},
	{"size and time", "fields", sizeTime, "1417, Dec 21 09:14", "1417, Dec 21 09:14", right},
	{"a size with a comma in it", "fields", sizeTime, "1417, Dec 21 09:14", "1,417, Dec 21 09:14", right},
	{"a wrong size", "fields", sizeTime, "1417, Dec 21 09:14", "1471, Dec 21 09:14", wrong},
	{"the shared time in place of its own", "fields", sizeTime, "1417, Dec 23 16:40", "1417, Dec 21 09:14", wrong},
	{"a size without a time", "fields", sizeTime, "1417, Dec 23 16:40", "1417", unclear},
	{"the lines of a block", "lines", block, "231-238", "231-238", right},
	{"the lines one by one", "lines", block, "231-233", "231, 232, 233", right},
	{"a block that ends too early", "lines", block, "231-238", "231-237", wrong},
	{"the number of the line", "lines", number, "233", "233", right},
	{"the number of the first line of the block", "lines", number, "233", "231", wrong},
	{"two numbers", "lines", number, "233", "233 or 234", unclear},
	{"some lines as ranges", "lines", numbers, "5, 6, 7, 12", "5-7, 12", right},
	{"one line is missing", "lines", numbers, "5, 6, 7, 12", "5-7", wrong},
	{"letter and file", "fields", letterFile, "B, src/a.go", "B, `src/a.go`", right},
	{"the right letter with a wrong file", "fields", letterFile, "B, src/a.go", "B, src/b.go", wrong},
	{"a wrong letter with the right file", "fields", letterFile, "B, src/a.go", "C, src/a.go", wrong},
	{"author and day", "fields", nameDay, "Ada Baker, 2026-12-03", "Ada Baker, 2026-12-03", right},
	{"the day before", "fields", nameDay, "Ada Baker, 2026-12-03", "Ada Baker, 2026-12-02", wrong},
	{"another author", "fields", nameDay, "Ada Baker, 2026-12-03", "Ada Carver, 2026-12-03", wrong},
	{"commit and author", "fields", commitAuthor, "5ffe341, Ada Baker", "5ffe341c, Ada Baker", right},
	{"another commit", "fields", commitAuthor, "5ffe341, Ada Baker", "45c82d6, Ada Baker", wrong},
	{"the author of another commit", "fields", commitAuthor, "5ffe341, Ada Baker", "5ffe341, Ben Baker", wrong},
	{"added for removed", "fields", addedRemoved, "removed", "added", wrong},
	{"a line of code", "set", codeLine, "return a, b[0]; // the first", "return a, b[0]; // the first", right},
	{"a line of code in a code mark", "set", codeLine, "return a, b[0]; // the first", "`return a, b[0]; // the first`", right},
	{"a line of code with its number", "set", codeLine, "return a, b[0]; // the first", "12: return a, b[0]; // the first", unclear},
	{"half of a line of code", "set", codeLine, "return a, b[0]; // the first", "return a, b[0];", unclear},
	{"another line of code", "set", codeLine, "return a, b[0]; // the first", "return b[1]", unclear},
	{"a day", "fields", oneDay, "2026-04-20", "`2026-04-20`", right},
	{"the day after", "fields", oneDay, "2026-04-20", "2026-04-21", wrong},
	{"a day in another form", "fields", oneDay, "2026-04-20", "April 20, 2026", unclear},
	{"the letter of a change", "fields", oneLetter, "M", "m", right},
	{"another letter", "fields", oneLetter, "M", "A", wrong},
	{"the word for the letter", "fields", oneLetter, "M", "modified", unclear},
	{"a commit with its whole id", "fields", commitAuthor, "5ffe341, Ada Baker", "5ffe341c0123456789012345678901234567890a, Ada Baker", right},
	{"removed with a dot", "fields", addedRemoved, "removed", "Removed.", right},
}

func TestAnswersWrittenBeforehandAreJudgedAsAPersonWould(t *testing.T) {
	for _, one := range written {
		q := Question{Kind: one.kind, Form: one.form, Answer: one.answer}
		if got := q.judge(one.given); got != one.want {
			t.Errorf("%s: %q for %q is %s, not %s", one.about, one.given, one.answer, got, one.want)
		}
	}
}

func TestTheLastThreeLinesOfAReplyCount(t *testing.T) {
	for reply, want := range map[string][3]string{
		"1: a\n2: b\n3: c": {"a", "b", "c"},
		"First 1: x\n\n1: old\n\nSo:\n\n**1:** a\n**2**: b\n- 3: c\n": {"a", "b", "c"},
		"1. a\n2. b\n3. c":        {},
		"1: a\n2: src/x.go: 12\n": {"a", "src/x.go: 12", ""},
	} {
		if got := answers(reply); got != want {
			t.Errorf("%q gives %q, not %q", reply, got, want)
		}
	}
}

func TestAReplyWithoutTheLinesGoesToReaders(t *testing.T) {
	var out bytes.Buffer
	report(&out, Output{Name: "ls", Questions: []Question{{Ask: "How many?", Kind: "set", Form: number, Answer: "4"}}}, "There are\nfour.")
	if want := "UNCLEAR ls 1\nREAD ls 1: How many? | There are four.\n"; out.String() != want {
		t.Errorf("%q", out.String())
	}
}
