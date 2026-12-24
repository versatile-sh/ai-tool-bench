package promises

import (
	"slices"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/recount/internal/facts"
)

const note = `tool recall [0-9a-f]{6,}`

func judge(t *testing.T, promise Promise, run Run) Answer {
	t.Helper()
	answer, err := promise.Judge(run)
	if err != nil {
		t.Fatal(err)
	}
	return answer
}

func runOf(t *testing.T, original, output, returned string) Run {
	t.Helper()
	wanted, err := facts.Wanted(`^(\S+)$`, original)
	if err != nil {
		t.Fatal(err)
	}
	return Run{Original: original, Output: output, Returned: &returned, Facts: map[string][]facts.Fact{"file": wanted}}
}

func TestTheExampleOfTheMethod(t *testing.T) {
	run := runOf(t, "one\ntwo\n", "one\n[+1 hidden: tool recall 1f2e3d]\n", "two\n")
	for name, test := range map[string]struct {
		promise Promise
		want    Answer
	}{
		"the exit code changes":    {Promise{Check: "exit-code"}, Broken},
		"the cut is announced":     {Promise{Check: "announced", Pattern: note}, Kept},
		"the missing part returns": {Promise{Check: "brought-back", Pattern: note}, Kept},
		"it is not the original":   {Promise{Check: "identical", Pattern: note}, Broken},
		"it is longer":             {Promise{Check: "not-longer"}, Broken},
		"a name is missing":        {Promise{Check: "in-full", Kinds: []string{"file"}}, Broken},
		"another kind":             {Promise{Check: "in-full", Kinds: []string{"line"}}, NotAsked},
	} {
		if got := judge(t, test.promise, run); got != test.want {
			t.Errorf("%s: got %d, want %d", name, got, test.want)
		}
	}
}

func TestWhoIsAsked(t *testing.T) {
	complete := runOf(t, "one\ntwo\n", "two one", "")
	silent := runOf(t, "one\ntwo\n", "one", "")
	for _, test := range []struct {
		check           string
		complete, quiet Answer
	}{{"announced", NotAsked, Broken}, {"brought-back", NotAsked, NotAsked}, {"identical", NotAsked, NotAsked}, {"not-longer", Kept, Kept}} {
		promise := Promise{Check: test.check, Pattern: note}
		if got := judge(t, promise, complete); got != test.complete {
			t.Errorf("%s, nothing missing: got %d", test.check, got)
		}
		if got := judge(t, promise, silent); got != test.quiet {
			t.Errorf("%s, no note: got %d", test.check, got)
		}
	}
}

func TestCommandsOfSeveralNotes(t *testing.T) {
	got, err := Promise{Pattern: note, Suffix: " --full"}.Commands("tool recall bbbbbb, tool recall aaaaaa\ntool recall bbbbbb")
	if err != nil || !slices.Equal(got, []string{"tool recall bbbbbb --full", "tool recall aaaaaa --full"}) {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestWhatCannotBeJudgedIsAnError(t *testing.T) {
	run := Run{Output: "tool recall 1f2e3d", Original: "x"}
	for _, promise := range []Promise{{Check: "identical", Pattern: note}, {Check: "nicer"}, {Check: "announced", Pattern: "("}} {
		if _, err := promise.Judge(run); err == nil {
			t.Errorf("%+v was judged", promise)
		}
	}
}
