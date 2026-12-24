package report

import (
	"fmt"
	"math"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const style = `
text{font:14px ui-sans-serif,system-ui,sans-serif;fill:#1f2328}.m{fill:#59636e;font-size:12px;font-weight:400}.h{font-weight:600}.s{fill:#fff;stroke:#d1d9e0}
.g{stroke:#d1d9e0}.z{stroke:#59636e}.b{fill:#1a7f37;stroke:#1a7f37}.n{fill:#8c959f;stroke:#8c959f}.o{fill:#cf222e;stroke:#cf222e}.u{fill:#fff;stroke:#1a7f37;stroke-width:2}
@media(prefers-color-scheme:dark){text{fill:#e6edf3}.m{fill:#9198a1}.s{fill:#0d1117;stroke:#30363d}.g{stroke:#30363d}.z{stroke:#9198a1}.b{fill:#3fb950;stroke:#3fb950}.n{fill:#7d8590;stroke:#7d8590}.o{fill:#f85149;stroke:#f85149}.u{fill:#0d1117;stroke:#3fb950}}
`

const (
	chartEdge = 16

	allWidth = 880
	allNames = 330
	allPlot  = 800
	allStep  = 26
	allLines = 10
	allTitle = "Typical change of each comparison with its 95% interval. Left of the line is less."

	mainWidth  = 860
	mainNames  = 262
	mainPlot   = 590
	mainChange = 676
	mainTop    = 104
	mainStep   = 30
	mainLines  = 6
	mainTitle  = "What each tool changes in the price of a whole job"
)

type scale struct{ low, high, step, left, right float64 }

func scaleOf(all []result.Paired, left, right, lines float64) scale {
	low, high := 0.0, 0.0
	for _, one := range all {
		if one.Effect == nil {
			continue
		}
		low, high = min(low, one.GeomeanChangePct), max(high, one.GeomeanChangePct)
		if ranged(one) {
			low = min(low, one.CI95Pct[0])
			if one.CI95Pct[1] < stats.MostPct {
				high = max(high, one.CI95Pct[1])
			}
		}
	}
	s := scale{step: 25, left: left, right: right}
	for high-low > lines*s.step {
		s.step *= 2
	}
	s.low, s.high = s.step*math.Floor(low/s.step), s.step*max(1, math.Ceil(high/s.step))
	return s
}

func ranged(one result.Paired) bool {
	return one.CI95Pct != nil && one.Independent >= stats.FewestItems
}

func (s scale) across(v float64) float64 {
	share := (min(s.high, v) - s.low) / (s.high - s.low)
	return s.left + float64(share*(s.right-s.left))
}

func (s scale) grid(top, bottom int) string {
	var out strings.Builder
	for v := s.low; v <= s.high; v += s.step {
		class, name, x := "g", fmt.Sprintf("%+.0f%%", v), s.across(v)
		if v == 0 {
			class, name = "z", "same"
		}
		fmt.Fprintf(&out, `<line class="%s" x1="%.1f" x2="%.1f" y1="%d" y2="%d"/>`, class, x, x, top+10, bottom)
		fmt.Fprintf(&out, `<text class="m" x="%.1f" y="%d" text-anchor="middle">%s</text>`, x, top, name)
	}
	return out.String()
}

func (s scale) mark(class string, one result.Paired, y int) string {
	if one.Effect == nil {
		return ""
	}
	bar := ""
	if ranged(one) {
		bar = fmt.Sprintf(`<line class="%s" stroke-width="3" stroke-linecap="round" x1="%.1f" x2="%.1f" y1="%d" y2="%d"/>`,
			class, s.across(one.CI95Pct[0]), s.across(one.CI95Pct[1]), y-5, y-5)
	}
	return bar + marker(class, s.across(one.GeomeanChangePct), y)
}

func marker(class string, x float64, y int) string {
	if class == "o" {
		return fmt.Sprintf(`<rect class="%s" x="%.1f" y="%.1f" width="9" height="9"/>`, class, x-4.5, float64(y)-9.5)
	}
	return fmt.Sprintf(`<circle class="%s" cx="%.1f" cy="%d" r="4.5"/>`, class, x, y-5)
}

func colour(c result.Comparison) string {
	switch {
	case c.State == result.CostsMore || c.State == result.SavesQualityLost || losses(c) != "":
		return "o"
	case c.State == result.SavesQualityHeld && doubts(c) == "":
		return "b"
	case c.State == result.SavesQualityHeld || c.State == result.SavesQualityNotProven || c.State == result.SavesQualityNotMeasured:
		return "u"
	default:
		return "n"
	}
}

func (j wholeJob) colour() string {
	switch group := j.group(); {
	case group == dearer || j.spoiled():
		return "o"
	case group == cheaper:
		return "b"
	case group == doubted:
		return "u"
	default:
		return "n"
	}
}

func (j wholeJob) rightJobs() string {
	if j.is.Quality == nil {
		return notMeasured
	}
	with, alone := j.is.Quality.Candidate.Count, j.is.Quality.Reference.Count
	if with.Total != alone.Total {
		return score(with) + " and " + score(alone)
	}
	return count(with.Passed) + " and " + score(alone)
}

func put(x, y int, class, text string) string {
	return fmt.Sprintf(`<text%s x="%d" y="%d">%s</text>`, classed(class), x, y, text)
}

func putRight(x, y int, class, text string) string {
	return fmt.Sprintf(`<text%s x="%d" y="%d" text-anchor="end">%s</text>`, classed(class), x, y, text)
}

func classed(name string) string {
	if name == "" {
		return ""
	}
	return ` class="` + name + `"`
}

func muted(text string) string {
	return ` <tspan class="m">` + text + "</tspan>"
}

func picture(title string, width, height int, body string) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" role="img" aria-label="%s">`, width, height, title) +
		"<title>" + title + "</title><style>" + style + "</style>" +
		fmt.Sprintf(`<rect class="s" x="0.5" y="0.5" width="%d" height="%d" rx="8"/>`, width-1, height-1) + body + "</svg>\n"
}

