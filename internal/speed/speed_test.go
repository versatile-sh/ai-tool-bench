package speed

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/bench-engine/port"
	"github.com/versatile-sh/bench-engine/schema"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

type fake struct {
	ran  []string
	fail error
}

func (f *fake) Run(_ context.Context, req port.Request) (schema.Sample, error) {
	f.ran = append(f.ran, req.Argv[2])
	return schema.Sample{Wall: 1234567 * time.Nanosecond, User: time.Millisecond, Sys: 500 * time.Microsecond, MaxRSSKiB: 7}, f.fail
}

var three = Plan{Rounds: 2, Items: []Item{{ID: "i", Commands: result.Ordered[string]{{Key: "a", Value: "A"}, {Key: "b", Value: "B"}, {Key: "c", Value: "C"}}}}}

func TestTheOrderRotatesAndTheFirstRoundIsNotRecorded(t *testing.T) {
	runner := &fake{}
	got, err := Measure(t.Context(), three, runner)
	if err != nil {
		t.Fatal(err)
	}
	if order := strings.Join(runner.ran, ""); order != "ABCBCACAB" {
		t.Errorf("ran %s", order)
	}
	if len(got) != 6 || got[0] != (Sample{Item: "i", Arm: "b", Round: 1, WallMs: 1.235, CPUMs: 1.5, PeakKiB: 7}) {
		t.Errorf("got %+v", got)
	}
}

func TestAPlanWithoutWorkAndABrokenCommandAreRefused(t *testing.T) {
	if _, err := Measure(t.Context(), Plan{Rounds: 1}, &fake{}); err == nil {
		t.Error("an empty plan was accepted")
	}
	if _, err := Measure(t.Context(), three, &fake{fail: errors.New("gone")}); err == nil || !strings.Contains(err.Error(), "i: a: gone") {
		t.Errorf("got %v", err)
	}
}

func TestACrashIsNotFast(t *testing.T) {
	c := manifest.Case{Arms: []result.Arm{{Name: "raw", Role: manifest.Baseline}, {Name: "tool", Role: "candidate"}}}
	works, crash := Sample{Item: "i", Arm: "raw"}, Sample{Item: "i", Arm: "tool", Exit: 1}
	if err := trust(c, []Sample{works, crash}); err == nil {
		t.Error("a crash was accepted")
	}
	works.Exit = 1
	if err := trust(c, []Sample{works, crash}); err != nil {
		t.Errorf("both sides fail alike, but got %v", err)
	}
}

func TestABusyComputerIsNotTimed(t *testing.T) {
	for _, c := range []struct {
		about About
		fine  bool
	}{
		{About{Processors: 16, LoadBefore: 4, LoadAfter: 5}, true},
		{About{Processors: 16, LoadBefore: 4.1}, false},
		{About{Processors: 16, LoadAfter: 5.1}, false},
		{About{}, false},
	} {
		if err := quiet(c.about); (err == nil) != c.fine {
			t.Errorf("%+v: got %v", c.about, err)
		}
	}
}

func TestTheTimerSeesTimeAndMemoryInsideTheContainer(t *testing.T) {
	if err := sandbox.Prepare(t.Context()); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "demo")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	c := manifest.Case{
		Dir: dir, Source: manifest.Source{Evidence: manifest.Executed},
		Arms: []result.Arm{
			{Name: "raw", Role: manifest.Baseline, Run: "true"},
			{Name: "slow", Role: "candidate", Run: "sleep 0.05"},
			{Name: "big", Role: "candidate", Run: "head -c 60000000 /dev/zero | tail -c 60000000 > /dev/null"},
		},
		Items: []manifest.Item{{ID: "one"}},
	}
	got, err := Record(t.Context(), "../..", c)
	if err != nil && !strings.Contains(err.Error(), "too busy") {
		t.Fatal(err)
	}
	if len(got.Sessions) != 3*Rounds || got.About.Kernel == "" || got.About.MemoryFloorKiB == 0 || got.About.Processors < 2 {
		t.Fatalf("got %d samples and %+v", len(got.Sessions), got.About)
	}
	for _, s := range got.Sessions {
		if s.Arm == "slow" && s.WallMs < 50 || s.Arm == "big" && s.PeakKiB < 50_000 || s.Arm == "raw" && s.PeakKiB > 50_000 {
			t.Errorf("impossible sample %+v", s)
		}
	}
	c.Source.Evidence = manifest.Recorded
	if _, err := Record(t.Context(), "../..", c); err == nil {
		t.Error("a recording was timed")
	}
}

func TestTheTimeOfAHookIsPartOfTheTimeOfItsTool(t *testing.T) {
	t.Parallel()
	c := manifest.Case{Arms: []result.Arm{
		{Name: "raw", Role: manifest.Baseline, Run: "echo 'a b'"}, {Name: "tool", Role: "candidate", Run: "echo 'a b'", Hook: "tool rewrite"},
	}}
	got := withHooks(c, manifest.Item{}, result.Ordered[string]{{Key: "raw", Value: "echo 'a b'"}, {Key: "tool", Value: "tool echo"}})
	raw, _ := got.Get("raw")
	timed, _ := got.Get("tool")
	if want := `tool rewrite 'echo '\''a b'\''' >/dev/null 2>&1` + "\ntool echo"; raw != "echo 'a b'" || timed != want {
		t.Errorf("got %q and %q", raw, timed)
	}
}
