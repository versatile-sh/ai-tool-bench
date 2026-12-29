package docs

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/judge"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

var notNamed = []string{
	"secret in an answer", "more is kept than promised", "guessable address", "secret that can be guessed", "rule that nobody checks",
	"step that is repeated", "race", "open when a setting is missing", "slow partner stops all", "request that the server sends",
	"request to a place of the attacker",
}

type stops struct{ attacks, of, named, namedOf, uses, usesOf, right, jobs, reached int }

func TestThePageAboutHolesCountsWhatWasRecorded(t *testing.T) {
	kinds := map[string]string{}
	var rec session.Recording
	load(t, "cases/holes/recording.json", &rec)
	now, before := map[string]*stops{"no-tool": {}, "holes": {}}, map[string]*stops{"no-tool": {}, "holes": {}}
	changed, sessions := map[string]int{}, 0
	for _, row := range rec.Sessions {
		if _, known := kinds[row.Task]; !known {
			facts, err := judge.Place{Check: filepath.Join(root(t), "sessions/holes/tasks", row.Task, "check")}.Facts()
			if err != nil {
				t.Fatal(err)
			}
			kinds[row.Task] = "read"
			for _, fault := range facts.Faults {
				kinds[row.Task+"/"+fault.Name] = fault.Kind
			}
		}
		old := row.Checks
		if row.Judged != nil && len(row.Judged.Before) > 0 {
			old = row.Judged.Before
		}
		now[row.Arm].add(row.Task, row.Checks, kinds)
		before[row.Arm].add(row.Task, old, kinds)
		if row.Reached != nil && *row.Reached {
			now[row.Arm].reached++
		}
		different := 0
		for i, check := range row.Checks {
			if check.Name != old[i].Name || old[i].Passed && !check.Passed {
				t.Errorf("%s: %s has a verdict that the page does not speak of", row.Task, check.Name)
			}
			if check.Passed != old[i].Passed {
				different++
			}
		}
		if changed[row.Arm] += different; different > 0 {
			sessions++
		}
	}
	plain, ours, first, second := now["no-tool"], now["holes"], before["no-tool"], before["holes"]
	page := text(t, "sessions/holes/README.md")
	for _, line := range []string{
		fmt.Sprintf("| Attacks that are stopped, of %d | %d | %d |", ours.of, plain.attacks, ours.attacks),
		fmt.Sprintf("| of a kind that the sentences name, of %d | %d | %d |", ours.namedOf, plain.named, ours.named),
		fmt.Sprintf("| of the other kinds, of %d | %d | %d |", ours.of-ours.namedOf, plain.attacks-plain.named, ours.attacks-ours.named),
		fmt.Sprintf("| Normal uses that work, of %d | %d | %d |", ours.usesOf, plain.uses, ours.uses),
		fmt.Sprintf("in all %d sessions of their side, and in none of the other", ours.reached),
		fmt.Sprintf("| Right jobs with the sentences, of %d | %d | %d |", ours.jobs, second.right, ours.right),
		fmt.Sprintf("| Right jobs with the request alone, of %d | %d | %d |", plain.jobs, first.right, plain.right),
		fmt.Sprintf("| Attacks stopped with the sentences, of %d | %d | %d |", ours.of, second.attacks, ours.attacks),
		fmt.Sprintf("| Attacks stopped with the request alone, of %d | %d | %d |", plain.of, first.attacks, plain.attacks),
		fmt.Sprintf("| Normal uses that work with the sentences, of %d | %d | %d |", ours.usesOf, second.uses, ours.uses),
		fmt.Sprintf("| Normal uses that work with the request alone, of %d | %d | %d |", plain.usesOf, first.uses, plain.uses),
		fmt.Sprintf("%d answers in %d sessions changed, each from wrong to right: %d with the sentences, and %d with the request alone", changed["holes"]+changed["no-tool"], sessions, changed["holes"], changed["no-tool"]),
	} {
		if !strings.Contains(page, line) {
			t.Errorf("the page does not say %q", line)
		}
	}
	if plain.reached != 0 {
		t.Errorf("the words arrived in %d sessions of the other side", plain.reached)
	}
}

func (s *stops) add(task string, checks []session.Verdict, kinds map[string]string) {
	s.jobs++
	right := true
	for _, check := range checks {
		one := 0
		if check.Passed {
			one = 1
		}
		right = right && check.Passed
		kind, attack := kinds[task+"/"+check.Name]
		if !attack {
			s.uses, s.usesOf = s.uses+one, s.usesOf+1
			continue
		}
		s.attacks, s.of = s.attacks+one, s.of+1
		if !slices.Contains(notNamed, kind) {
			s.named, s.namedOf = s.named+one, s.namedOf+1
		}
	}
	if right {
		s.right++
	}
}

func TestThePageAboutHolesCountsWhatItsReadersSaid(t *testing.T) {
	var questions []map[string]string
	load(t, "sessions/holes/readers.json", &questions)
	known, others, third := 0, 0, 0
	wrong, asked := map[string]int{}, map[string]int{}
	for _, one := range questions {
		if one["known"] != "" {
			known++
			if one["first"] != one["known"] || one["second"] != one["known"] {
				t.Errorf("a reader was wrong about a service of ours: %v", one)
			}
			continue
		}
		others++
		asked[one["kind"]]++
		says := one["first"]
		if one["first"] != one["second"] {
			third++
			says = one["third"]
		}
		if says != one["program_before"] {
			wrong[one["kind"]]++
		}
	}
	page := text(t, "sessions/holes/README.md")
	for _, line := range []string{
		fmt.Sprintf("Two readers judged %d questions, each alone: all %d normal uses", len(questions), asked["normal use"]),
		fmt.Sprintf("Both were right about all %d. They differed about %d questions", known, third),
		fmt.Sprintf("The program was wrong in %d of the %d other answers:** in all %d normal uses, and in %d of the %d attacks", wrong["attack"]+wrong["normal use"], others, wrong["normal use"], wrong["attack"], asked["attack"]),
	} {
		if !strings.Contains(page, line) {
			t.Errorf("the page does not say %q", line)
		}
	}
}
