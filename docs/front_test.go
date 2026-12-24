package docs

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestTheFrontPageSaysHowManyRoundsAreLeftOut(t *testing.T) {
	var index result.Index
	load(t, "results/index.json", &index)
	said, seen := map[string]int{}, 0
	for _, c := range index.Cases {
		said[c.ID] = c.LeftOut
	}
	for _, one := range everyRecording(t) {
		if rounds, shown := said[one.name]; shown {
			seen++
			if rounds != one.loaded {
				t.Errorf("%s: the front page says that %d rounds are left out, and the recording has %d", one.name, rounds, one.loaded)
			}
		}
	}
	if seen < 10 {
		t.Errorf("only %d recordings were compared", seen)
	}
}

func TestTheWrongAnswersAboutAPastedPageStandAmongThoseLeftOut(t *testing.T) {
	const sentence = "Nine more on every side are left out, because one side had loaded the library of its job from the internet. " +
		"[The only two wrong answers](docs/LIMITS.md#the-commands-of-the-agent-can-reach-the-internet) stood among them, one with Markdown and one without the tags."
	if !strings.Contains(text(t, "README.md"), sentence) {
		t.Fatalf("the front page no longer says: %s", sentence)
	}
	var recording struct {
		Tasks    map[string]struct{ Requests []asked }
		Sessions []struct {
			Task, Arm, Reply string
			Run              int
			Request          struct{ ID string }
			Internet         *struct{ Library bool }
		}
	}
	load(t, "cases/work-html-to-markdown/recording.json", &recording)
	left, sides := map[string]bool{}, map[string]string{}
	for _, one := range recording.Sessions {
		round := fmt.Sprint(one.Task, one.Run)
		left[round] = left[round] || one.Internet != nil && one.Internet.Library
	}
	for _, one := range recording.Sessions {
		for _, request := range recording.Tasks[one.Task].Requests {
			if request.ID == one.Request.ID {
				sides[blind.ID(one.Task, request.Text, one.Reply)] = fmt.Sprintf("%s, left out %t", one.Arm, left[fmt.Sprint(one.Task, one.Run)])
			}
		}
	}
	var read struct {
		Answers []struct {
			ID    string
			Right bool
		}
	}
	load(t, "sessions/readings/recorded/html-to-markdown.json", &read)
	var wrong []string
	for _, one := range read.Answers {
		if !one.Right {
			wrong = append(wrong, sides[one.ID])
		}
	}
	slices.Sort(wrong)
	rounds := 0
	for _, out := range left {
		if out {
			rounds++
		}
	}
	if want := []string{"markdown, left out true", "no-tags, left out true"}; rounds != 9 || !slices.Equal(wrong, want) {
		t.Errorf("%d rounds are left out, and the wrong answers are %q", rounds, wrong)
	}
}

func TestTheAgentReadsForLessThanHalfOfThePrice(t *testing.T) {
	if !strings.Contains(text(t, "README.md"), "[less than half of the price of a job](docs/TOKENS-AND-PRICE.md#where-the-price-of-a-job-goes)") {
		t.Fatal("the front page no longer says it")
	}
	_, table, _ := strings.Cut(text(t, "docs/TOKENS-AND-PRICE.md"), "<!-- table: parts -->")
	table, _, _ = strings.Cut(table, "<!-- /table -->")
	rows := regexp.MustCompile("(?m)^\\| `([\\w-]+)` \\| [^|]+ \\| \\d+ \\| (\\d+)% \\|").FindAllStringSubmatch(table, -1)
	if len(rows) < 5 {
		t.Fatalf("the table about the parts of a price has %d rows", len(rows))
	}
	for _, row := range rows {
		if share, err := strconv.Atoi(row[2]); err != nil || share >= 50 {
			t.Errorf("%s: what the agent reads is %s%% of the price", row[1], row[2])
		}
	}
}
