package docs

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	reviewPage = "sessions/skills/code-review-and-quality/README.md"
	reviewTest = "skill-code-review-and-quality-haiku"
	reviewer   = "code-review-and-quality"
)

var (
	reviewed    = regexp.MustCompile(`(?s)<!-- table: (outcome|sides) -->\n(.*?)\n?<!-- /table -->`)
	reviewSides = []struct{ arm, name string }{{"no-skill", "The request alone"}, {"plain-sentence", "One plain sentence"}, {reviewer, "The skill"}}
)

type hits struct{ right, of int }

func (c hits) String() string {
	return fmt.Sprintf("%d of %d", c.right, c.of)
}

func reviewsOf(t *testing.T) map[string]map[string]hits {
	t.Helper()
	var is struct {
		Sessions []struct {
			Arm    string
			Passed bool
			Counts []struct {
				Name      string
				Right, Of int
			}
		}
	}
	load(t, "cases/"+reviewTest+"/recording.json", &is)
	out := map[string]map[string]hits{}
	for _, session := range is.Sessions {
		if out[session.Arm] == nil {
			out[session.Arm] = map[string]hits{}
		}
		add := func(name string, right, of int) {
			sum := out[session.Arm][name]
			out[session.Arm][name] = hits{sum.right + right, sum.of + of}
		}
		complete := 0
		if session.Passed {
			complete = 1
		}
		add("complete", complete, 1)
		for _, one := range session.Counts {
			add(one.Name, one.Right, one.Of)
		}
	}
	return out
}

func outcome(t *testing.T) string {
	t.Helper()
	found := paired(t, reviewTest, reviewer, "no-skill", "planted defects found in percent")
	price := paired(t, reviewTest, reviewer, "no-skill", "cost in dollars")
	if found.Verdict != "not proven" || price.Verdict != "worsens" {
		t.Errorf("the page says that nothing is proven but a higher price, and the verdicts are %q and %q", found.Verdict, price.Verdict)
	}
	reviews := reviewsOf(t)[reviewer]["complete"].of * len(reviewSides)
	return fmt.Sprintf("**Not proven, and dearer.** With the skill, a review names more of the planted defects in %d of the %d changes, fewer in %d, and as many in %d. The typical change is %s, with a range from %s to %s. The price of a review typically changed by %s, with a range from %s to %s. It rose in %d of the %d changes, and that is proven. [The whole result](../../../results/%s.md) has all %d reviews.",
		found.Better, found.Better+found.Worse+found.Equal, found.Worse, found.Equal, signed(found.GeomeanChangePct), signed(found.CI95Pct[0]), signed(found.CI95Pct[1]),
		signed(price.GeomeanChangePct), signed(price.CI95Pct[0]), signed(price.CI95Pct[1]), price.Worse, price.Better+price.Worse+price.Equal, reviewTest, reviews)
}

func sidesOfReviews(t *testing.T) string {
	t.Helper()
	var stored result.Result
	load(t, "results/"+reviewTest+".json", &stored)
	counts := reviewsOf(t)
	lines := []string{
		"| Side | Planted defects named | Reports that are right | Right places called wrong | Complete reviews | Average price of a review |",
		"|---|---:|---:|---:|---:|---:|",
	}
	for _, side := range reviewSides {
		all, price := counts[side.arm], 0.0
		for _, standing := range stored.Standings {
			if standing.Arm == side.arm {
				if is, ok := standing.Scores.Get("cost in dollars"); ok {
					price = is.Mean
				}
			}
		}
		if price == 0 {
			t.Errorf("the side %s has no price", side.arm)
		}
		lines = append(lines, fmt.Sprintf("| %s | %s | %s | %s | %s | $%.4f |", side.name, all["found"], all["right"], all["trapped"], all["complete"], price))
	}
	return strings.Join(lines, "\n")
}

func TestTheResultOfThePageAboutReviewsIsCounted(t *testing.T) {
	filled(t, []string{reviewPage}, reviewed, "<!-- table: %s -->\n", "\n<!-- /table -->", map[string]func(*testing.T) string{"outcome": outcome, "sides": sidesOfReviews})
}
