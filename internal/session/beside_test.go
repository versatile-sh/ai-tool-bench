package session

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/versatile-sh/ai-tool-bench/internal/earlier"
)

func shellAgent(t *testing.T, agent string) *Recorder {
	t.Helper()
	if testing.Short() {
		t.Skip("needs containers")
	}
	r := recorder(t, newStage(), 1, 100)
	r.Engine, r.Offline = Containers, true
	r.Plan.Agent = agent + "\nprintf '%s\\n' '" + goodEnd + "'"
	r.Plan.CheckCommand = "sh -c 'cat /work/repo/*.txt; echo PASS job'"
	r.Plan.Queue[0].Dir, r.Plan.Queue[0].Checks = filepath.Join(r.Plan.Dir, "tasks", "t"), Checks{Works: []string{"job"}}
	write(t, filepath.Join(r.Plan.Queue[0].Dir, "check/check.sh"), "")
	return r
}

func checkSaid(t *testing.T, r *Recorder, row Row) (lines []string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(r.Out, row.CheckOutput))
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(raw)) {
		lines = append(lines, strings.TrimSpace(line))
	}
	return lines
}

func TestAProgramBesideTheAgentIsReadyFirstAndNeverSeesTheSignIn(t *testing.T) {
	t.Setenv("LICENCE", secret)
	r := shellAgent(t, `cd /work/repo
{ env | cut -d= -f1 | sed 's/^/agent /'; cat /tmp/up; ls /tmp; ps -e -o args | grep -c '[s]leep 1000'; } >agent.txt 2>&1
[ ! -e /work/beside ] || sed 's/=.*//; s/^/beside /' /work/beside >beside.txt
[ "$ARM" != two ] || : >/tmp/up`)
	for i := range r.Plan.Arms[1:] {
		r.Plan.Arms[i+1].Beside, r.Plan.Arms[i+1].Ready = "env >/work/beside\nsleep 2\necho it is up >/tmp/up\nexec sleep 1000", "grep -q up /tmp/up"
	}
	rec := record(t, r)
	for _, row := range rec.Sessions {
		said, alone := checkSaid(t, r, row), row.Arm == "none"
		if !row.Correct || row.WallMS >= 2000 {
			t.Errorf("%s: %s %s, %d ms", row.Arm, row.Status, row.Detail, row.WallMS)
		}
		if slices.Contains(said, "it is up") == alone || slices.Contains(said, "1") == alone || slices.Contains(said, "beside PATH") == alone {
			t.Errorf("%s: it runs beside the agent: %t\n%s", row.Arm, alone, strings.Join(said, "\n"))
		}
		if row.BesideGone != (row.Arm == "two") {
			t.Errorf("%s: it is gone at the end: %t", row.Arm, row.BesideGone)
		}
		if !slices.Contains(said, "agent LICENCE") || slices.Contains(said, "beside.log") {
			t.Errorf("%s: the agent has no sign-in, or it finds what the other program said:\n%s", row.Arm, strings.Join(said, "\n"))
		}
		for _, name := range []string{"beside LICENCE", "beside PROMPT", "beside MODEL", "beside AGENT", "beside BESIDE", "agent BESIDE", "agent READY", "agent ready"} {
			if slices.Contains(said, name) {
				t.Errorf("%s: %s", row.Arm, name)
			}
		}
	}
	if one, _ := rec.Commands.Get("one"); one.Beside == "" || one.Ready == "" {
		t.Errorf("the recording says %+v", one)
	}
}

func TestNoAgentStartsWithoutWhatRunsBesideIt(t *testing.T) {
	t.Parallel()
	r := shellAgent(t, "true")
	r.Plan.Arms = r.Plan.Arms[:1]
	r.Plan.Arms[0].Beside, r.Plan.Arms[0].Ready = "echo the port is taken; exec sleep 1000", "false"
	rec, err := r.Record(t.Context())
	if err == nil || !strings.Contains(err.Error(), "what runs beside the agent of none was not ready in time:\nthe port is taken") {
		t.Errorf("the error is %v", err)
	}
	if rec != nil && len(rec.Sessions) > 0 {
		t.Errorf("it gave the row %+v", rec.Sessions[0])
	}
}

