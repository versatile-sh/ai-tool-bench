// Command shortreplies decides by the rules of sessions/short-replies/README.md, over both published parts together.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/repo"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const (
	plain, ours = "no-tool", "short-replies"
	cost        = "cost in dollars"
	lower       = "lower"
	perSide     = 192
	secondLook  = 0.025
)

type row struct {
	Task         string   `json:"task"`
	Library      string   `json:"library"`
	Arm          string   `json:"arm"`
	Run          int      `json:"run"`
	Passed       bool     `json:"passed"`
	CheckBroken  bool     `json:"check_broken"`
	NothingFalse *bool    `json:"nothing_false"`
	CostUSD      *float64 `json:"cost_usd"`
	WorkingPct   *float64 `json:"working_pct"`
}

// Decision has the numbers of the first four rules; the fifth one is read from the saved streams.
type Decision struct {
	Right      result.Quality
	Cheaper    result.Paired
	Against    result.Paired
	FalsePlain int
	FalseOurs  int
	Tool       string
	Alone      result.Paired
	AloneIs    result.Quality
}

func main() {
	root, err := repo.Root()
	if err == nil {
		err = run(root, os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "stopped:", err)
		os.Exit(1)
	}
}

func run(root string, out io.Writer) error {
	rows := []row{}
	for _, name := range []string{"short-replies-questions", "short-replies-services"} {
		raw, err := os.ReadFile(filepath.Join(root, "cases", name, "measures.json"))
		if err != nil {
			return err
		}
		part := []row{}
		if err := json.Unmarshal(raw, &part); err != nil {
			return err
		}
		rows = append(rows, part...)
	}
	d, err := decide(rows)
	if err != nil {
		return err
	}
	d.write(out)
	return nil
}

func (r row) right() *bool {
	switch {
	case r.CheckBroken:
		return nil
	case r.WorkingPct != nil:
		return new(*r.WorkingPct == 100)
	}
	return new(r.Passed)
}

func (r row) family() string {
	if r.Library != "" {
		return r.Library
	}
	return r.Task
}

func decide(rows []row) (Decision, error) {
	type job struct {
		task string
		run  int
	}
	tool, sides, order := "", map[string]map[job]row{plain: {}, ours: {}}, []job{}
	for _, r := range rows {
		if sides[r.Arm] == nil && tool == "" {
			tool, sides[r.Arm] = r.Arm, map[job]row{}
		}
		side, at := sides[r.Arm], job{r.Task, r.Run}
		if _, twice := side[at]; side == nil || twice {
			return Decision{}, fmt.Errorf("%s of %s, run %d, is unknown or there twice", r.Arm, r.Task, r.Run)
		}
		side[at] = r
		if r.Arm == plain {
			order = append(order, at)
		}
	}
	if len(order) != perSide || len(rows) != 3*perSide {
		return Decision{}, fmt.Errorf("%d sessions, %d of them without a tool; only the complete recording of %d decides", len(rows), len(order), 3*perSide)
	}
	d, judged, others, alone := Decision{Tool: tool}, []stats.Judged{}, []stats.Judged{}, []stats.Used{}
	prices := map[string][]stats.Used{}
	for _, at := range order {
		p, mine, theirs := sides[plain][at], sides[ours][at], sides[tool][at]
		if p.right() == nil || mine.right() == nil || theirs.right() == nil {
			return Decision{}, fmt.Errorf("run %d of %s has no verdict", at.run, at.task)
		}
		judged = append(judged, stats.Judged{Job: at.task, Family: p.family(), Reference: p.right(), Candidate: mine.right()})
		others = append(others, stats.Judged{Job: at.task, Family: p.family(), Reference: p.right(), Candidate: theirs.right()})
		alone = append(alone, stats.Used{Job: at.task, Family: p.family(), Reference: p.CostUSD, Candidate: theirs.CostUSD})
		for _, against := range []string{plain, tool} {
			other := sides[against][at]
			if other.CostUSD == nil || mine.CostUSD == nil {
				return Decision{}, fmt.Errorf("run %d of %s has no price", at.run, at.task)
			}
			prices[against] = append(prices[against], stats.Used{Job: at.task, Family: p.family(), Reference: other.CostUSD, Candidate: mine.CostUSD})
		}
		d.FalsePlain += p.untrue()
		d.FalseOurs += mine.untrue()
	}
	d.Right = stats.OutcomeOfPairs(judged, stats.MarginPoints)
	d.Cheaper = stats.CompareRuns(prices[plain], lower, manifest.SmallestChange, false)
	d.Against = stats.CompareRuns(prices[tool], lower, manifest.SmallestChange, false)
	d.Alone = stats.CompareRuns(alone, lower, manifest.SmallestChange, false)
	d.AloneIs = stats.OutcomeOfPairs(others, stats.MarginPoints)
	if d.Cheaper.Effect == nil || d.Against.Effect == nil || d.Cheaper.CI95Pct == nil {
		return Decision{}, errors.New("too few jobs have a price")
	}
	return d, nil
}

