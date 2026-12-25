package docs

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const guideToCases = "docs/ADD-A-CASE.md"

var (
	ofOurs      = regexp.MustCompile("go run (?:\\./)?cmd/([a-z-]+)([^`\n]*)")
	placeholder = regexp.MustCompile(`<[^<>]*>`)
	option      = regexp.MustCompile(`(?m)^  -([a-z-]+)( \w+)?\n\s+(?:with ([a-z, ]+): )?`)
	between     = regexp.MustCompile("`([a-z0-9]+)`")
	nextInLine  = regexp.MustCompile(` (?:[|<>;]|2>|&&).*| #.*`)
	readsFlags  = regexp.MustCompile(`flag\.(?:Parse\(\)|NewFlagSet)`)
	inContainer = regexp.MustCompile(`The container is Debian with ([^.]*)\. It has no ([^.(]*)`)
	field       = regexp.MustCompile(`toml:"([a-z0-9_]+)"`)
)

// The pages quote some hundred commands, and most of them are too long to run here. So each program is asked what it knows.
func TestEveryCommandOfOursThatAPageNamesExists(t *testing.T) {
	folder, answers := t.TempDir(), map[string]string{}
	build := exec.CommandContext(t.Context(), "go", "build", "-o", folder+"/", "./cmd/...")
	build.Dir = root(t)
	if raw, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, raw)
	}
	ask := func(args ...string) string {
		line := strings.Join(args, " ")
		if _, asked := answers[line]; !asked {
			raw, err := exec.CommandContext(t.Context(), filepath.Join(folder, args[0]), args[1:]...).CombinedOutput()
			if err == nil && !strings.Contains(string(raw), "Usage of ") {
				t.Errorf("%s was only asked what it knows, and it ended as if it had worked: %.300s", line, raw)
			}
			answers[line] = string(raw)
		}
		return answers[line]
	}
	withCommands, seen := []string{"aibench", "evals", "graphify", "sessions"}, 0
	for _, page := range markdown(t) {
		for _, m := range ofOurs.FindAllStringSubmatch(strings.ReplaceAll(text(t, page), "\\\n", " "), -1) {
			program, rest := m[1], m[2]
			if _, err := os.Stat(filepath.Join(folder, program)); err != nil {
				t.Errorf("%s: there is no program cmd/%s", page, program)
				continue
			}
			words := strings.Fields(nextInLine.ReplaceAllString(placeholder.ReplaceAllString(rest, "X"), ""))
			if len(words) == 0 {
				continue
			}
			seen++
			help := []string{program, "-h"}
			switch {
			case slices.Contains(withCommands, program):
				if !regexp.MustCompile(`(?m)(^  |evals |\|)` + regexp.QuoteMeta(words[0]) + `\b`).MatchString(ask(program)) {
					t.Errorf("%s: %s has no command %q", page, program, words[0])
					continue
				}
				help = []string{program, words[0], "-h"}
			case !readsFlags.MatchString(codeOf(t, program)):
				t.Errorf("%s: cmd/%s reads nothing of %q", page, program, words)
				continue
			default:
				words = append([]string{program}, words...)
			}
			for _, wrong := range misread(words, func() string { return ask(help...) }) {
				t.Errorf("%s: %s of cmd/%s: %s", page, strings.Join(words, " "), program, wrong)
			}
		}
	}
	if seen < 50 {
		t.Errorf("only %d commands were found", seen)
	}
}

func codeOf(t *testing.T, program string) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(root(t), "cmd", program, "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("cmd/%s: %d files, %v", program, len(files), err)
	}
	all := strings.Builder{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		all.Write(raw)
	}
	return all.String()
}

func misread(words []string, help func() string) (wrong []string) {
	named := false
	for i := 1; i < len(words); i++ {
		word := words[i]
		switch {
		case strings.HasPrefix(word, "$"):
			continue
		case !strings.HasPrefix(word, "-"):
			named = true
			continue
		case named:
			wrong = append(wrong, word+" stands after a name, and there no program reads it")
			continue
		}
		name, _, together := strings.Cut(strings.TrimLeft(word, "-"), "=")
		options := option.FindAllStringSubmatch(help(), -1)
		at := slices.IndexFunc(options, func(m []string) bool { return m[1] == name })
		if at < 0 {
			wrong = append(wrong, "there is no "+word)
			continue
		}
		if readers := options[at][3]; readers != "" && !slices.Contains(strings.Fields(strings.ReplaceAll(readers, ",", " ")), words[0]) {
			wrong = append(wrong, word+" does nothing here, only "+readers+" reads it")
		}
		if options[at][2] != "" && !together {
			i++
		}
	}
	return wrong
}

func TestAWrongFlagOnAPageIsFound(t *testing.T) {
	const help = "usage: x\n  -as string\n    \twith publish, look or join: a name\n  -out string\n    \tthe folder\n  -yes\n    \tstart\n"
	for line, wrong := range map[string]int{
		"record --out a --yes":   0,
		"record --yes --out=a":   0,
		"record $plan --yes":     0,
		"record -out a b":        0,
		"look --as a --yes":      0,
		"record --as a --yes":    1,
		"record --case --yes":    1,
		"record b --yes":         1,
		"record --yes b --out":   1,
		"record --as a b --case": 2,
	} {
		if got := misread(strings.Fields(line), func() string { return help }); len(got) != wrong {
			t.Errorf("%q: %q", line, got)
		}
	}
}

func TestTheContainerHasTheProgramsThatTheGuideNames(t *testing.T) {
	says := inContainer.FindStringSubmatch(text(t, guideToCases))
	if says == nil {
		t.Fatalf("%s does not say which programs the container has", guideToCases)
	}
	names := func(in string) (out []string) {
		for _, m := range between.FindAllStringSubmatch(in, -1) {
			out = append(out, m[1])
		}
		return out
	}
	there, missing := names(says[1]), names(says[2])
	if len(there) < 5 || len(missing) == 0 {
		t.Fatalf("%q and %q are too few", there, missing)
	}
	all := strings.Join(slices.Concat(there, missing), " ")
	got, _, err := sandbox.Box{}.Run(t.Context(), "for one in "+all+"; do command -v $one >/dev/null && echo $one; done; true", "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(strings.Fields(got), there) {
		t.Errorf("of %s the container has %q", all, strings.Fields(got))
	}
}

func TestTheGuideNamesEveryFieldOfACase(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(root(t), "internal", "manifest", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	page, seen := text(t, guideToCases), 0
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range field.FindAllStringSubmatch(string(raw), -1) {
			seen++
			if !regexp.MustCompile("(?m)`[^`\n]*\\b" + m[1] + "\\b[^`\n]*`|^" + m[1] + ` = |^\[\[` + m[1] + `\]\]`).MatchString(page) {
				t.Errorf("%s does not name the field %s of %s", guideToCases, m[1], filepath.Base(file))
			}
		}
	}
	if seen < 80 {
		t.Errorf("only %d fields were found", seen)
	}
}
