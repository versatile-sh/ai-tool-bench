package report

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

var quoted = regexp.MustCompile(`\b(\d+(?:,\d{3})*) of (?:the )?(\d+(?:,\d{3})*)|\b(\d+(?:,\d{3})*(?:\.\d+)?)(%?)`)

var notResults = map[string]string{
	"95%":    "the name of the interval",
	"98%":    "rounded in docs/INTERVALS.md",
	"30,000": "the longest text that an agent host shows",
	"10,000": "the random draws of the interval",
	"2,000":  "the characters that a preview shows",
	"1,024":  "bytes in one KB of the preview notice",
	"1,500":  "the shortest file of the calibration",
	"60,000": "the longest file of the calibration",
	"0.0005": "the sign test of 12 of 12 items",
	"0.0063": "the sign test of 11 of 12 items",
	"0.0386": "the sign test of 10 of 12 items",
	"100":    "comparisons after which nothing could be proven",
	"400":    "the characters that the calibration keeps",
	"0.05":   "the limit of the coin test",
	"0.025":  "the limit of the coin test at each look at a recording",
	"0.0167": "the limit of the coin test for each of three questions",
	"6%":     "the chance that five of five coins agree",
	"-20%":   "an example",
	"20%":    "an example",
	"40%":    "an example",
	"50%":    "an example",
	"5%":     "an example",
	"2%":     "an example",
	"1.27":   "the version of Go",
	"2.5":    "the false finds in 100 tests on one side of the sign test",
	"97.5%":  "the point of the Student t distribution for the interval",
	"8.2":    "the example of 270 and 247 of 279 links",

	"5 of 100":  "the false finds that one family of questions may have",
	"10 of 100": "the false finds that two families may have",
}

type known struct {
	percentages, numbers []float64
	counts               map[string]bool
}

func (k *known) collect(name string, value any) {
	switch v := value.(type) {
	case float64:
		k.numbers = append(k.numbers, math.Abs(v))
		if name == "pct" || strings.HasSuffix(name, "change_pct") || name == "published" || name == "recomputed" {
			k.percentages = append(k.percentages, math.Abs(v))
		}
	case []any:
		for _, one := range v {
			k.collect(name, one)
		}
	case map[string]any:
		for _, pair := range [][2]string{{"passed", "total"}, {"facts_kept", "facts_wanted"}, {"better", "n"}, {"worse", "n"}, {"equal", "n"}} {
			part, some := v[pair[0]].(float64)
			whole, all := v[pair[1]].(float64)
			if some && all {
				k.counts[fmt.Sprintf("%.0f of %.0f", part, whole)] = true
			}
		}
		for key, one := range v {
			if wanted, item := v["wanted"].(float64); item {
				k.counts[fmt.Sprintf("%v of %.0f", one, wanted)] = true
			}
			k.collect(key, one)
		}
	}
}

func matches(text string, values []float64) bool {
	_, digits, _ := strings.Cut(text, ".")
	want, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", ""), 64)
	if err != nil {
		return false
	}
	scale := math.Pow10(len(digits))
	for _, v := range values {
		if math.Abs(v-want) <= 0.5/scale+1e-9 {
			return true
		}
	}
	return false
}

func missing(sources []*known, text string) []string {
	k := known{counts: map[string]bool{}}
	for _, one := range sources {
		k.percentages, k.numbers = append(k.percentages, one.percentages...), append(k.numbers, one.numbers...)
		maps.Copy(k.counts, one.counts)
	}
	var absent []string
	for _, m := range quoted.FindAllStringSubmatch(text, -1) {
		plain := m[1] + " of " + m[2]
		plain = strings.ReplaceAll(plain, ",", "")
		switch {
		case notResults[m[0]] != "":
			continue
		case m[1] != "" && k.counts[plain]:
			continue
		case m[4] == "%" && matches(m[3], k.percentages):
			continue
		case m[1] == "" && m[4] == "" && (len(m[3]) < 3 || matches(m[3], k.numbers)):
			continue
		}
		absent = append(absent, m[0])
	}
	return absent
}

func read(t *testing.T) map[string]*known {
	t.Helper()
	files, err := filepath.Glob("../../results/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no published results: %v", err)
	}
	all := map[string]*known{}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			t.Fatal(err)
		}
		tool, _, _ := strings.Cut(strings.TrimSuffix(filepath.Base(file), ".json"), "-")
		for _, name := range []string{tool, ""} {
			if all[name] == nil {
				all[name] = &known{counts: map[string]bool{}}
			}
			all[name].collect("", value)
		}
	}
	return all
}

func about(all map[string]*known, text string) []*known {
	var found []*known
	for tool, k := range all {
		if tool != "" && strings.Contains(strings.ToLower(text), tool) {
			found = append(found, k)
		}
	}
	return found
}

var quotesAResult = regexp.MustCompile(`\[([^\]\n]*)\]\(([^)\s]*sessions/[a-z0-9-]+(?:-result/README\.md|/README\.md#the-result)) "([^"\n]+)"\)`)

func withoutQuoted(text, folder string) string {
	return quotesAResult.ReplaceAllStringFunc(text, func(link string) string {
		m := quotesAResult.FindStringSubmatch(link)
		page, _, _ := strings.Cut(m[2], "#")
		result, err := os.ReadFile(filepath.Join(folder, page))
		if err != nil || !strings.Contains(string(result), m[3]) {
			return link
		}
		for _, number := range quoted.FindAllString(m[1], -1) {
			if !slices.Contains(quoted.FindAllString(m[3], -1), number) {
				return link
			}
		}
		return ""
	})
}

