package docs

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/versatile-sh/ai-tool-bench/internal/repo"
)

var (
	fenced  = regexp.MustCompile("(?ms)^[ \t]*(```+|~~~+)([^\n]*)\n(.*?)^[ \t]*(?:```+|~~~+)[ \t]*$")
	inline  = regexp.MustCompile("`[^`\n]+`")
	link    = regexp.MustCompile(`\[((?:[^\[\]]|\[[^\]]*\])*)\]\(<?([^)\s>]+)>?(?:\s+"((?:[^"\\]|\\.)*)")?\)`)
	heading = regexp.MustCompile(`(?m)^#{1,6} +(.+?) *#*$`)
	anchor  = regexp.MustCompile(`<a (?:id|name)="([^"]+)"`)
)

type reference struct {
	line               int
	text, address, say string
}

func outsideOfCode(text string) string {
	blank := func(s string) string { return strings.Repeat("\n", strings.Count(s, "\n")) }
	return inline.ReplaceAllStringFunc(fenced.ReplaceAllStringFunc(text, blank), func(code string) string {
		if strings.Contains(code, "](") {
			return ""
		}
		return code
	})
}

func references(text string) []reference {
	var out []reference
	for i, line := range strings.Split(outsideOfCode(text), "\n") {
		for _, m := range link.FindAllStringSubmatch(line, -1) {
			out = append(out, reference{i + 1, m[1], m[2], strings.ReplaceAll(m[3], `\"`, `"`)})
		}
	}
	return out
}

func slug(title string) string {
	title = link.ReplaceAllString(title, "$1")
	var out strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(title)) {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '-', r == '_':
			out.WriteRune(r)
		case r == ' ':
			out.WriteByte('-')
		}
	}
	return out.String()
}

func anchors(text string) map[string]bool {
	out, seen := map[string]bool{}, map[string]int{}
	for _, m := range heading.FindAllStringSubmatch(outsideOfCode(text), -1) {
		name := slug(m[1])
		if n := seen[name]; n > 0 {
			out[name+"-"+strconv.Itoa(n)] = true
		} else {
			out[name] = true
		}
		seen[name]++
	}
	for _, m := range anchor.FindAllStringSubmatch(text, -1) {
		out[m[1]] = true
	}
	return out
}

func root(t *testing.T) string {
	t.Helper()
	dir, err := repo.Root()
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func text(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root(t), name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

var anchorsOf, squeezedOf, valuesOf = map[string]map[string]bool{}, map[string]string{}, map[string]any{}

func once[T any](kept map[string]T, file string, compute func() T) T {
	if got, ok := kept[file]; ok && !*update {
		return got
	}
	kept[file] = compute()
	return kept[file]
}

func markdown(t *testing.T) []string {
	t.Helper()
	raw, err := exec.CommandContext(t.Context(), "git", "-C", root(t), "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "*.md").Output()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for name := range strings.SplitSeq(strings.TrimRight(string(raw), "\x00"), "\x00") {
		if !strings.Contains(name, "testdata/") && !strings.HasPrefix(name, "results/evidence/") {
			out = append(out, name)
		}
	}
	if len(out) < 10 {
		t.Fatalf("only %d pages: %v", len(out), out)
	}
	return out
}

func TestEveryLinkInsideTheRepositoryLeadsSomewhere(t *testing.T) {
	for _, page := range markdown(t) {
		for _, r := range references(text(t, page)) {
			if strings.Contains(r.address, ":") {
				continue
			}
			target, place, _ := strings.Cut(r.address, "#")
			to := page
			if target != "" {
				to = filepath.Join(filepath.Dir(page), target)
			}
			if _, err := os.Stat(filepath.Join(root(t), to)); err != nil {
				t.Errorf("%s:%d: %s does not exist", page, r.line, to)
				continue
			}
			if place != "" && filepath.Ext(to) == ".md" && !once(anchorsOf, to, func() map[string]bool { return anchors(text(t, to)) })[place] {
				t.Errorf("%s:%d: %s has no heading #%s", page, r.line, to, place)
			}
		}
	}
}

func TestAnchorsAreThoseOfGitHub(t *testing.T) {
	const page = "# One `code` and *stars*\n## Why not?\n## Why not?\n```\n# no heading\n```\n<a id=\"by-hand\"></a>\n### [Link](x.md): 95%, done\n"
	got := anchors(page)
	for _, want := range []string{"one-code-and-stars", "why-not", "why-not-1", "by-hand", "link-95-done"} {
		if !got[want] {
			t.Errorf("no anchor %q in %v", want, got)
		}
	}
	if got["no-heading"] || len(got) != 5 {
		t.Errorf("%v", got)
	}
}
