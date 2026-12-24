package report

import (
	"fmt"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const style = `
text{font:14px ui-sans-serif,system-ui,sans-serif;fill:#1f2328}.m{fill:#59636e;font-size:12px}.h{font-weight:600}
.g{stroke:#d1d9e0}.z{stroke:#59636e}.b{fill:#0969da;stroke:#0969da}.n{fill:#8c959f;stroke:#8c959f}.o{fill:#bc4c00;stroke:#bc4c00}.u{fill:#fff;stroke:#0969da;stroke-width:2}
@media(prefers-color-scheme:dark){text{fill:#e6edf3}.m{fill:#9198a1}.g{stroke:#30363d}.z{stroke:#9198a1}.b{fill:#58a6ff;stroke:#58a6ff}.n{fill:#7d8590;stroke:#7d8590}.o{fill:#db6d28;stroke:#db6d28}.u{fill:#0d1117;stroke:#58a6ff}}
`

const (
	chartLeft  = 330
	chartWidth = 880
	chartStep  = 26
	chartLow   = -100
	chartHigh  = 20
)

func across(v float64) float64 {
	share := (min(chartHigh, max(chartLow, v)) - chartLow) / (chartHigh - chartLow)
	return chartLeft + float64(share*(chartWidth-chartLeft-80))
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

// Chart draws the typical change and the interval of every comparison as an SVG image.
func Chart(results []result.Result) string {
	var body, grid strings.Builder
	y := 62
	for _, r := range results {
		if len(r.Comparisons) == 0 {
			continue
		}
		metric, _ := deciding(r.Comparisons[0])
		fmt.Fprintf(&body, `<text class="h" x="16" y="%d">%s</text>`, y, attribute(r.ID))
		fmt.Fprintf(&body, `<text class="m" x="%d" y="%d" text-anchor="end">%s</text>`, chartWidth-16, y, attribute(metric))
		y += chartStep
		for _, c := range r.Comparisons {
			_, s := deciding(c)
			change, part := noData, ""
			if apart(c) {
				_, s, _ = stats.Deciding(c)
				part = ", checked items"
			}
			fmt.Fprintf(&body, `<text x="32" y="%d">%s vs %s%s</text>`, y, attribute(c.Arm), attribute(c.Against), part)
			if s.Effect != nil {
				change = pct(s.GeomeanChangePct)
				class := colour(c)
				if s.CI95Pct != nil && s.Independent >= stats.FewestItems {
					fmt.Fprintf(&body, `<line class="%s" stroke-width="3" stroke-linecap="round" x1="%.1f" x2="%.1f" y1="%d" y2="%d"/>`,
						class, across(s.CI95Pct[0]), across(s.CI95Pct[1]), y-5, y-5)
				}
				fmt.Fprintf(&body, `<circle class="%s" cx="%.1f" cy="%d" r="6"/>`, class, across(s.GeomeanChangePct), y-5)
			}
			fmt.Fprintf(&body, `<text x="%d" y="%d" text-anchor="end">%s</text>`, chartWidth-16, y, change)
			y += chartStep
		}
		y += 12
	}
	for v := chartLow; v <= chartHigh; v += 20 {
		class, name, x := "g", fmt.Sprintf("%+d%%", v), across(float64(v))
		if v == 0 {
			class, name = "z", "same"
		}
		fmt.Fprintf(&grid, `<line class="%s" x1="%.1f" x2="%.1f" y1="34" y2="%d"/>`, class, x, x, y-20)
		fmt.Fprintf(&grid, `<text class="m" x="%.1f" y="24" text-anchor="middle">%s</text>`, x, name)
	}
	const title = "Typical change of each comparison with its 95% interval. Left of the line is less."
	foot := []string{
		"Checked items: only the jobs whose quality was checked, because the other jobs give a different answer.",
		"Dot: typical change. Bar: 95% interval. Full blue: saves, and quality held. Hollow blue: saves, but quality is not proven or not measured.",
		"Orange: quality got worse, information is missing, or it costs more. Grey: no saving proven, or no change.",
	}
	for i, line := range foot {
		fmt.Fprintf(&body, `<text class="m" x="16" y="%d">%s</text>`, y+4+18*i, line)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" role="img" aria-label="%s">`, chartWidth, y+56, title) +
		"<title>" + title + "</title><style>" + style + "</style>" + grid.String() + body.String() + "</svg>\n"
}
