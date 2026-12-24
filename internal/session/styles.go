package session

import (
	"cmp"
	"maps"
	"math"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

// StylesFile says beside a published case whether the effect of a side changes with the way people ask.
const StylesFile = "styles.json"

const styleNote = "A second look, not a main question. Wordings belong to their job and jobs to their library, so libraries is all the evidence there is. A change with the style is only shown when the interval of a gap leaves out zero, and with many gaps one of twenty does so by luck."

// StyleReport has one entry for each comparison and metric.
type StyleReport struct {
	Note     string         `json:"note"`
	Sessions map[string]int `json:"sessions_by_style"`
	Effects  []StyleEffect  `json:"effects"`
}

// StyleEffect is the change of one side against another, for each style and between the styles.
type StyleEffect struct {
	Arm     string        `json:"arm"`
	Against string        `json:"against"`
	Metric  string        `json:"metric"`
	Styles  []StyleChange `json:"styles"`
	// Gaps compare the change under one style with the change under another one, inside the same libraries.
	Gaps []StyleGap `json:"gaps,omitempty"`
}

// StyleChange is the typical change with one style; the interval is missing below six libraries.
type StyleChange struct {
	Style     string        `json:"style"`
	Libraries int           `json:"libraries"`
	Jobs      int           `json:"jobs"`
	ChangePct *float64      `json:"change_pct"`
	CI95Pct   *[2]float64   `json:"ci95_pct"`
	Right     *result.Count `json:"right,omitempty"`
	RightRef  *result.Count `json:"right_against,omitempty"`
}

// StyleGap says how much larger the first change is than the second, in percent, over the libraries that have both.
type StyleGap struct {
	Style     string      `json:"style"`
	Than      string      `json:"than"`
	Libraries int         `json:"libraries"`
	GapPct    *float64    `json:"gap_pct"`
	CI95Pct   *[2]float64 `json:"ci95_pct"`
}

var styled = []struct {
	name string
	of   func(Measures) *float64
}{
	{"cost_usd", func(m Measures) *float64 { return m.CostUSD }},
	{"model_ms", func(m Measures) *float64 { return number(m.ModelMS) }},
	{"output_tokens", func(m Measures) *float64 { return new(float64(m.Output)) }},
	{"thinking_tokens", func(m Measures) *float64 { return new(float64(m.Thinking)) }},
}

func number(v *int64) *float64 {
	if v == nil {
		return nil
	}
	return new(float64(*v))
}

func byStyle(rows []Measures, pairs []manifest.Pair) *StyleReport {
	out := &StyleReport{Note: styleNote, Sessions: map[string]int{}, Effects: []StyleEffect{}}
	for _, row := range rows {
		if row.RequestStyle != "" {
			out.Sessions[row.RequestStyle]++
		}
	}
	if len(out.Sessions) == 0 {
		return nil
	}
	for _, pair := range pairs {
		for _, metric := range styled {
			effect, changes := StyleEffect{Arm: pair.Arm, Against: pair.Against, Metric: metric.name}, map[string]map[string]float64{}
			for _, style := range Styles {
				if out.Sessions[style] == 0 {
					continue
				}
				libraries, jobs := styleChange(rows, pair, style, metric.of)
				one := StyleChange{Style: style, Libraries: len(libraries), Jobs: jobs}
				one.ChangePct, one.CI95Pct = stats.Typical(sorted(libraries))
				if metric.name == styled[0].name {
					one.Right, one.RightRef = rightIn(rows, pair.Arm, style), rightIn(rows, pair.Against, style)
				}
				effect.Styles, changes[style] = append(effect.Styles, one), libraries
			}
			for i, first := range effect.Styles {
				for _, second := range effect.Styles[i+1:] {
					effect.Gaps = append(effect.Gaps, gap(first.Style, second.Style, changes))
				}
			}
			out.Effects = append(out.Effects, effect)
		}
	}
	return out
}

func gap(style, than string, changes map[string]map[string]float64) StyleGap {
	both := map[string]float64{}
	for library, change := range changes[style] {
		if other, ok := changes[than][library]; ok {
			both[library] = change - other
		}
	}
	out := StyleGap{Style: style, Than: than, Libraries: len(both)}
	out.GapPct, out.CI95Pct = stats.Typical(sorted(both))
	return out
}

func styleChange(rows []Measures, pair manifest.Pair, style string, of func(Measures) *float64) (libraries map[string]float64, jobs int) {
	type sides struct {
		library   string
		arm, base []float64
	}
	byJob := map[string]*sides{}
	for _, row := range rows {
		value := of(row)
		if row.RequestStyle != style || value == nil || (row.Arm != pair.Arm && row.Arm != pair.Against) {
			continue
		}
		job := byJob[row.Task]
		if job == nil {
			job = &sides{library: cmp.Or(row.Library, row.Task)}
			byJob[row.Task] = job
		}
		if row.Arm == pair.Arm {
			job.arm = append(job.arm, *value)
		} else {
			job.base = append(job.base, *value)
		}
	}
	logs := map[string][]float64{}
	for _, name := range slices.Sorted(maps.Keys(byJob)) {
		job := byJob[name]
		if len(job.arm) == 0 || len(job.base) == 0 || stats.Mean(job.arm) <= 0 || stats.Mean(job.base) <= 0 {
			continue
		}
		jobs++
		logs[job.library] = append(logs[job.library], math.Log(stats.Mean(job.arm)/stats.Mean(job.base)))
	}
	libraries = map[string]float64{}
	for library, all := range logs {
		libraries[library] = stats.Mean(all)
	}
	return libraries, jobs
}

func rightIn(rows []Measures, arm, style string) *result.Count {
	out := &result.Count{}
	for _, row := range rows {
		if row.Arm != arm || row.RequestStyle != style || row.Passed == nil {
			continue
		}
		out.Total++
		if *row.Passed {
			out.Passed++
		}
	}
	return out
}

func sorted(values map[string]float64) []float64 {
	out := []float64{}
	for _, v := range values {
		out = append(out, v)
	}
	slices.Sort(out)
	return out
}