// MainChart has one row for each tool in a test of whole jobs: what it changes in the price of a job, and how many jobs were right.
func MainChart(index result.Index) string {
	var jobs []wholeJob
	var all []result.Paired
	for _, j := range wholeJobs(index) {
		if j.group() != elsewhere {
			jobs, all = append(jobs, j), append(all, j.is.Paired)
		}
	}
	s, bottom := scaleOf(all, mainNames, mainPlot, mainLines), mainTop+mainStep*len(jobs)
	var body strings.Builder
	body.WriteString(put(chartEdge, 28, "h", mainTitle))
	body.WriteString(put(chartEdge, 48, "m", "Mark: typical change against the same job without the tool. Bar: its 95% interval. The tools do different work, so this is no ranking."))
	body.WriteString(s.grid(mainTop-28, bottom-mainStep/2))
	body.WriteString(putRight(mainChange, mainTop-28, "m", "price") + putRight(mainWidth-chartEdge, mainTop-28, "m", "right, with and without"))
	for i, j := range jobs {
		y := mainTop + mainStep*i
		body.WriteString(put(chartEdge, y, "", attribute(tool(j.is))+muted(attribute(jobsOf(j.of)))))
		body.WriteString(s.mark(j.colour(), j.is.Paired, y) + putRight(mainChange, y, "", pct(j.is.GeomeanChangePct)))
		body.WriteString(putRight(mainWidth-chartEdge, y, "", j.rightJobs()))
	}
	for i, key := range [][2]string{
		{"b", "cheaper, and quality held on these jobs"}, {"o", "dearer, or quality got worse"},
		{"u", "cheaper, but quality is not proven"}, {"n", "no change in price proven"},
	} {
		x, y := chartEdge+i%2*mainWidth/2, bottom+16+20*(i/2)
		body.WriteString(marker(key[0], float64(x+6), y) + put(x+20, y-1, "m", key[1]))
	}
	return picture(mainTitle, mainWidth, bottom+52, body.String())
}

// Chart draws the typical change and the interval of every comparison as an SVG image.
func Chart(results []result.Result) string {
	var all []result.Paired
	for _, r := range results {
		for _, c := range r.Comparisons {
			_, s := drawn(c)
			all = append(all, s)
		}
	}
	s, y := scaleOf(all, allNames, allPlot, allLines), 62
	var body strings.Builder
	for _, r := range results {
		if len(r.Comparisons) == 0 {
			continue
		}
		metric, _ := deciding(r.Comparisons[0])
		body.WriteString(put(chartEdge, y, "h", attribute(r.ID)+muted(attribute(metric))))
		y += allStep
		for _, c := range r.Comparisons {
			part, one := drawn(c)
			change := noData
			if one.Effect != nil {
				change = pct(one.GeomeanChangePct)
			}
			body.WriteString(put(2*chartEdge, y, "", attribute(c.Arm)+" vs "+attribute(c.Against)+part))
			body.WriteString(s.mark(colour(c), one, y) + putRight(allWidth-chartEdge, y, "", change))
			y += allStep
		}
		y += 12
	}
	for i, line := range []string{
		"Checked items: only the jobs whose quality was checked, because the other jobs give a different answer.",
		"Mark: typical change. Bar: 95% interval. Green dot: saves, and quality held. Hollow dot: saves, but quality is not proven or not measured.",
		"Red square: quality got worse, information is missing, or it costs more. Grey dot: no saving proven, or no change.",
	} {
		body.WriteString(put(chartEdge, y+4+18*i, "m", line))
	}
	return picture(allTitle, allWidth, y+56, s.grid(24, y-20)+body.String())
}

func drawn(c result.Comparison) (part string, s result.Paired) {
	if apart(c) {
		_, s, _ = stats.Deciding(c)
		return ", checked items", s
	}
	_, s = deciding(c)
	return "", s
}
