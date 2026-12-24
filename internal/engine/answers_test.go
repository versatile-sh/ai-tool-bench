package engine

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const twoChecks = `[[answer_checks]]
name = "right place"
patterns = ['{file}:{line}\b', 'src={file} loc=L{line}\b']
[[answer_checks]]
name = "right name"
patterns = ['\b{name}\b']
`

func withAnswers(answers string) tool {
	return tool{
		run: "echo src=c.go loc=L1 Close", more: twoChecks, item: "group = \"g\"\nanswers = [" + answers + "]",
		input: "a.go:3: call()\nb.go:7: call()\nc.go:12: call()\naxgo:9: call()\n",
	}
}

const threeAnswers = `{file = "a.go", line = ["2", "3"], name = "Open"}, {file = "b.go", line = "7", name = "Close"}, {file = "c.go", line = "1"}`

func TestARightAnswerIsKnownBeforehandAndEverySideCanMissIt(t *testing.T) {
	t.Parallel()
	r, _ := withAnswers(threeAnswers).must(t)
	c := r.Comparisons[0]
	place, _ := c.Outcomes.Get("right place")
	name, _ := c.Outcomes.Get("right name")
	if got := fmt.Sprintf("%v %v %d %d %d %s", place.Reference.Count, place.Candidate.Count, place.Better, place.Worse, place.Equal, place.Verdict); got != "{2 3} {1 3} 1 2 0 worse" {
		t.Errorf("places: %s", got)
	}
	if got := fmt.Sprintf("%v %v %s", name.Reference.Count, name.Candidate.Count, name.Verdict); got != "{0 2} {1 2} better" {
		t.Errorf("names: %s", got)
	}
	if c.State != result.TooFew || len(c.Outcomes) != 2 || c.Facts != nil {
		t.Errorf("got %s, %+v and %+v", c.State, c.Outcomes.Keys(), c.Facts)
	}
	if len(c.Groups) == 0 {
		t.Error("the group is missing")
	}
	for _, g := range c.Groups {
		if answers, _ := g.Value.Answers.Get("right place"); answers.Candidate.Count != place.Candidate.Count {
			t.Errorf("group %s: %+v", g.Key, answers)
		}
	}
	if own, _ := r.Standings[0].Quality.Get("right place"); own.Passed != 2 || own.Total != 3 || own.CI95Pct != nil {
		t.Errorf("the reference has %+v", own)
	}
}

func TestTheDotOfAnAnswerIsOnlyADot(t *testing.T) {
	t.Parallel()
	r, _ := withAnswers(`{file = "a.go", line = "9", name = "Open"}`).must(t)
	if own, _ := r.Standings[0].Quality.Get("right place"); own.Passed != 0 || own.Total != 1 {
		t.Errorf("axgo:9 was taken for a.go:9: %+v", own)
	}
}

func TestRightAnswersAreCountedAgainOnlyWhenTheyAreTheSame(t *testing.T) {
	t.Parallel()
	c := withAnswers(threeAnswers).load(t)
	want, texts, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := result.JSON(want)
	if err != nil {
		t.Fatal(err)
	}
	var stored result.Result
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	stored.Items[0].AnswersShown[0].Value[1].Value = 0
	got, err := Settle(c, stored, texts)
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := result.JSON(got); string(again) != string(raw) {
		t.Errorf("got %s want %s", again, raw)
	}
	c.Items[0].Answers = c.Items[0].Answers[:2]
	if _, err := Settle(c, stored, texts); err == nil || !strings.Contains(err.Error(), "right answers changed") {
		t.Errorf("a shorter list of answers gave %v", err)
	}
}

func TestACommandCanUseWhatAnotherCommandMade(t *testing.T) {
	t.Parallel()
	c := tool{run: "cat $INPUT_DEMO/copy"}.load(t)
	c.Inputs = result.Ordered[result.Input]{{Key: "demo", Value: result.Input{Kind: "made", Run: "echo hay needle > /work/copy; echo done"}}}
	r, evidence, err := Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	if size, _ := r.Made.Get("demo"); size.Files != 1 || size.Bytes != 11 || evidence["one.tool.txt"] != "hay needle\n" {
		t.Errorf("got %+v and %q", size, evidence["one.tool.txt"])
	}
}

func TestEveryPlaceThatATextNamesIsRightOrWrong(t *testing.T) {
	t.Parallel()
	c := withAnswers(threeAnswers)
	c.item += "\nneutral = [{file = \"axgo\", line = \"9\"}, {file = \"b.go\", line = [\"6\", \"7\"]}]"
	c.input += "d.go:5: call()\n"
	c.run = "echo src=c.go loc=L1 src=c.go loc=L1 src=a.go loc=L7 Close"
	c.more = strings.Replace(twoChecks, "[[answer_checks]]\nname = \"right name\"", `named = ['^(?P<file>[^\s:]+):(?P<line>\d+)', 'src=(?P<file>\S+) loc=L(?P<line>\d+)']
wrong = "wrong places"
[[answer_checks]]
name = "right name"`, 1)
	r, _ := c.must(t)
	for i, want := range []result.Named{{Named: 4, Wrong: 2, MedianWrong: 2}, {Named: 2, Wrong: 1, MedianWrong: 1}} {
		if got, _ := r.Standings[i].Named.Get("right place"); got != want || len(r.Standings[i].Named) != 1 {
			t.Errorf("%s: got %+v want %+v", r.Standings[i].Arm, r.Standings[i].Named, want)
		}
	}
	place, _ := r.Comparisons[0].Outcomes.Get("right place")
	if want := (result.Wrong{Reference: 2, Candidate: 1, Fewer: 1, SignTestP: 1}); place.Wrong == nil || *place.Wrong != want {
		t.Errorf("got %+v want %+v", place.Wrong, want)
	}
	if name, _ := r.Comparisons[0].Outcomes.Get("right name"); name.Wrong != nil {
		t.Errorf("a check that names nothing has %+v", name.Wrong)
	}
}
