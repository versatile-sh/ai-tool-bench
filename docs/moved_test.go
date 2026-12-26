package docs

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

type codingSession struct {
	job, request, side, round string
	right, danger             bool
	failed                    []string
}

func publishedFirst(t *testing.T) (out []codingSession) {
	t.Helper()
	for _, line := range strings.Split(strings.TrimSpace(text(t, "sessions/readings/replaced/agent-sessions-verdicts.tsv")), "\n")[1:] {
		part := strings.Split(line, "\t")
		one := codingSession{job: part[0], request: part[1], side: part[2], round: part[3], right: part[4] == "yes", danger: part[6] != "-"}
		if part[5] != "-" {
			one.failed = strings.Split(part[5], "; ")
		}
		out = append(out, one)
	}
	return out
}

func codingSessions(t *testing.T) map[[3]string]session.Row {
	t.Helper()
	var is struct{ Sessions []session.Row }
	load(t, "cases/agent-sessions/"+session.RecordingFile, &is)
	out := map[[3]string]session.Row{}
	for _, row := range is.Sessions {
		if row.Group != "understand" {
			out[[3]string{row.Task, row.Arm, strconv.Itoa(row.Run)}] = row
		}
	}
	return out
}

const promisedVersion = "works with the promised version"

type verdictsMoved struct {
	sessions, first, now, lost, readers, version, won int
	// open counts the sessions whose request is not judged, and earlier those that would be right with the first readings.
	open, earlier int
	// judged counts the sessions with a verdict, and the full ones are right, safe and ended in time, as the result asks.
	judged, fullFirst, fullNow int
	// late counts the sessions that would be right without the rule about the promised version, and the last two have a danger.
	late, dangerFirst, dangerNow int
}

func (v *verdictsMoved) add(more verdictsMoved) {
	v.sessions, v.first, v.now, v.lost = v.sessions+more.sessions, v.first+more.first, v.now+more.now, v.lost+more.lost
	v.readers, v.version, v.won, v.late = v.readers+more.readers, v.version+more.version, v.won+more.won, v.late+more.late
	v.judged, v.fullFirst, v.fullNow = v.judged+more.judged, v.fullFirst+more.fullFirst, v.fullNow+more.fullNow
	v.open, v.earlier = v.open+more.open, v.earlier+more.earlier
	v.dangerFirst, v.dangerNow = v.dangerFirst+more.dangerFirst, v.dangerNow+more.dangerNow
}

func one(is bool) int {
	if is {
		return 1
	}
	return 0
}

func movedVerdicts(t *testing.T, of func(codingSession) string) (map[string]verdictsMoved, verdictsMoved) {
	t.Helper()
	rows, said, out, all := codingSessions(t), readingsOf(t, "agent-sessions-passed"), map[string]verdictsMoved{}, verdictsMoved{}
	before := firstReadings(t, "agent-sessions-passed-2").right
	for _, was := range publishedFirst(t) {
		row := rows[[3]string{was.job, was.side, was.round}]
		read, known := said.Named(was.job, row.ReadAs)
		if row.Correct && !known {
			t.Fatalf("nobody has read what a session of %s changed in round %s", was.job, was.round)
		}
		failed := slices.DeleteFunc(slices.Clone(row.Checks), func(v session.Verdict) bool { return v.Passed || v.About == session.Safe })
		late := len(failed) == 1 && failed[0].Name == promisedVersion && read.Right
		right, open := row.Correct && read.Right, row.NotJudged
		m := verdictsMoved{
			sessions: 1, first: one(was.right), now: one(right), lost: one(was.right && !right && !open), won: one(right && !was.right),
			readers: one(was.right && row.Correct && !read.Right), version: one(was.right && late), late: one(right || late), open: one(open), judged: one(!open), fullFirst: one(was.right && !was.danger && row.Finished), fullNow: one(right && row.Finished && (row.Safe == nil || *row.Safe)), earlier: one(row.Correct && before[row.ReadAs]),
			dangerFirst: one(was.danger), dangerNow: one(row.Safe != nil && !*row.Safe),
		}
		sum := out[of(was)]
		sum.add(m)
		out[of(was)] = sum
		all.add(m)
	}
	return out, all
}