func (r row) untrue() int {
	if r.NothingFalse != nil && !*r.NothingFalse {
		return 1
	}
	return 0
}

// Holds says for each of the first four rules whether it holds.
func (d Decision) Holds() [4]bool {
	return [4]bool{
		d.Right.Candidate.Passed >= d.Right.Reference.Passed && slices.Contains([]string{result.QualityHeld, result.QualityBetter}, d.Right.Verdict),
		d.Cheaper.CI95Pct[1] < 0 && d.Cheaper.SignTestP < 0.05,
		d.Against.GeomeanChangePct <= 0,
		d.FalseOurs <= d.FalsePlain,
	}
}

func (d Decision) write(out io.Writer) {
	for i, line := range []string{
		fmt.Sprintf("right jobs: %d of %d with our words, %d without; difference %+.1f points (%+.1f to %+.1f): %s", d.Right.Candidate.Passed, d.Right.Candidate.Total,
			d.Right.Reference.Passed, d.Right.DifferencePoints, d.Right.CI95Points[0], d.Right.CI95Points[1], d.Right.Verdict),
		fmt.Sprintf("%s against no tool: %+.1f%% (%+.1f%% to %+.1f%%), coin test %.4f", cost, d.Cheaper.GeomeanChangePct, d.Cheaper.CI95Pct[0], d.Cheaper.CI95Pct[1], d.Cheaper.SignTestP),
		fmt.Sprintf("%s against %s: %+.1f%%", cost, d.Tool, d.Against.GeomeanChangePct),
		fmt.Sprintf("answers with a false statement: %d with our words, %d without", d.FalseOurs, d.FalsePlain),
	} {
		says := "does not hold"
		if d.Holds()[i] {
			says = "holds"
		}
		fmt.Fprintf(out, "%d. %s. %s\n", i+1, line, says)
	}
	fmt.Fprintln(out, "5. The words arrived in every session of their side: read that from the saved sessions.")
	fmt.Fprintf(out, "%s against no tool, a question of its own: %s %+.1f%% (%+.1f%% to %+.1f%%), coin test %.4f: %s. Right jobs %d of %d with it, %d without; difference %+.1f points (%+.1f to %+.1f): %s\n",
		d.Tool, cost, d.Alone.GeomeanChangePct, d.Alone.CI95Pct[0], d.Alone.CI95Pct[1], d.Alone.SignTestP, d.priceAlone(),
		d.AloneIs.Candidate.Passed, d.AloneIs.Candidate.Total, d.AloneIs.Reference.Passed, d.AloneIs.DifferencePoints, d.AloneIs.CI95Points[0], d.AloneIs.CI95Points[1], d.AloneIs.Verdict)
}

func (d Decision) priceAlone() string {
	switch {
	case d.Alone.SignTestP >= secondLook:
		return "not proven"
	case d.Alone.Verdict == "improves":
		return "cheaper, proven"
	case d.Alone.Verdict == "worsens":
		return "dearer, proven"
	}
	return "not proven"
}
