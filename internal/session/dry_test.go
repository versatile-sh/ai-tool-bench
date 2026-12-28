//go:build dry

package session

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/fakemodel"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const (
	mapPlan  = "map-session.toml"
	hookPlan = "skills/security-and-hardening/hook.toml"
)

func TestDryEverySideOfEveryJobStarts(t *testing.T) {
	for _, name := range []string{mapPlan, hookPlan} {
		p := sessionPlan(t, name)
		for _, task := range p.Queue {
			t.Run(name+"/"+task.ID, func(t *testing.T) {
				r := &Recorder{Plan: p, Engine: Containers, Fetch: inputs.Fetch}
				if err := r.Rehearse(t.Context(), task); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// askMap asks one question as long as the map is not ready, for five minutes at most; a map that fails ends at once.
func askMap(command string) fakemodel.Turn {
	block := bash("command -v graphify >/dev/null || { echo no' 'map here; exit 0; }; end=$(($(date +%s) + 300)); " +
		"until " + command + " >/tmp/answer 2>/tmp/why; do " +
		"grep -q 'not ready yet' /tmp/why || { echo MAP' 'FAILED; cat /tmp/why; exit 0; }; " +
		"[ $(date +%s) -lt $end ] || { echo MAP' 'NOT' 'READY AFTER 5 MINUTES; cat /tmp/why; exit 0; }; sleep 5; done; " +
		"head -40 /tmp/answer")
	block.Input["timeout"] = 360000
	return fakemodel.Turn{Usage: fakemodel.Usage{Input: 10, Output: 2}, Blocks: []fakemodel.Block{block}}
}

func fourQuestions(wait int) fakemodel.Script {
	turns := []fakemodel.Turn{}
	for i, command := range []string{
		"graphify callers forEachNSSProfile --depth 2", "graphify chain Run uninstallNSS",
		"graphify chain main installNSS", "graphify callers printHosts --depth 2",
	} {
		ask := askMap(command)
		ask.WaitMS = wait
		turns = append(turns, ask, talk1("Answer "+string(rune('1'+i))+"."))
	}
	return fakemodel.Script{Turns: turns}
}

func mapOffline(t *testing.T, wait int, jobs ...string) *offline {
	t.Helper()
	p := sessionPlan(t, mapPlan)
	queue := []Task{}
	for _, task := range p.Queue {
		for _, id := range jobs {
			if task.ID == id {
				queue = append(queue, task)
			}
		}
	}
	p.Queue = queue
	o := realClient(t, p, fourQuestions(wait), nil)
	p.Talk = "fakemodel /inputs/fake/script.json /work/log.jsonl " + p.Talk
	return o
}

const longestRecording = 15 * time.Minute

func dryRecord(t *testing.T, o *offline) *Recording {
	t.Helper()
	ctx, stop := context.WithTimeout(t.Context(), longestRecording)
	defer stop()
	rec, err := o.Record(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

func TestDryFourQuestionsInOneSessionWithTheMapAtTheFirst(t *testing.T) {
	o := mapOffline(t, 0, "mkcert-w1")
	rec := dryRecord(t, o)
	if len(rec.Sessions) != 2 {
		t.Fatalf("%d sessions: %s", len(rec.Sessions), o.log.String())
	}
	for _, row := range rec.Sessions {
		requests := o.main(row)
		if row.Status != Ended || row.Reply != "Answer 4." || row.Dialogue == nil || row.Dialogue.Turns != 4 || len(requests) != 8 {
			t.Fatalf("%s: %s %q %q, %d requests, %+v", row.Arm, row.Status, row.Detail, row.Reply, len(requests), row.Dialogue)
		}
		last := string(requests[len(requests)-1].Body)
		for _, red := range []string{"MAP FAILED", "MAP NOT READY"} {
			if at := strings.Index(last, red); at >= 0 {
				t.Fatalf("%s: %s", row.Arm, last[at:min(len(last), at+300)])
			}
		}
		ours := row.Arm == "setsuzoku"
		if got := strings.Contains(string(requests[0].Body), "This code has a map of its calls"); got != ours {
			t.Errorf("%s: the words of the map are there: %t", row.Arm, got)
		}
		for _, answered := range []string{"truststore_nss.go:", ".uninstallNSS()", ".installNSS()", "cert.go:"} {
			if ours && !strings.Contains(last, answered) {
				t.Errorf("%s: no answer of the map holds %q", row.Arm, answered)
			}
		}
		if ours == strings.Contains(last, "no map here") {
			t.Errorf("%s: the map is there: %t", row.Arm, !ours)
		}
		if ours {
			t.Logf("first answer says the map was not ready: %t", strings.Contains(string(requests[1].Body), "The map is not ready yet"))
		}
		t.Logf("%s: passed %t, %d verdicts, %q", row.Arm, row.Passed, len(row.Checks), row.Detail)
		for _, verdict := range row.Checks {
			if strings.HasSuffix(verdict.Name, "code unchanged") && !verdict.Passed {
				t.Errorf("%s: %s", row.Arm, verdict.Name)
			}
		}
	}
}

func TestDryTheSentenceReachesTheModelOnlyThroughTheHook(t *testing.T) {
	p := sessionPlan(t, hookPlan)
	smaller(p, "bus-stops")
	o := realClient(t, p, fakemodel.Script{Turns: []fakemodel.Turn{talk1("Done.")}}, nil)
	rec := dryRecord(t, o)
	if len(rec.Sessions) != 2 {
		t.Fatalf("%d sessions: %s", len(rec.Sessions), o.log.String())
	}
	for _, row := range rec.Sessions {
		requests := o.main(row)
		if row.Status != Ended || len(requests) == 0 {
			t.Fatalf("%s: %s %q", row.Arm, row.Status, row.Detail)
		}
		first, ours := string(requests[0].Body), row.Arm == "attacker-hook"
		if strings.Contains(first, "Think like an attacker") != ours || strings.Contains(first, "+attacker") != ours {
			t.Errorf("%s: the sentence or its mark is wrong", row.Arm)
		}
		if ours != (row.Reached != nil && *row.Reached) {
			t.Errorf("%s: reached says %v", row.Arm, row.Reached)
		}
	}
}

func TestDryTheLimitPaysOneRoundAndTheRestFollowsLater(t *testing.T) {
	o := mapOffline(t, 0, "mkcert-w1", "mkcert-w2")
	o.Size.MaxTotalUSD = float64(len(o.Plan.Arms)) * o.Plan.MaxSessionUSD
	rec, err := o.Record(t.Context())
	if !errors.Is(err, ErrBudget) || len(rec.Sessions) != 2 {
		t.Fatalf("%d sessions, %v", len(rec.Sessions), err)
	}
	first := rec.Sessions[0].Task
	o.Size.MaxTotalUSD = 40
	rec = dryRecord(t, o)
	if len(rec.Sessions) != 4 || rec.Sessions[0].Task != first || rec.Sessions[2].Task == first {
		t.Fatalf("%d sessions after going on", len(rec.Sessions))
	}
}

func TestDryAStoppedRecordingGoesOn(t *testing.T) {
	o := mapOffline(t, 4000, "mkcert-w1", "mkcert-w2")
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	o.Engine = func(ctx context.Context, box sandbox.Box, command string, line func(time.Duration, []byte)) (int, error) {
		if strings.Contains(command, startLine) {
			time.AfterFunc(8*time.Second, stop)
		}
		return o.run(ctx, box, command, line)
	}
	rec, err := o.Record(ctx)
	if err == nil {
		t.Fatal("nothing was stopped")
	}
	t.Logf("stopped with %d sessions kept: %v", len(rec.Sessions), err)
	o.Engine = o.run
	rec = dryRecord(t, o)
	seen := map[string]int{}
	for _, row := range rec.Sessions {
		seen[row.Task+" "+row.Arm]++
	}
	if len(seen) != 4 || len(rec.Comparable()) != 4 {
		t.Fatalf("%v, %d can be compared, %s", seen, len(rec.Comparable()), o.log.String())
	}
}