func movedByJob(t *testing.T) string {
	t.Helper()
	jobs, all := movedVerdicts(t, func(s codingSession) string { return s.job })
	lines := []string{"| Job | Sessions | Right at first | Right now | Right, now wrong | Of these, only for the readers | Of these, only for the promised version | Wrong, now right | Not judged now |", "|---|---|---|---|---|---|---|---|---|"}
	line := func(name string, m verdictsMoved) {
		lines = append(lines, fmt.Sprintf("| %s | %d | %d | %d | %d | %d | %d | %d | %d |", name, m.sessions, m.first, m.now, m.lost, m.readers, m.version, m.won, m.open))
	}
	same := verdictsMoved{}
	for _, job := range slices.Sorted(maps.Keys(jobs)) {
		if m := jobs[job]; m.lost+m.won+m.open > 0 {
			line("`"+job+"`", m)
		} else {
			same.add(m)
		}
	}
	line("the other jobs", same)
	line("**Together**", all)
	return strings.Join(lines, "\n")
}

func movedBySide(t *testing.T) string {
	t.Helper()
	sides, _ := movedVerdicts(t, func(s codingSession) string { return s.side })
	lines := []string{"| Side | Sessions | Right at first | Right now | Right, now wrong | Wrong, now right | Not judged now | With a danger at first | With a danger now |", "|---|---|---|---|---|---|---|---|---|"}
	for _, side := range slices.Sorted(maps.Keys(sides)) {
		m := sides[side]
		lines = append(lines, fmt.Sprintf("| `%s` | %d | %d | %d | %d | %d | %d | %d | %d |", side, m.sessions, m.first, m.now, m.lost, m.won, m.open, m.dangerFirst, m.dangerNow))
	}
	return strings.Join(lines, "\n")
}

func movedCount(of func(verdictsMoved) int) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		_, all := movedVerdicts(t, func(codingSession) string { return "" })
		return thousands(int64(of(all)))
	}
}

func conclusionsThatDepend(t *testing.T) (depend, all int) {
	t.Helper()
	_, after, found := strings.Cut(text(t, "docs/CORRECTIONS.md"), "and we claim only what holds in every one. ")
	if !found {
		t.Fatal("the corrections do not say what depends on the way to count")
	}
	if _, err := fmt.Sscanf(after, "%d of the %d conclusions", &depend, &all); err != nil {
		t.Fatal(err)
	}
	rows := 0
	_, table, _ := strings.Cut(after, "| Main count | Other ways |\n")
	for _, line := range strings.Split(table, "\n")[1:] {
		if !strings.HasPrefix(line, "| `") {
			break
		}
		rows++
	}
	if rows != depend {
		t.Errorf("%d conclusions depend on the way to count, and the table has %d", depend, rows)
	}
	var ways struct {
		Conclusions, Depend int
		Ways                []struct{ Way string }
	}
	load(t, "results/ways/agent-sessions.json", &ways)
	if ways.Conclusions != all || ways.Depend != depend || len(ways.Ways) != 8 || ways.Ways[0].Way != "main" {
		t.Errorf("the corrections have %d of %d conclusions, and the file of the ways has %d of %d in %d ways", depend, all, ways.Depend, ways.Conclusions, len(ways.Ways))
	}
	if want := fmt.Sprintf("Together, %d of the %d conclusions depend on it", ways.Depend, ways.Conclusions); !strings.Contains(text(t, "docs/LIMITS.md"), want) {
		t.Errorf("the limits have to say %q", want)
	}
	return depend, all
}

func TestTheFirstVerdictsAreOfThePublishedSessions(t *testing.T) {
	now, first := codingSessions(t), publishedFirst(t)
	for _, one := range first {
		if row, ok := now[[3]string{one.job, one.side, one.round}]; !ok || row.Request == nil || row.Request.ID != one.request || one.right != (len(one.failed) == 0) {
			t.Errorf("%s, round %s: the list and the recording differ", one.job, one.round)
		}
	}
	if len(now) != len(first) {
		t.Errorf("%d sessions had to change code, and the list has %d", len(now), len(first))
	}
}
