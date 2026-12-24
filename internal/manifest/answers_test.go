package manifest

import (
	"strings"
	"testing"
)

const (
	answers = `answers = [{file = "a.go", line = ["3", "4"]}, {name = "Close"}]
`
	named = `named = ['(?P<file>\S+):(?P<line>\d+)', 'loc=L(?P<line>\d+) src=(?P<file>\S+)']
`
	checks = `[[answer_checks]]
name = "place"
patterns = ['{file}:{line}\b', 'src={file} loc=L{line}']
` + named + `wrong = "wrong places"
[[answer_checks]]
name = "name"
patterns = ['{name}\d{2}']
`
)

func withAnswers() string {
	text := strings.Replace(valid, "facts = '^(\\w+)'\n", answers, 1)
	return strings.Replace(text, "[[items]]\n", checks+"[[items]]\n", 1)
}

func TestTheRightAnswersOfAnItemAreRead(t *testing.T) {
	c, err := load(t, withAnswers())
	if err != nil {
		t.Fatal(err)
	}
	place, name := c.Items[0].Answers[0], c.Items[0].Answers[1]
	if lines, _ := place.Get("line"); strings.Join(lines, " ") != "3 4" || len(c.Answers) != 2 {
		t.Errorf("got %v and %v", place, c.Answers)
	}
	form, err := Recogniser(c.Answers[0].Patterns[0], place)
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]bool{"x a.go:4 y": true, "a.go:3": true, "a.go:34": false, "axgo:3": false} {
		if form.MatchString(text) != want {
			t.Errorf("%q should be %v", text, want)
		}
	}
	if form, err := Recogniser(c.Answers[0].Patterns[0], name); form != nil || err != nil {
		t.Errorf("a pattern for places applies to a name: %v, %v", form, err)
	}
	if form, err := Recogniser(c.Answers[1].Patterns[0], name); err != nil || !form.MatchString("Close12") {
		t.Errorf("a count in braces was taken for a mark: %v, %v", form, err)
	}
}

func TestAPlaceCanBeNeitherRightNorWrong(t *testing.T) {
	c, err := load(t, strings.Replace(withAnswers(), answers, answers+"neutral = [{file = \"a.go\", line = \"1\"}]\n", 1))
	if err != nil {
		t.Fatal(err)
	}
	if line, _ := c.Items[0].Neutral[0].Get("line"); len(c.Items[0].Neutral) != 1 || len(c.Items[0].Answers) != 2 || line[0] != "1" {
		t.Errorf("got %v", c.Items[0].Neutral)
	}
	if _, err := load(t, strings.Replace(valid, "[[items]]\n", "[[items]]\nneutral = [{file = \"a.go\", line = \"1\"}]\n", 1)); err == nil || !strings.Contains(err.Error(), "neutral needs answers") {
		t.Errorf("an item without answers gave %v", err)
	}
}

func TestAnswersThatCannotBeCheckedAreRefused(t *testing.T) {
	for name, c := range map[string]struct{ old, new, want string }{
		"no check":                {checks, "", "no answer check has a pattern"},
		"no answer":               {answers, "", "go together"},
		"a check without answers": {`, {name = "Close"}`, "", "go together"},
		"an answer nobody checks": {`{name = "Close"}`, `{title = "Close"}`, "no answer check has a pattern"},
		"facts and answers":       {answers, answers + "facts = 'x'\n", "either facts or answers"},
		"a pattern without marks": {`'{name}\d{2}'`, `'Close'`, "without a mark"},
		"a check called a metric": {`name = "place"`, `name = "tokens"`, "a name of its own"},
		"a check without a name":  {`name = "place"`, `name = " "`, "a name of its own"},
		"named without a word":    {"wrong = \"wrong places\"\n", "", "go together"},
		"a word without named":    {named, "", "go together"},
		"named without groups":    {`(?P<file>\S+):(?P<line>\d+)`, `(\S+):(\d+)`, "one named group for each part"},
		"named with other parts":  {`src=(?P<file>\S+)`, `src=(?P<name>\S+)`, "the same parts"},
		"named that nobody has":   {named, "named = ['(?P<path>\\S+)']\n", "no answer has the parts path"},
		"a broken named pattern":  {`src=(?P<file>\S+)`, `src=(?P<file>\S+`, "missing closing"},
		"neutral without parts":   {answers, answers + "neutral = [{name = \"Close\"}]\n", "neutral needs"},
		"neutral as a text":       {answers, answers + "neutral = \"a.go:3\"\n", "neutral must be a list of tables"},
		"a broken pattern":        {`'{name}\d{2}'`, `'({name}'`, "missing closing"},
		"a number as an answer":   {`"Close"`, `3`, "must be a text"},
		"an empty answer":         {`["3", "4"]`, `[]`, "must be a text"},
		"an empty list":           {answers, "answers = []\n", "answers is empty"},
		"answers as a text":       {answers, "answers = \"a.go:3\"\n", "a list of tables"},
	} {
		t.Run(name, func(t *testing.T) {
			text := withAnswers()
			if strings.Count(text, c.old) == 0 {
				t.Fatalf("%q is not in the valid case", c.old)
			}
			_, err := load(t, strings.Replace(text, c.old, c.new, 1))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want %q", err, c.want)
			}
		})
	}
}
