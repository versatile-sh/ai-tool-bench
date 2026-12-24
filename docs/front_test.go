package docs

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/engine"
	"github.com/versatile-sh/ai-tool-bench/internal/inputs"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// A reader copies this case. It has to run with nothing beside it but the two logs and the script.
func TestTheCaseOnTheFrontPageRuns(t *testing.T) {
	page := text(t, "README.md")
	_, rest, _ := strings.Cut(page, "```toml\n")
	file, after, found := strings.Cut(rest, "```\n")
	if !found {
		t.Fatal("the front page has no case")
	}
	folder := filepath.Join(t.TempDir(), "my-filter")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"case.toml": file, "my-filter.sh": "grep -o 'error E[0-9]*'\n",
		"build.log": "start\nerror E101 in a file\nerror E204 in another\n", "deploy.log": "copy\nerror E777 at the end\n",
	} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c, err := manifest.Load(folder)
	if err != nil {
		t.Fatal(err)
	}
	is, _, err := engine.Run(t.Context(), c)
	if err != nil {
		t.Fatal(err)
	}
	if len(is.Comparisons) != 1 || is.Comparisons[0].State != result.TooFew || !strings.Contains(after, `the answer is "too few to tell"`) {
		t.Errorf("the page says that two logs are too few to tell, and the case says %+v", is.Comparisons)
	}
}

// The image was measured with docker image ls, and the first build of the program in two empty folders, both on 2026-12-24.
func TestTheFrontPageSaysHowMuchDiskAllTestsTake(t *testing.T) {
	const image, build, gigabyte = 1_640_000_000, 200_000_000, 1_000_000_000
	cases, _ := casesAndRecordings(t)
	lists := []result.Ordered[result.Input]{}
	for _, c := range cases {
		if !c.Draft {
			lists = append(lists, c.Inputs)
		}
	}
	inputs.UseCache(t.TempDir())
	t.Cleanup(func() { inputs.UseCache("") })
	once, err := inputs.Needed(1, lists...)
	if err != nil || len(once.Unmeasured) > 0 {
		t.Fatal(err, once.Unmeasured)
	}
	want := fmt.Sprintf(
		"Keep %.0f GB of disk free for all tests: the downloads take %.1f GB, [a second copy of each](internal/inputs/twin.go) as much again, and the container image %.1f GB.",
		math.Ceil(float64(2*once.Together+image+build)/gigabyte), math.Ceil(float64(once.Together)*10/gigabyte)/10, math.Ceil(image*10.0/gigabyte)/10,
	)
	if !strings.Contains(text(t, "README.md"), want) {
		t.Errorf("the front page has to say: %s", want)
	}
}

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
	rows := regexp.MustCompile("(?m)^\\| `([\\w-]+)` \\| [^|]+ \\| \\d+ \\| (\\d+)% \\((\\d+)%\\) \\|").FindAllStringSubmatch(table, -1)
	if len(rows) < 5 {
		t.Fatalf("the table about the parts of a price has %d rows", len(rows))
	}
	for _, row := range rows {
		for _, pct := range row[2:] {
			if share, err := strconv.Atoi(pct); err != nil || share >= 50 {
				t.Errorf("%s: what the agent reads is %s%% of the price", row[1], pct)
			}
		}
	}
}
