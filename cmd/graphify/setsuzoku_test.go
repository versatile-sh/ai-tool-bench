package main

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

func TestSetsuzokuSaysWhenToAskTheMapAndTheMapAnswers(t *testing.T) {
	var side struct {
		Arms   []session.Arm
		Inputs map[string]session.Input
	}
	if _, err := toml.DecodeFile(filepath.Join("..", "..", "sessions", "graphify-setsuzoku", "side.toml"), &side); err != nil {
		t.Fatal(err)
	}
	p := loaded(t)
	p.Queue = slices.DeleteFunc(p.Queue, func(one session.Task) bool { return one.ID != "vue-path" })
	p.Arms = append(p.Arms[:1:1], side.Arms...)
	maps.Copy(p.Inputs, side.Inputs)
	ask := func(command string) fakemodel.Turn {
		return fakemodel.Turn{Blocks: []fakemodel.Block{use("Bash", map[string]any{"command": command, "description": "ask"})}}
	}
	rec, asked := rehearse(t, p, fakemodel.Script{Turns: []fakemodel.Turn{
		ask("graphify callers toRawType --depth 2"),
		ask("graphify chain validateProp toRawType"),
		ask("git status --short --ignored; git log --oneline | wc -l"),
		{Blocks: []fakemodel.Block{{Type: "text", Text: "`validateProp` calls `assertProp`, that calls `getInvalidTypeMessage`, and that calls `toRawType`."}}},
	}})
	if len(rec.Comparable()) != 2 {
		t.Fatalf("%d of 2 sessions can be compared", len(rec.Comparable()))
	}
	for _, row := range rec.Sessions {
		var requests []string
		for name, all := range asked {
			if strings.HasPrefix(name, row.Task+"-"+row.Arm+"-") {
				requests = all
			}
		}
		if len(requests) != 4 {
			t.Fatalf("%s: %d requests", row.Arm, len(requests))
		}
		heard := func(place int) string { return latest(t, json.RawMessage(requests[place])) }
		t.Logf("%s\n%s\n%s\n%s", row.Arm, heard(1), heard(2), heard(3))
		for _, one := range []struct{ text, where string }{
			{"This code has a map of its calls. Ask it before you search, but only for", requests[0]},
			{"src/core/util/props.ts:219  getInvalidTypeMessage()", heard(1)},
			{"assertProp", heard(2)},
		} {
			if strings.Contains(one.where, one.text) != (row.Arm == "setsuzoku") {
				t.Errorf("%s: %q is on the wrong side", row.Arm, one.text)
			}
		}
		if tree := heard(3); strings.Contains(tree, "?? ") || strings.Contains(tree, " M ") || strings.Contains(tree, "!! ") {
			t.Errorf("%s has a changed tree: %s", row.Arm, tree)
		}
	}
}