func TestANumberQuotedFromAWrittenResultMustStandThere(t *testing.T) {
	folder := t.TempDir()
	if err := os.MkdirAll(filepath.Join(folder, "sessions/one-result"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "sessions/one-result/README.md"), []byte("It was 0.4% cheaper."), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(folder, "sessions/one"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "sessions/one/README.md"), []byte("It was 0.4% cheaper."), 0o600); err != nil {
		t.Fatal(err)
	}
	for link, taken := range map[string]bool{
		`[0.4% cheaper](sessions/one-result/README.md "was 0.4% cheaper")`:     true,
		`[0.9% cheaper](sessions/one-result/README.md "was 0.4% cheaper")`:     false,
		`[0.9% cheaper](sessions/one-result/README.md "was 0.9% cheaper")`:     false,
		`[0.4% cheaper](sessions/two-result/README.md "was 0.4% cheaper")`:     false,
		`[0.4% cheaper](sessions/one-result/README.md)`:                        false,
		`[0.4% cheaper](sessions/one/README.md#the-result "was 0.4% cheaper")`: true,
		`[0.9% cheaper](sessions/one/README.md#the-result "was 0.4% cheaper")`: false,
		`[0.4% cheaper](sessions/one/README.md#the-limit "was 0.4% cheaper")`:  false,
	} {
		if got := withoutQuoted(link, folder) == ""; got != taken {
			t.Errorf("%s: taken out %v, want %v", link, got, taken)
		}
	}
}

func TestEveryNumberOfTheDocumentsIsInTheResults(t *testing.T) {
	all := read(t)
	hidden := regexp.MustCompile("(?s)" + regexp.QuoteMeta(startMark) + ".*?" + regexp.QuoteMeta(endMark) +
		"|<!-- table: [a-z]+ -->.*?<!-- /table -->|```.*?```|`[^`\n]*`|\\]\\([^)]*\\)|<[^>]*>|https?://\\S+|SHA-256|\\d{4}-\\d{2}-\\d{2}|\\d+\\.\\d+\\.\\d+|\\d+(?:\\.\\d+)? GB")
	for _, file := range []string{"README.md", "docs/FINDINGS.md", "docs/METHOD.md", "docs/ADD-A-CASE.md"} {
		raw, err := os.ReadFile("../../" + file)
		if err != nil {
			t.Fatal(err)
		}
		text := hidden.ReplaceAllStringFunc(withoutQuoted(string(raw), filepath.Dir("../../"+file)), func(s string) string {
			return " " + strings.Repeat("\n", strings.Count(s, "\n"))
		})
		heading := ""
		for i, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "#") {
				heading = line
			}
			sources := about(all, strings.Split(string(raw), "\n")[i])
			if len(sources) == 0 {
				sources = about(all, heading)
			}
			if len(sources) == 0 {
				sources = []*known{all[""]}
			}
			for _, number := range missing(sources, line) {
				t.Errorf("%s:%d: %q is not in the results of the tools named there: %.150s", file, i+1, number, line)
			}
		}
	}
}

func TestTheCorrectedNumbersAreTheOnesInTheResults(t *testing.T) {
	raw, err := os.ReadFile("../../docs/CORRECTIONS.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile(`(?m)^\| \[([a-z-]+)\]\(\.\./results/[a-z-]+\.md\) \| (\S+) vs (\S+) \| (\d+) \| (-[\d.]+)% \| (-[\d.]+)% \|$`).FindAllStringSubmatch(string(raw), -1)
	if len(rows) != 18 {
		t.Fatalf("%d numbers were corrected, and 18 were announced", len(rows))
	}
	for _, row := range rows {
		file, err := os.ReadFile("../../results/" + row[1] + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var stored result.Result
		if err := json.Unmarshal(file, &stored); err != nil {
			t.Fatal(err)
		}
		at := slices.IndexFunc(stored.Comparisons, func(c result.Comparison) bool { return c.Arm == row[2] && c.Against == row[3] })
		if at < 0 {
			t.Errorf("%s: there is no comparison", row[0])
			continue
		}
		first := stored.Comparisons[at].Metrics[0].Value
		if first.Settled == nil || strconv.Itoa(first.Settled.Questions) != row[4] || first.VisiblePct == nil || fmt.Sprintf("%.1f", *first.VisiblePct) != row[6] {
			t.Errorf("%s: the result has %+v", row[0], first)
		}
		if row[5] == row[6] {
			t.Errorf("%s: nothing was corrected", row[0])
		}
	}
}

func TestAStaleNumberIsNoticed(t *testing.T) {
	k := &known{counts: map[string]bool{}}
	k.collect("", map[string]any{"facts_kept": 1832.0, "facts_wanted": 2188.0, "geomean_change_pct": -24.0, "ci95_pct": []any{-36.3, -11.2}, "tokens": 1233.0})
	for text, want := range map[string]int{
		"rtk saves 24.0%, about 24%, and shows 1,832 of 2,188 facts for 1,233 tokens": 0,
		"rtk saves 23.4%":         1,
		"it saves 36.3%":          1,
		"1,833 of 2,188 facts":    1,
		"it adds 1,226 tokens":    1,
		"it adds 738 tokens":      1,
		"a 95% interval, 3 times": 0,
	} {
		if got := missing([]*known{k}, text); len(got) != want {
			t.Errorf("%q: got %v want %d", text, got, want)
		}
	}
}
