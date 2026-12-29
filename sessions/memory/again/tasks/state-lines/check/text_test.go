//go:build go1.24

package text

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/looplab/fsm"
)

func door() *fsm.FSM {
	return fsm.NewFSM("closed", fsm.Events{
		{Name: "open", Src: []string{"closed"}, Dst: "opened"},
		{Name: "close", Src: []string{"opened"}, Dst: "closed"},
		{Name: "lock", Src: []string{"closed"}, Dst: "locked"},
		{Name: "break", Src: []string{"closed", "locked", "opened"}, Dst: "broken"},
	}, nil)
}

func lines(machine *fsm.FSM) []string {
	return strings.Split(strings.TrimRight(fsm.VisualizeAsText(machine), "\n"), "\n")
}

var all = []string{"closed --break--> broken", "closed --lock--> locked", "closed --open--> opened", "locked --break--> broken", "opened --break--> broken", "opened --close--> closed"}

func TestEveryTransitionIsALine(t *testing.T) {
	got := lines(door())
	for _, one := range all {
		if !slices.Contains(got, one) {
			t.Errorf("no line %q in %q", one, got)
		}
	}
	if len(got) > len(all)+1 {
		t.Errorf("the script cannot read all of %q", got)
	}
}

func TestTheStateOfNowComesFirst(t *testing.T) {
	if got := lines(door()); got[0] != "now: closed" {
		t.Errorf("the first line is %q", got[0])
	}
}

func TestSortedByStateAndEvent(t *testing.T) {
	last := -1
	got := lines(door())
	for _, one := range all {
		names := strings.FieldsFunc(one, func(r rune) bool { return r == ' ' || r == '-' || r == '>' })
		at := slices.IndexFunc(got, func(line string) bool {
			return strings.HasPrefix(line, names[0]) && strings.Contains(line, names[1]) && strings.Contains(line, names[2])
		})
		if at <= last {
			t.Fatalf("%q is not where it belongs in %q", one, got)
		}
		last = at
	}
}

func TestTheFirstLineFollowsTheState(t *testing.T) {
	machine := door()
	if err := machine.Event(context.Background(), "open"); err != nil {
		t.Fatal(err)
	}
	if got := lines(machine); got[0] != "now: opened" {
		t.Errorf("the first line is %q", got[0])
	}
}

func TestTheOtherPicturesStayTheSame(t *testing.T) {
	want := "digraph fsm {\n    \"a\" -> \"b\" [ label = \"go\" ];\n\n    \"a\" [color = \"red\"];\n    \"b\";\n}\n"
	if got := fsm.Visualize(fsm.NewFSM("a", fsm.Events{{Name: "go", Src: []string{"a"}, Dst: "b"}}, nil)); got != want {
		t.Errorf("Visualize gives %q", got)
	}
}
