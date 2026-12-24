package derive

import (
	"fmt"
	"strings"
	"testing"
)

const (
	runReport = "| golangci-lint | golangci-lint has version 2.16.0 built with go1 |\n| vxc | vxc (devel) (commit 5a18f8eb1133d3beb6604128d19962f20af8a7eb) |\n" +
		"Would reuse 0 of 6 golangci-lint sides in shadow checks. Reused 0, verified 0.\n"
	released = "# Changelog\n\n## [Unreleased]\n\n## [0.6.0] - 2026-12-21\n\n### Fixed\n\n## [0.5.0]\n"
)

func reports(findings, buildErrors, exit, failures int) string {
	return fmt.Sprintf(`{"findings":%d,"typecheckFindings":%d,"lintExit":%d,"errors":%d}`, findings, buildErrors, exit, failures)
}

func judged(repository, verdict string, matched int, golangci, vxc string, differences ...string) string {
	line := `{"repo":%q,"path":%q,"comparison":{"verdict":%q,"matched":%d,"golangci":%s,"vxc":%s,"differences":[%s]}}` + "\n"
	found := strings.Join(differences, ",")
	return fmt.Sprintf(line, repository, "vxc-readthrough", verdict, matched, golangci, vxc, found) +
		fmt.Sprintf(line, repository, "vxc-migrate", "different", 0, golangci, vxc, "")
}

func odd(side, linter, message, known string) string {
	return fmt.Sprintf(`{"side":%q,"known":%q,"finding":{"linter":%q,"message":%q}}`, side, known, linter, message)
}

func parityRun(t *testing.T, pairs string) folders {
	t.Helper()
	return folders{
		"comparisons": put(t, "comparisons", []byte(pairs)),
		"report":      put(t, "report", []byte(runReport)),
		"changes":     put(t, "changes", []byte(released)),
	}
}

func TestEveryRepositoryWithoutTheSameFindingsHasItsReason(t *testing.T) {
	buildError := odd("vxc-readthrough", "typecheck", "undefined: x", "https://x/DIVERGENCES.md#typecheck-package-race")
	otherOfTwo := odd("both", "revive", "unused", "https://x/DIVERGENCES.md#revive-rule-order")
	noSpace := odd("golangci", "typecheck", "mkdir /x: no space left on device", "")
	from := parityRun(t,
		judged("a/equal", "identical", 7, reports(7, 0, 1, 0), reports(7, 0, 1, 0))+
			judged("b/unbuilt", "identical", 1, reports(1, 1, 1, 0), reports(1, 1, 1, 0))+
			judged("c/build", "known", 1, reports(1, 1, 1, 0), reports(3, 3, 1, 0), buildError, buildError)+
			judged("d/rules", "known", 8, reports(9, 0, 1, 0), reports(9, 0, 1, 0), otherOfTwo)+
			judged("e/stopped", "known", 0, reports(0, 0, 7, 1), reports(0, 0, 7, 2), odd("both", "", "", ""))+
			judged("gogs/gogs", "different", 0, reports(1, 1, 1, 0), reports(1, 1, 1, 0), noSpace, odd("vxc-readthrough", "typecheck", "undefined: y", "")))
	row := func(repository, family, numbers, note string) []string {
		peer, own, _ := strings.Cut(numbers, " ")
		about := fmt.Sprintf(`{"repository":%q,"family":%q,"tool":`, repository, family)
		say := func(numbers string) string {
			cells := strings.Split(numbers, "/")
			return fmt.Sprintf(`"findings":%s,"build_errors":%s,"found_by_both":%s,"same_findings":%s,"note":%q}`, cells[0], cells[1], cells[2], cells[3], note)
		}
		return []string{
			about + `"golangci","version":"2.16.0",` + say(peer),
			about + `"vxc","version":"0.6.0","commit":"5a18f8eb1133d3beb6604128d19962f20af8a7eb",` + say(own),
		}
	}
	var want []string
	for _, rows := range [][]string{
		row("a/equal", "a/equal", "7/0/7/true 7/0/7/true", ""),
		row("b/unbuilt", "b/unbuilt", "0/1/1/true 0/1/1/true", sameBuildErrors),
		row("c/build", "c/build", "0/1/1/true 0/3/1/false", otherBuildErrors),
		row("d/rules", "d/rules", "9/0/8/true 9/0/8/false", otherRule),
		row("e/stopped", "e/stopped", "null/null/null/null null/null/null/null", bothStopped),
		row("gogs/gogs", "gogs", "null/null/null/null null/null/null/null", diskFull),
	} {
		want = append(want, rows...)
	}
	if got := text(t, agreed, from); got != "[\n"+strings.Join(want, ",\n")+"\n]\n" {
		t.Errorf("got %s want %s", got, strings.Join(want, ",\n"))
	}
}

func TestADifferenceThatNobodyExplainedIsNeverPublished(t *testing.T) {
	for name, pair := range map[string]string{
		"a missed finding":            judged("a/b", "different", 6, reports(7, 0, 1, 0), reports(6, 0, 1, 0), odd("golangci", "errcheck", "x", "")),
		"a build error and a finding": judged("a/b", "known", 1, reports(2, 1, 1, 0), reports(2, 1, 1, 0), odd("golangci", "typecheck", "x", ""), odd("golangci", "errcheck", "x", "")),
		"a full disk only for vxc":    judged("a/b", "known", 1, reports(1, 1, 1, 0), reports(2, 2, 1, 0), odd("vxc-readthrough", "typecheck", "no space left on device", "")),
		"vxc stopped alone":           judged("a/b", "different", 0, reports(7, 0, 1, 0), reports(0, 0, 7, 1), odd("both", "", "", "")),
		"equal in name only":          judged("a/b", "identical", 6, reports(7, 0, 1, 0), reports(7, 0, 1, 0)),
		"another exit code":           judged("a/b", "identical", 7, reports(7, 0, 1, 0), reports(7, 0, 0, 0)),
	} {
		if _, err := agreed(parityRun(t, pair)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestAReleaseIsKnownOnlyWhenNothingChangedAfterIt(t *testing.T) {
	from := parityRun(t, judged("a/b", "identical", 7, reports(7, 0, 1, 0), reports(7, 0, 1, 0)))
	from["changes"] = put(t, "changes", []byte(strings.Replace(released, "## [Unreleased]\n", "## [Unreleased]\n\n- A new rule.\n", 1)))
	if _, err := agreed(from); err == nil {
		t.Error("a commit after the release passed for the release")
	}
}

func TestAResultOfAnEarlierRunIsNoResultOfThisRun(t *testing.T) {
	from := parityRun(t, judged("a/b", "identical", 7, reports(7, 0, 1, 0), reports(7, 0, 1, 0)))
	from["report"] = put(t, "report", []byte(strings.Replace(runReport, "Reused 0,", "Reused 3,", 1)))
	if _, err := agreed(from); err == nil {
		t.Error("golangci-lint did not run in every repository, and nobody noticed")
	}
}
