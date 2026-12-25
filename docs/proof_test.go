package docs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var proved = []string{
	"AGENTS.md",
	"docs/ADD-A-CASE.md",
	"docs/ADD-A-JOB.md",
	"docs/CHANGES.md",
	"docs/CHART.md",
	"docs/CHECK-A-NUMBER.md",
	"docs/CORRECTIONS.md",
	"docs/EXACT-RULES.md",
	"docs/FINDINGS.md",
	"docs/FROM-REQUEST-TO-VERDICT.md",
	"docs/FUNCTIONS.md",
	"docs/HUMAN-REQUESTS.md",
	"docs/INTERVALS.md",
	"docs/LIMITS.md",
	"docs/METHOD.md",
	"docs/README.md",
	"docs/RECORD-IT-YOURSELF.md",
	"docs/RIGHT-ANSWERS.md",
	"docs/SOURCES.md",
	"docs/STATISTICS.md",
	"docs/TEST-A-SKILL.md",
	"docs/TIME.md",
	"docs/TOKENS-AND-PRICE.md",
	"docs/WEIGHTS.md",
	"docs/WORDS.md",
}

var (
	dated    = regexp.MustCompile(`^read \d{4}-\d{2}-\d{2}$`)
	named    = regexp.MustCompile("^`([A-Za-z_][A-Za-z0-9_]*)`$")
	declared = regexp.MustCompile(`(?m)^(?:url|source) = "([^"]+)"`)
	sentence = regexp.MustCompile(`[.!?](?:\s|$)`)
	segment  = regexp.MustCompile(`^([^\[]*)((?:\[[^\]]*\])*)$`)
	bracket  = regexp.MustCompile(`\[([^\]]*)\]`)
	spaces   = regexp.MustCompile(`\s+`)
)

func find(value any, path string) (any, error) {
	for _, step := range splitPath(path) {
		m := segment.FindStringSubmatch(step)
		if m == nil {
			return nil, fmt.Errorf("%q is no step of a path", step)
		}
		if m[1] != "" {
			object, _ := value.(map[string]any)
			next, found := object[m[1]]
			if !found {
				return nil, fmt.Errorf("there is no %q", m[1])
			}
			value = next
		}
		for _, one := range bracket.FindAllStringSubmatch(m[2], -1) {
			list, _ := value.([]any)
			var err error
			if value, err = pick(list, one[1]); err != nil {
				return nil, err
			}
		}
	}
	return value, nil
}

func splitPath(path string) []string {
	var out []string
	depth, from := 0, 0
	for i, r := range path {
		switch {
		case r == '[':
			depth++
		case r == ']':
			depth--
		case r == '.' && depth == 0:
			out, from = append(out, path[from:i]), i+1
		}
	}
	return append(out, path[from:])
}

type anyOf []any

func pick(list []any, which string) (any, error) {
	if which == "" {
		return anyOf(list), nil
	}
	if at, err := strconv.Atoi(which); err == nil {
		if at < 0 || at >= len(list) {
			return nil, fmt.Errorf("[%d] of %d", at, len(list))
		}
		return list[at], nil
	}
	var found []any
	for _, one := range list {
		object, _ := one.(map[string]any)
		same := true
		for part := range strings.SplitSeq(which, ",") {
			key, want, _ := strings.Cut(part, "=")
			same = same && fmt.Sprint(object[key]) == want
		}
		if same {
			found = append(found, one)
		}
	}
	if len(found) != 1 {
		return nil, fmt.Errorf("[%s] fits %d entries", which, len(found))
	}
	return found[0], nil
}

func fits(shown string, value any) bool {
	if some, ok := value.(anyOf); ok {
		return slices.ContainsFunc(some, func(one any) bool { return fits(shown, one) })
	}
	v, isNumber := value.(float64)
	if !isNumber {
		return fmt.Sprint(value) == shown
	}
	if strings.HasSuffix(shown, "%") {
		v /= 100
	}
	return says(shown, v)
}

func squeeze(s string) string { return spaces.ReplaceAllString(s, " ") }

func projects(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, pattern := range []string{"cases/*/case.toml", "sessions/*.toml"} {
		files, err := filepath.Glob(filepath.Join(root(t), pattern))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: %v", pattern, err)
		}
		for _, file := range files {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range declared.FindAllStringSubmatch(string(raw), -1) {
				out = append(out, m[1])
			}
		}
	}
	return out
}

func ours(address string, all []string) bool {
	if strings.HasPrefix(address, "https://github.com/versatile-sh/") {
		return true
	}
	for _, one := range all {
		if strings.HasPrefix(one, address) {
			return true
		}
	}
	return false
}

