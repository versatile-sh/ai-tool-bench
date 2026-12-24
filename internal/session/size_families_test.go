package session

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
)

func TestTheCaseAsksWhatTheReadmeSays(t *testing.T) {
	p := realPlan(t)
	_, _, dir := publish(t, p, madeUp(t, p, p.Sizes["normal"]))
	c, err := manifest.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(c.Comparisons); n != 9 {
		t.Errorf("the README speaks of nine comparisons, there are %d", n)
	}
}

func TestTheReadmeShowsWhatTheSizesSay(t *testing.T) {
	raw, err := os.ReadFile("../../sessions/README.md")
	if err != nil {
		t.Fatal(err)
	}
	small, large := realPlan(t), realPlan(t)
	if err := large.Use(large.Models[1]); err != nil {
		t.Fatal(err)
	}
	more := large.Offers()
	for i, o := range small.Offers() {
		used := o.Tokens
		tokens := float64(used.Input+used.CacheWrite5m+used.CacheWrite1h+used.CacheRead+used.Output) / 1e6
		places := 0
		if tokens < 10 {
			places = 1
		}
		row := fmt.Sprintf("| %s | %d | %d | %.*f million | %.1f | $%.0f | $%.0f | $%.0f | $%.0f |",
			o.Name, o.Sessions, o.PerArm, places, tokens, o.Time.Hours(), o.ListUSD, o.MostUSD, more[i].ListUSD, more[i].MostUSD)
		if !strings.Contains(string(raw), row) {
			t.Errorf("the README does not have the line %s", row)
		}
	}
	jobs, libraries := map[int]int{}, map[string]int{}
	for _, task := range small.Queue {
		libraries[task.Repo]++
	}
	for _, n := range libraries {
		jobs[n]++
	}
	if len(small.Queue) != 41 || len(libraries) != 16 || jobs[3] != 9 || jobs[2] != 7 {
		t.Errorf("the README speaks of 41 jobs in 16 libraries, nine with three jobs and seven with two, and the plan has %d in %d, %v", len(small.Queue), len(libraries), jobs)
	}
}
