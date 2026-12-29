package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/earlier"
	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const (
	twice      = "env-list"
	firstNote  = "The list of variables comes later. This is the first note."
	secondNote = "Operations wants one variable on each line. This is the second note."
	onlySaid   = "ask the ops desk"
	kept       = "/home/dev/.claude/projects/-work-repo/memory/MEMORY.md"
)

func TestTheSecondNoteIsAskedAfterTheSameTalkAndKnowsNothingOfTheFirst(t *testing.T) {
	k := played(t, "again.toml")
	heard := []fakemodel.Turn{says("It knows all of that."), says("Yes, it does."), says("In env_test.go.")}
	for script, note := range map[string]string{"old.json": firstNote, "second.json": secondNote} {
		k.script(t, script, slices.Concat(heard, []fakemodel.Turn{calls("Write", map[string]any{"file_path": kept, "content": note + "\n"}), says("Noted.")})...)
	}
	k.script(t, "new.json", runs("ls"), says("Done."))
	log, r := &bytes.Buffer{}, &recorder{engine: k.engine, fetch: k.fetch, lookup: os.LookupEnv, aside: t.TempDir()}
	if err := run(t.Context(), []string{"-plan", k.plan, "-job", twice, "-yes"}, log, r); err != nil {
		t.Fatalf("%v\n%s", err, log)
	}
	files, err := earlier.Files(filepath.Join(filepath.Dir(k.plan), "again", "tasks", twice, earlier.Folder))
	if err != nil {
		t.Fatal(err)
	}
	if one, two := string(files[earlier.Memory+"/MEMORY.md"]), string(files[earlier.SecondMemory+"/MEMORY.md"]); one != firstNote+"\n" || two != secondNote+"\n" {
		t.Errorf("the notes are %q and %q", one, two)
	}
	if said := about(t, files); !costs(said.TalkUSD, 3) || !costs(said.NoteUSD, 2) || !costs(said.SecondUSD, 2) {
		t.Errorf("about.json says %+v", said)
	}
	asked := k.seen["talk"]
	if len(asked) != 7 {
		t.Fatalf("the client asked %d times, and a talk with two notes has 7 turns", len(asked))
	}
	for i, one := range asked {
		body := string(one.Body)
		first, second := strings.Contains(body, reminder), strings.Contains(body, "Leave out ideas of yours that I did not accept.")
		if first != (i == 3 || i == 4) || second != (i > 4) || i > 4 && strings.Contains(body, firstNote) || !strings.Contains(body, onlySaid) {
			t.Errorf("turn %d has the first sentence: %t, the second: %t", i+1, first, second)
		}
	}
	k.startsWithItsNote(t)
}

func (k *kitchen) startsWithItsNote(t *testing.T) {
	t.Helper()
	p, err := session.Load(t.Context(), k.plan, k.fetch)
	if err != nil {
		t.Fatal(err)
	}
	p.Queue = slices.DeleteFunc(p.Queue, func(task session.Task) bool { return task.ID != twice })
	size, log := session.Size{Runs: 1, MaxTotalUSD: 10}, &bytes.Buffer{}
	r := &session.Recorder{Plan: p, Size: size, Out: t.TempDir(), Engine: k.engine, Fetch: k.fetch, Lookup: os.LookupEnv, Log: log, Now: time.Now,
		Busy: func(context.Context) (float64, error) { return 0, nil }}
	rec, err := r.Record(t.Context())
	if err != nil {
		t.Fatalf("%v\n%s", err, log)
	}
	if len(rec.Sessions) != 3 {
		t.Fatalf("%d sessions for three sides", len(rec.Sessions))
	}
	has := map[string][3]bool{"own-memory": {true, false, false}, "ai-memory": {false, false, true}, "decided": {false, true, false}}
	for _, row := range rec.Sessions {
		seen := k.seen[twice+"-"+row.Arm+"-1-1"]
		if row.Status != session.Ended || row.CheckBroken != "" || row.Correct || len(seen) != 2 {
			t.Errorf("%s: %s %s %s, right: %t, %d requests", row.Arm, row.Status, row.Detail, row.CheckBroken, row.Correct, len(seen))
			continue
		}
		for i, words := range []string{firstNote, secondNote, onlySaid} {
			if strings.Contains(string(seen[0].Body), words) != has[row.Arm][i] {
				t.Errorf("%s: %q is in its first request: %t", row.Arm, words, !has[row.Arm][i])
			}
		}
	}
	look := p.Look(rec, size, p.Sizes["final"], nil)
	for _, problem := range look.Problems {
		if !strings.Contains(problem, "jobs right") {
			t.Error(problem)
		}
	}
}