func holds(t *testing.T, page string, r reference, tools []string) (proof bool, problem string) {
	t.Helper()
	switch {
	case strings.HasPrefix(r.address, "http"):
		if dated.MatchString(r.say) {
			return true, ""
		}
		if !ours(r.address, tools) {
			return false, "an outside address needs the day on which it was read, as in \"read 2026-12-24\""
		}
	case r.say != "":
		target, _, _ := strings.Cut(r.address, "#")
		file := filepath.Join(filepath.Dir(page), target)
		if filepath.Ext(file) != ".json" {
			if !strings.Contains(once(squeezedOf, file, func() string { return squeeze(text(t, file)) }), squeeze(r.say)) {
				return true, fmt.Sprintf("%s does not say %q", file, r.say)
			}
			return true, ""
		}
		all := once(valuesOf, file, func() (is any) {
			load(t, file, &is)
			return is
		})
		if value, err := find(all, r.say); err != nil || !fits(r.text, value) {
			return true, fmt.Sprintf("%q, but %s has %v (%v)", r.text, file, value, err)
		}
		return true, ""
	case filepath.Ext(r.address) == ".go":
		file := filepath.Join(filepath.Dir(page), r.address)
		if m := named.FindStringSubmatch(r.text); m != nil {
			code := regexp.MustCompile(`(?m)^(?:func (?:\([^)]*\) )?|type |const |var |\t)` + m[1] + `\b`)
			if !code.MatchString(text(t, file)) {
				return true, fmt.Sprintf("%s has no %s", file, m[1])
			}
		}
		return true, ""
	}
	return false, ""
}

func TestEveryStatementOfAPageHasItsProof(t *testing.T) {
	tools := projects(t)
	for _, page := range proved {
		proofs := 0
		for _, r := range references(text(t, page)) {
			proof, problem := holds(t, page, r, tools)
			if problem != "" {
				t.Errorf("%s:%d: [%s](%s): %s", page, r.line, r.text, r.address, problem)
			}
			if proof {
				proofs++
			}
		}
		if proofs == 0 {
			t.Errorf("%s has no proof at all", page)
		}
	}
}

func TestAQuotedFileSaysWhatAnyPageQuotes(t *testing.T) {
	for _, page := range markdown(t) {
		if slices.Contains(proved, page) {
			continue
		}
		for _, r := range references(text(t, page)) {
			if r.say == "" || strings.Contains(r.address, ":") {
				continue
			}
			if _, problem := holds(t, page, r, nil); problem != "" {
				t.Errorf("%s:%d: [%s](%s): %s", page, r.line, r.text, r.address, problem)
			}
		}
	}
}

func TestAPageStartsWithItsAnswer(t *testing.T) {
	for _, page := range proved {
		parts := strings.SplitN(text(t, page), "\n\n", 3)
		if len(parts) != 3 || !strings.HasPrefix(parts[0], "# ") || strings.ContainsAny(parts[1][:1], "#|<`-") {
			t.Errorf("%s does not begin with a title and an answer", page)
			continue
		}
		if n := len(sentence.FindAllString(parts[1], -1)); n > 3 {
			t.Errorf("%s: the answer has %d sentences", page, n)
		}
		if n := strings.Count(text(t, page), "```mermaid"); n > 1 {
			t.Errorf("%s has %d drawings", page, n)
		}
		if strings.Contains(text(t, page), "\u2014") {
			t.Errorf("%s has a long dash", page)
		}
	}
}

func TestAWrongProofIsNoticed(t *testing.T) {
	var stored any
	if err := json.Unmarshal([]byte(`{"list":[{"arm":"a","p":0.0391,"ends":[-49.4,1]},{"arm":"b","p":1}],"a b":{"n":47515,"word":"held"}}`), &stored); err != nil {
		t.Fatal(err)
	}
	for path, shown := range map[string][2]string{
		"list[arm=a].p": {"0.0391", "0.0392"}, "list[arm=a].ends[0]": {"-49.4%", "49.4%"}, "a b.n": {"47,515", "47,516"}, "a b.word": {"held", "worse"}, "list[1].p": {"1", "2"}, "list[arm=a].ends[]": {"1", "2"},
	} {
		value, err := find(stored, path)
		if err != nil || !fits(shown[0], value) || fits(shown[1], value) {
			t.Errorf("%s: %v, %v", path, value, err)
		}
	}
	for _, path := range []string{"list[arm=c].p", "list[2]", "nothing", "list[p]"} {
		if value, err := find(stored, path); err == nil {
			t.Errorf("%s gives %v", path, value)
		}
	}
	for _, r := range []reference{
		{address: "https://example.org/x", text: "x"},
		{address: "TIME.md", say: "no page says this sentence", text: "x"},
		{address: "../internal/stats/stats.go", text: "`NoSuchName`"},
	} {
		if _, problem := holds(t, "docs/STATISTICS.md", r, nil); problem == "" {
			t.Errorf("%+v was accepted", r)
		}
	}
}
