//go:build load

// Run it on a quiet computer for about 20 minutes:
// PROCESSORS=0,8 go test -tags=load -count=1 -run HowFarLoad -v -timeout 0 ./internal/session
package session

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	oneProgram   = `node -e 'let n = 0; for (let i = 0; i < 1.5e9; i++) n += i % 7'`
	fourPrograms = `for k in 1 2 3 4; do node -e 'let n = 0; for (let i = 0; i < 7.5e8; i++) n += i % 7' & done; wait`
	stranger     = `for k in $(seq %d); do node -e 'const quiet = new Int32Array(new SharedArrayBuffer(4))
for (;;) { const end = performance.now() + %[2]d; while (performance.now() < end); if (%[2]d < 100) Atomics.wait(quiet, 0, 0, 100 - %[2]d) }' & done; wait`
)

type neighbour struct {
	on    []string
	share int
}

func TestHowFarLoadMovesTheTimes(t *testing.T) {
	pair := strings.Split(cmp.Or(os.Getenv("PROCESSORS"), "0,8"), ",")
	if len(pair) != 2 {
		t.Fatal("PROCESSORS must name the two halves of one core")
	}
	t.Cleanup(func() {
		if err := sandbox.Pin("", 2); err != nil {
			t.Error(err)
		}
	})
	others := slices.DeleteFunc(everyProcessor(t), func(name string) bool { return slices.Contains(pair, name) })
	first := map[int]map[string]float64{}
	for _, c := range []struct {
		name, tool string
		each       int
		beside     neighbour
	}{
		{"nothing else", oneProgram, 2, neighbour{}},
		{"four programs of the agent", fourPrograms, 2, neighbour{}},
		{"others on the same two processors, 5% of the time", oneProgram, 2, neighbour{pair, 5}},
		{"others on the same two processors, 20%", oneProgram, 2, neighbour{pair, 20}},
		{"others on the same two processors, 50%", oneProgram, 2, neighbour{pair, 50}},
		{"others on the same two processors, always", oneProgram, 2, neighbour{pair, 100}},
		{"others on all other processors, always", oneProgram, 2, neighbour{others, 100}},
		{"one processor, nothing else", oneProgram, 1, neighbour{}},
		{"one processor, others on the other half of the core, always", oneProgram, 1, neighbour{pair[1:], 100}},
		{"nothing else, again", oneProgram, 2, neighbour{}},
	} {
		if err := sandbox.Pin(strings.Join(pair[:c.each], ","), c.each); err != nil {
			t.Fatal(err)
		}
		rows, seen, before := underLoad(t, c.tool, c.beside)
		all := map[string][]float64{}
		for i := range rows {
			for name, value := range timesOf(t, &rows[i], seen[fmt.Sprintf("%s-%s-%d-%d", rows[i].Task, rows[i].Arm, rows[i].Run, rows[i].Attempt)]) {
				all[name] = append(all[name], value)
			}
		}
		t.Logf("%s; busy before it %.1f%%", c.name, before)
		if first[c.each] == nil {
			first[c.each] = map[string]float64{}
		}
		for _, name := range slices.Sorted(maps.Keys(all)) {
			slices.Sort(all[name])
			middle := all[name][len(all[name])/2]
			if _, known := first[c.each][name]; !known {
				first[c.each][name] = middle
			}
			moved := ""
			if !strings.Contains(name, "%") && !strings.Contains(name, "minus") {
				moved = fmt.Sprintf("%+.1f%%", 100*(middle/first[c.each][name]-1))
			}
			t.Logf("  %-42s %9.1f  from %9.1f to %9.1f  %s", name, middle, all[name][0], all[name][len(all[name])-1], moved)
		}
	}
}

func underLoad(t *testing.T, tool string, beside neighbour) (rows []Row, seen map[string][]fakemodel.Seen, before float64) {
	t.Helper()
	r := &Recorder{Busy: Pressure, LongestWait: 4 * time.Minute, Log: t.Output()}
	before, _, err := r.calm(t.Context(), Pressure)
	if err != nil {
		t.Fatal(err)
	}
	if beside.share > 0 {
		ctx, stop := context.WithCancel(t.Context())
		load := exec.CommandContext(ctx, "docker", "run", "--rm", "--init", "--name", "aibench-load", "--network", "none", "--cpuset-cpus", strings.Join(beside.on, ","), sandbox.Image, "sh", "-c", fmt.Sprintf(stranger, len(beside.on), beside.share))
		if err := load.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := exec.Command("docker", "rm", "-f", "aibench-load").Run(); err != nil {
				t.Error(err)
			}
			stop()
			_ = load.Wait()
		}()
		time.Sleep(2 * time.Second)
	}
	usage := fakemodel.Usage{Input: 5, Output: 50}
	turns := slices.Repeat([]fakemodel.Turn{{WaitMS: 1000, Usage: usage, Blocks: []fakemodel.Block{{Type: "thinking", Text: strings.Repeat("one more thought ", 40), MS: 2000}, bash(tool)}}}, 3)
	turns = append(turns, fakemodel.Turn{WaitMS: 1000, Usage: usage, Blocks: []fakemodel.Block{{Type: "text", Text: "done", MS: 500}}})
	p := sessionPlan(t, "plan.toml")
	smaller(p, "understand-picocolors", "no-tool")
	o := realClient(t, p, fakemodel.Script{Turns: turns}, nil)
	o.Size.Runs = 5
	rec, err := o.Record(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := o.Plan.readStreams(rec, o.Out); err != nil {
		t.Fatal(err)
	}
	return rec.Sessions, o.seen, before
}

func timesOf(t *testing.T, row *Row, requests []fakemodel.Seen) map[string]float64 {
	t.Helper()
	if row.Status != Ended || row.Wait == nil || row.ModelMS == nil {
		t.Fatalf("%s %s, wait %v", row.Status, row.Detail, row.Wait)
	}
	first, thought, waited, spent, answered := 0.0, 0.0, 0.0, 0.0, 0.0
	for _, ask := range row.Trace.Requests {
		first += float64(*ask.FirstTokenMS)
		for _, block := range ask.Blocks {
			if block.ThinkingMS != nil {
				thought += float64(*block.ThinkingMS)
			}
		}
	}
	for _, one := range requests {
		if !one.Main {
			continue
		}
		waited += float64(one.Sent[0].From - one.At)
		answered += float64(one.Finished - one.At)
		for _, span := range one.Sent {
			if span.Type == "thinking" {
				spent += float64(span.To - span.From)
			}
		}
	}
	phases := row.Trace.Phases(row.WallMS)
	return map[string]float64{
		"1 ttft_ms": first, "2 thinking_duration_ms": thought, "3 duration_api_ms": float64(*row.ModelMS), "4 time in tools": float64(phases.ToolMS), "5 rest": float64(phases.RestMS),
		"6 total time": float64(row.WallMS), "7 ttft_ms minus the server's": first - waited, "7 thinking_duration_ms minus the server's": thought - spent,
		"7 duration_api_ms minus the server's":       float64(*row.ModelMS) - answered,
		"8 wait because of others, % of the session": float64(row.Wait.OthersUS) / 10 / float64(row.WallMS),
		"9 wait of any kind, % of the session":       float64(row.Wait.AnyUS) / 10 / float64(row.WallMS),
	}
}