func TestASessionReachesOnlyWhatThePlanNames(t *testing.T) {
	t.Setenv("LICENCE", secret)
	r := shellAgent(t, "curl -s -m 20 https://example.invalid/\ncurl -s -m 20 --noproxy '*' https://1.1.1.1/ && echo around >/work/repo/around.txt")
	r.Offline, r.Plan.Reach = false, []string{"127.0.0.1:9"}
	for _, row := range record(t, r).Sessions {
		if !row.Correct || slices.Contains(checkSaid(t, r, row), "around") {
			t.Errorf("%s: %s %s, or it found another way", row.Arm, row.Status, row.Detail)
		}
	}
	if _, rec := saved(t, r); !maps.Equal(rec.Starts[0].Refused, map[string]int{"example.invalid:443": 3}) {
		t.Errorf("the recording says that these were refused: %v", rec.Starts[0].Refused)
	}
}

func withAnEarlierSession(t *testing.T, r *Recorder) (keep func(files map[string]string)) {
	t.Helper()
	task := &r.Plan.Queue[0]
	task.Dir = filepath.Join(r.Plan.Dir, "tasks", "t")
	write(t, filepath.Join(task.Dir, "check/check.sh"), "")
	write(t, filepath.Join(task.Dir, earlier.File), "")
	return func(files map[string]string) {
		about := earlier.About{Model: r.Plan.Model, Agent: r.Plan.AgentRelease, Asked: earlier.Sum(nil), Files: map[string]string{}}
		for name, text := range files {
			write(t, filepath.Join(task.Dir, earlier.Folder, name), text)
			about.Files[name] = earlier.Sum([]byte(text))
		}
		raw, err := json.Marshal(about)
		if err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(task.Dir, earlier.Folder, earlier.Kept), string(raw))
	}
}

func TestAJobWaitsForItsEarlierSession(t *testing.T) {
	s := newStage()
	r := recorder(t, s, 1, 100)
	keep := withAnEarlierSession(t, r)
	refused := func(says string) {
		t.Helper()
		if _, err := r.Record(t.Context()); err == nil || !strings.Contains(err.Error(), says) || len(s.boxes) > 0 {
			t.Errorf("%v after %d kinds of containers, want %q", err, len(s.boxes), says)
		}
	}
	refused("the talk before the job t is not recorded yet")
	keep(map[string]string{"project/a.jsonl": "one"})
	write(t, filepath.Join(r.Plan.Queue[0].Dir, earlier.Folder, "project/a.jsonl"), "two")
	refused("project/a.jsonl is not a file that was recorded")
	keep(map[string]string{"project/a.jsonl": "one"})
	record(t, r)
}

func TestOnlyTheInstallationSeesTheEarlierSession(t *testing.T) {
	s := newStage()
	r := recorder(t, s, 1, 100)
	withAnEarlierSession(t, r)(map[string]string{"project/a.jsonl": "one"})
	folder := filepath.Join(r.Plan.Queue[0].Dir, earlier.Folder)
	r.Plan.Talk = "talk to it"
	record(t, r)
	if len(s.boxes["install"]) != 3 || len(s.boxes["agent"]) != 3 || len(s.boxes["check"]) == 0 {
		t.Fatalf("%d installations, %d agents, %d checks", len(s.boxes["install"]), len(s.boxes["agent"]), len(s.boxes["check"]))
	}
	for kind, boxes := range s.boxes {
		for _, box := range boxes {
			if own := kind == "install"; (box.Inputs[earlier.Folder] == folder) != own || (box.Env["TALK"] == "talk to it") != own || own && (box.Env["MODEL"] != "m" || box.Env["MAX_USD"] != "2.5" || box.Timeout < 10*time.Minute) {
				t.Errorf("the %s container gets %v and %v for %v", kind, box.Inputs, box.Env, box.Timeout)
			}
		}
	}
}

func TestAnotherEarlierSessionIsAnotherWorkAndTheSameCheck(t *testing.T) {
	r := recorder(t, newStage(), 1, 100)
	keep := withAnEarlierSession(t, r)
	hidden := filepath.Join(r.Plan.Queue[0].Dir, earlier.Folder, "project/a.jsonl")
	look := func() (work, whole, checks string) {
		p, err := r.Plan.prints()
		if err != nil {
			t.Fatal(err)
		}
		return p.work["t"], p.settings["t"], p.checks["t"]
	}
	keep(map[string]string{"project/a.jsonl": "one"})
	work, whole, checks := look()
	if err := os.Remove(hidden); err != nil {
		t.Fatal(err)
	}
	if again, all, _ := look(); again != work || all != whole {
		t.Error("the file that is not in Git changes the settings, so nobody else gets the same ones")
	}
	keep(map[string]string{"project/a.jsonl": "two"})
	if other, all, same := look(); other == work || all == whole || same != checks {
		t.Errorf("another earlier session: the same work %t, the same settings %t, the same checks %t", other == work, all == whole, same == checks)
	}
}
