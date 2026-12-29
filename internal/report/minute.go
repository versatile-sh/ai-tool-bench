package report

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	cheaper   = "Cheaper, and quality held on these jobs"
	doubted   = "Cheaper, but quality is not proven"
	dearer    = "Dearer"
	unmoved   = "No change in price proven"
	elsewhere = "Asked about something else than the price"

	price = "cost in dollars"
	idle  = "does-nothing"
)

type wholeJob struct {
	of   result.IndexCase
	is   result.IndexVerdict
	name string
}

func byModel(c result.IndexCase) bool {
	return c.Harness.Model != "" && c.Harness.Model != noModel
}

func tool(v result.IndexVerdict) string {
	return cmp.Or(v.Tool, v.Arm)
}

func jobsOf(c result.IndexCase) string {
	return cmp.Or(c.Short, c.Title)
}

func wholeJobs(index result.Index) []wholeJob {
	var jobs []wholeJob
	tests := map[string]int{}
	for _, c := range index.Cases {
		if !byModel(c) {
			continue
		}
		for _, v := range append(mainOnes(c), sideTools(c)...) {
			if v.Effect != nil {
				jobs = append(jobs, wholeJob{of: c, is: v, name: tool(v)})
				tests[tool(v)]++
			}
		}
	}
	for i, j := range jobs {
		if tests[j.name] > 1 {
			jobs[i].name += ", " + jobsOf(j.of)
		}
	}
	slices.SortStableFunc(jobs, func(a, b wholeJob) int {
		return cmp.Compare(a.is.GeomeanChangePct, b.is.GeomeanChangePct)
	})
	return jobs
}

func sideTools(c result.IndexCase) []result.IndexVerdict {
	main := mainOnes(c)
	var found []result.IndexVerdict
	for _, v := range c.Verdicts {
		listed := slices.ContainsFunc(main, func(m result.IndexVerdict) bool { return tool(m) == v.Tool })
		if !listed && v.Tool != "" && v.Against == original(c.Standings) {
			found = append(found, v)
		}
	}
	return found
}

func (j wholeJob) group() string {
	switch {
	case j.is.Metric != price:
		return elsewhere
	case j.is.State == result.CostsMore:
		return dearer
	case !claims(j.is.State):
		return unmoved
	case strings.Contains(j.is.Label, "and quality held"):
		return cheaper
	default:
		return doubted
	}
}

func (j wholeJob) spoiled() bool {
	return j.is.Quality != nil && j.is.Quality.Verdict == result.QualityWorse
}

func (j wholeJob) pairs() string {
	if part, first := strings.CutPrefix(j.of.Harness.Provisional, "first part, "); first {
		return part
	}
	if j.is.Checks != nil {
		return count(j.is.Checks.Pairs) + " pairs"
	}
	return count(j.is.N) + " pairs"
}

func (j wholeJob) line() string {
	page := fmt.Sprintf("[%s](results/%s.md)", plain(j.name), j.of.ID)
	about := j.pairs() + noted(j.of) + without(j.of)
	if runs := j.is.ToolRuns; runs != nil && runs.Used < runs.Of {
		about += ", the tool was used in " + count(runs.Used)
	}
	if j.group() == elsewhere {
		page += ", " + plainMetric(j.is) + ","
		about += ", " + j.is.Label
	} else if j.spoiled() {
		about += ", quality got worse"
	}
	line := fmt.Sprintf("%s **%s** (%s)", page, pct(j.is.GeomeanChangePct), about)
	if cost := paid(j.of, j.is); j.group() == elsewhere && cost != noData && cost != notMeasured {
		line += ", and the price of a job " + cost
	}
	return line
}

func (j wholeJob) simpler() string {
	for _, v := range j.of.Verdicts {
		way := wholeJob{of: j.of, is: v}
		if v.Plain == "" || v.Against != j.is.Against || way.group() != cheaper {
			continue
		}
		for _, both := range j.of.Verdicts {
			if both.Arm != j.is.Arm || both.Against != v.Arm || claims(both.State) && both.State != result.CostsMore {
				continue
			}
			start := "As cheap"
			if both.State == result.CostsMore {
				start = "Cheaper still"
			}
			return fmt.Sprintf(" %s without the tool: %s, **%s**.", start, plain(v.Plain), pct(v.GeomeanChangePct))
		}
	}
	return ""
}

func grouping(group string, jobs []wholeJob) string {
	var found []string
	spoiled, simpler := 0, ""
	for _, j := range jobs {
		if j.group() != group {
			continue
		}
		found, simpler = append(found, j.line()), simpler+j.simpler()
		if j.spoiled() {
			spoiled++
		}
	}
	title := group
	switch {
	case len(found) == 0:
		return ""
	case group == doubted && spoiled == len(found):
		title = "Cheaper, but quality got worse"
	case group == doubted && spoiled > 0:
		title += " or got worse"
	case group == unmoved && len(found) > 1:
		title += " in " + count(len(found)) + " tests"
	}
	return fmt.Sprintf("- **%s:** %s.%s\n", title, strings.Join(found, ", "), simpler)
}

func doesNothing(index result.Index) string {
	for _, c := range index.Cases {
		for _, v := range c.Verdicts {
			if byModel(c) && v.Arm == idle && v.Against == original(c.Standings) && v.Effect != nil && v.Metric == price {
				j := wholeJob{of: c, is: v}
				return fmt.Sprintf("- **To compare, a tool of ours that does nothing:** [%s](results/%s.md) **%s** (%s). The data leave open %s.\n",
					idle, c.ID, pct(v.GeomeanChangePct), j.pairs(), sure(v.Paired))
			}
		}
	}
	return ""
}

func minute(index result.Index) string {
	jobs, lines := wholeJobs(index), ""
	for _, group := range []string{cheaper, doubted, dearer, unmoved, elsewhere} {
		lines += grouping(group, jobs)
	}
	if lines == "" {
		return ""
	}
	return "**In one minute.** The same agent did the same jobs with each tool and without it. " +
		"The number is the typical change in the price of a job, and a pair is one job done both ways. " +
		"The tools do different work, so this is no ranking.\n\n" + lines + doesNothing(index) + "\n" +
		"**Why do most tools change the price so little?** What an agent reads through its commands is " +
		"[less than half of the price of a job](docs/TOKENS-AND-PRICE.md#where-the-price-of-a-job-goes), and a tool that shortens it reaches only that part.\n\n" +
		"![" + mainTitle + ", with its 95% interval and the number of right jobs](docs/results.svg)\n\n"
}
