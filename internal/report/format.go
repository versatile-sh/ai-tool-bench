package report

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
	"github.com/versatile-sh/ai-tool-bench/internal/stats"
)

const (
	notMeasured = "not measured"
	noData      = "no data"
	mostlyNone  = "none in most jobs"
	blank       = "-"
	inPercent   = " in percent"
)

func grouped(v float64) string {
	digits := strconv.FormatFloat(math.Abs(v), 'f', 0, 64)
	for at := len(digits) - 3; at > 0; at -= 3 {
		digits = digits[:at] + "," + digits[at:]
	}
	if math.Signbit(v) {
		return "-" + digits
	}
	return digits
}

func number(v float64) string {
	if math.Abs(v) >= 999.9995 {
		return grouped(v)
	}
	return strconv.FormatFloat(v, 'g', 6, 64)
}

func isShare(name string) bool { return strings.HasSuffix(name, inPercent) }

func amount(name string, total float64, items int) string {
	if items == 0 || !isShare(name) {
		return number(total)
	}
	return strconv.FormatFloat(total/float64(items), 'g', 4, 64)
}

func aboutShares(names []string, sentence string) string {
	if !slices.ContainsFunc(names, isShare) {
		return ""
	}
	return sentence
}

func count(n int) string {
	return number(float64(n))
}

func signed(v float64) string {
	if v <= 0 {
		return grouped(v)
	}
	return "+" + grouped(v)
}

func pct(v float64) string {
	if v == 0 {
		return "0.0%"
	}
	return fmt.Sprintf("%+.1f%%", v)
}

func span(ends [2]float64) string {
	high := pct(ends[1])
	if ends[1] >= stats.MostPct {
		high = "no upper limit"
	}
	return pct(ends[0]) + " to " + high
}

func points(v float64) string {
	return strings.TrimSuffix(pct(v), "%")
}

func score(c result.Count) string {
	return count(c.Passed) + " of " + count(c.Total)
}

func passed(p result.Pass) string {
	if p.Total == 0 {
		return notMeasured
	}
	if p.CI95Pct == nil {
		return fmt.Sprintf("%s (%.1f%%)", score(p.Count), p.Pct)
	}
	return fmt.Sprintf("%s (%.1f%%, interval %.1f%% to %.1f%%)", score(p.Count), p.Pct, p.CI95Pct[0], p.CI95Pct[1])
}

func probability(p float64) string {
	if p < 0.0001 {
		return "< 0.0001"
	}
	return fmt.Sprintf("%.4f", p)
}

func split(e *result.Effect) string {
	return fmt.Sprintf("%s / %s / %s", count(e.Better), count(e.Worse), count(e.Equal))
}

func table(header []string, rows [][]string) string {
	var out strings.Builder
	line := func(cells []string) {
		out.WriteString("| " + strings.Join(cells, " | ") + " |\n")
	}
	line(header)
	out.WriteString("|" + strings.Repeat("---|", len(header)) + "\n")
	for _, row := range rows {
		line(row)
	}
	return out.String()
}

func plain(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
}

func cell(text string) string {
	return strings.NewReplacer("|", "&#124;", "*", "&#42;").Replace(plain(text))
}

func attribute(text string) string {
	return strings.NewReplacer(`"`, "&quot;", "'", "&#x27;").Replace(plain(text))
}

func code(text string) string {
	fence := "```"
	for strings.Contains(text, fence) {
		fence += "`"
	}
	return fence + "text\n" + strings.TrimRight(text, "\n") + "\n" + fence
}

func capitalized(text string) string {
	if text == "" {
		return text
	}
	return strings.ToUpper(text[:1]) + strings.ToLower(text[1:])
}
