package docs

import (
	"context"
	"maps"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

const longMark = " # long: "

type command struct{ page, line, prints string }

func commands(t *testing.T) []command {
	t.Helper()
	var out []command
	for _, page := range proved {
		out = append(out, quoted(t, page)...)
	}
	for _, page := range slices.Sorted(maps.Keys(casesOfPlan)) {
		out = append(out, slices.DeleteFunc(quoted(t, page), func(one command) bool { return one.prints == "" })...)
	}
	return out
}

func quoted(t *testing.T, page string) []command {
	t.Helper()
	var out []command
	blocks := fenced.FindAllStringSubmatch(text(t, page), -1)
	for i, block := range blocks {
		if block[2] != "sh" {
			continue
		}
		for line := range strings.SplitSeq(strings.TrimSpace(block[3]), "\n") {
			if line != "" && !strings.HasPrefix(line, "#") {
				out = append(out, command{page: page, line: line})
			}
		}
		if i+1 < len(blocks) && blocks[i+1][2] == "text" && len(out) > 0 {
			out[len(out)-1].prints = strings.TrimSpace(blocks[i+1][3])
		}
	}
	return out
}

var program = regexp.MustCompile(`^(?:[A-Z_]+=(?:'[^']*'|\S*)\s+)*(\S+)`)

func TestEveryQuotedCommandRuns(t *testing.T) {
	all := commands(t)
	if len(all) == 0 {
		t.Fatal("the pages quote no command")
	}
	for _, one := range all {
		if _, why, long := strings.Cut(one.line, longMark); long {
			if strings.TrimSpace(why) == "" {
				t.Errorf("%s: %q does not say why it is long", one.page, one.line)
			}
			continue
		}
		if name := program.FindStringSubmatch(one.line)[1]; os.Getenv("CI") == "" && name != "for" {
			if _, err := exec.LookPath(name); err != nil {
				t.Logf("%s: %q was not run, because this computer has no %s", one.page, one.line, name)
				continue
			}
		}
		ctx, stop := context.WithTimeout(t.Context(), 5*time.Minute)
		run := exec.CommandContext(ctx, "sh", "-c", one.line)
		run.Dir = root(t)
		raw, err := run.CombinedOutput()
		stop()
		if err != nil {
			t.Errorf("%s: %s: %v\n%.600s", one.page, one.line, err, raw)
			continue
		}
		said := squeeze(string(raw))
		for line := range strings.SplitSeq(one.prints, "\n") {
			if !strings.Contains(said, squeeze(strings.TrimSpace(line))) {
				t.Errorf("%s: %s does not print %q but\n%.600s", one.page, one.line, line, raw)
			}
		}
	}
}
