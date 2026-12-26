package docs

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/ceiling"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

const oneOf = 4

func acting(t *testing.T) []ceiling.Acting {
	t.Helper()
	var stored []ceiling.Acting
	load(t, ceiling.ActsFile, &stored)
	return stored
}

func overAll(t *testing.T) (sum ceiling.Acting) {
	t.Helper()
	sum = ceiling.NewActing("", "")
	for _, one := range acting(t) {
		sum.Sessions, sum.Lines, sum.Alone = sum.Sessions+one.Sessions, sum.Lines+one.Lines, sum.Alone+one.Alone
		for i, way := range one.Ways {
			is := &sum.Ways[i]
			if is.Way != way.Way {
				t.Fatalf("%s has other ways now, so count it again with: go run ./cmd/acts", one.Case)
			}
			is.AloneSessions, is.Alone, is.AloneChars = is.AloneSessions+way.AloneSessions, is.Alone+way.Alone, is.AloneChars+way.AloneChars
			is.JoinedSessions, is.Joined, is.JoinedChars = is.JoinedSessions+way.JoinedSessions, is.Joined+way.Joined, is.JoinedChars+way.JoinedChars
			is.ShortSessions, is.Short, is.Other = is.ShortSessions+way.ShortSessions, is.Short+way.Short, is.Other+way.Other
		}
	}
	return sum
}

func whole(n int) string {
	text := fmt.Sprint(n)
	for at := len(text) - 3; at > 0; at -= 3 {
		text = text[:at] + "," + text[at:]
	}
	return text
}

func actsTable(t *testing.T) string {
	t.Helper()
	sum := overAll(t)
	out := []string{
		"| Command | Sessions where it acts | Characters that it takes off there | Sessions with the plain command beside others | Characters there, at most | Sessions where Claude writes a shorter form itself |",
		"|---|---|---|---|---|---|",
	}
	for i, way := range ceiling.Ways {
		is, name := sum.Ways[i], "`"+way.Command+"`"
		less := -paired(t, way.Test, way.Arm, "raw", "tokens").GeomeanChangePct / 100
		off := func(chars int) string { return whole(int(less * float64(chars))) }
		if way.Waits != "" {
			name += " (" + way.Waits + ")"
		}
		out = append(out, fmt.Sprintf("| %s | %d | %s | %d | %s | %d |", name, is.AloneSessions, off(is.AloneChars), is.JoinedSessions, off(is.JoinedChars), is.ShortSessions))
	}
	return strings.Join(out, "\n")
}

func directTable(t *testing.T) string {
	t.Helper()
	out := []string{"| Command | In usual jobs | In the recording with the most |", "|---|---|---|"}
	for i, way := range ceiling.Ways {
		all, usual := []share{}, ""
		for _, one := range acting(t) {
			is := share{way.Command, one.Case, one.Ways[i].DirectSessions, one.Sessions}
			all = append(all, is)
			if one.Case == "agent-sessions" {
				usual = fmt.Sprintf("%d of %d", is.acts, is.sessions)
			}
		}
		most := slices.MaxFunc(all, func(a, b share) int { return cmp.Compare(a.acts*b.sessions, b.acts*a.sessions) })
		name := "`" + way.Command + "`"
		if way.Waits != "" {
			name += " (" + way.Waits + ")"
		}
		if most.acts > 0 {
			out = append(out, fmt.Sprintf("| %s | %s | %d of %d, `%s` |", name, usual, most.acts, most.sessions, most.recording))
		}
	}
	return strings.Join(out, "\n")
}

type share struct {
	way, recording string
	acts, sessions int
}

func best(t *testing.T, proven bool) share {
	t.Helper()
	all := []share{}
	for _, one := range acting(t) {
		for i, way := range one.Ways {
			if (ceiling.Ways[i].Waits == "") == proven {
				all = append(all, share{ceiling.Ways[i].Command, one.Case, way.AloneSessions, one.Sessions})
			}
		}
	}
	return slices.MaxFunc(all, func(a, b share) int { return cmp.Compare(a.acts*b.sessions, b.acts*a.sessions) })
}

func (s share) words() string {
	return fmt.Sprintf("`%s` in %d of %d sessions of `%s`", s.way, s.acts, s.sessions, s.recording)
}

func actsVerdict(t *testing.T) string {
	t.Helper()
	if is := best(t, true); is.acts*oneOf >= is.sessions {
		return "One of them reaches the number, so a recording is worth its price."
	}
	return "None of them reaches the number, so nobody records these jobs."
}

func shortest(name string) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		sum := overAll(t)
		is := sum.Ways[slices.IndexFunc(sum.Ways, func(w ceiling.Acted) bool { return w.Way == name })]
		return fmt.Sprintf("%d of %d", is.Short, is.Short+is.Alone+is.Joined+is.Other)
	}
}

func bestAct(proven bool) func(*testing.T) string {
	return func(t *testing.T) string {
		t.Helper()
		return best(t, proven).words()
	}
}

func actSessions(t *testing.T) string {
	t.Helper()
	return whole(overAll(t).Sessions)
}

func actLines(t *testing.T) string {
	t.Helper()
	return whole(overAll(t).Lines)
}

func aloneLines(t *testing.T) string {
	t.Helper()
	return whole(overAll(t).Alone)
}

func reasonOf(t *testing.T, test, arm string) string {
	t.Helper()
	var stored result.Best
	load(t, "results/best.json", &stored)
	for _, choice := range slices.Concat(stored.Choices, stored.Plain) {
		if choice.Test == test && choice.Side == arm {
			return choice.Reason
		}
	}
	t.Fatalf("best.json has no line for %s in %s", arm, test)
	return ""
}

func TestTheWrapperIsCountedInEveryPublishedRecording(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(root(t), "cases", "*", "recording.json"))
	if err != nil {
		t.Fatal(err)
	}
	want, got := map[string]int{}, map[string]int{}
	side := map[string]string{}
	for _, one := range acting(t) {
		got[one.Case], side[one.Case] = one.Sessions, one.Side
	}
	for _, path := range paths {
		name := filepath.Base(filepath.Dir(path))
		if strings.HasSuffix(name, "-with-withdrawn") {
			continue
		}
		var rec session.Recording
		load(t, "cases/"+name+"/recording.json", &rec)
		want[name] = 0
		for _, row := range rec.Comparable() {
			if row.Arm == side[name] {
				want[name]++
			}
		}
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("the count has %v and the recordings have %v; count again with: go run ./cmd/acts", got, want)
	}
}

func TestEveryWayOfTheWrapperSaysWhatItsTestSays(t *testing.T) {
	for _, way := range ceiling.Ways {
		is := paired(t, way.Test, way.Arm, "raw", "tokens")
		if is.GeomeanChangePct >= 0 {
			t.Errorf("%s is not shorter in %s", way.Name, way.Test)
		}
		if reason := reasonOf(t, way.Test, way.Arm); (way.Waits == "") != slices.Contains([]string{result.Candidate, result.JobsNotHeld, result.Proven}, reason) {
			t.Errorf("%s waits with %q, and best.json says %q", way.Name, way.Waits, reason)
		}
	}
}
