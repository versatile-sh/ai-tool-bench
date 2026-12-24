package derive

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type agreement struct {
	Repository string `json:"repository"`
	Family     string `json:"family"`
	Tool       string `json:"tool"`
	Version    string `json:"version"`
	Commit     string `json:"commit,omitempty"`
	Findings   *int   `json:"findings"`
	Build      *int   `json:"build_errors"`
	Shared     *int   `json:"found_by_both"`
	Same       *bool  `json:"same_findings"`
	Note       string `json:"note"`
}

type findingList struct {
	Errors int
	All    int `json:"findings"`
	Build  int `json:"typecheckFindings"`
	Exit   int `json:"lintExit"`
}

type listDifference struct {
	Side, Known string
	Finding     struct{ Linter, Message string }
}

type listPair struct {
	Repository string `json:"repo"`
	Path       string
	Comparison struct {
		Verdict       string
		Matched       int
		Golangci, Vxc findingList
		Differences   []listDifference
	}
}

const (
	sameBuildErrors  = "The code does not build on the test machine. Both report the same build errors."
	otherBuildErrors = "The code does not build on the test machine. The two do not report the same build errors."
	otherRule        = "Two rules of the linter revive hit the same lines. Only one of them is shown, and the two do not pick the same one."
	bothStopped      = "Both linters stop with the same error code and report nothing, so there is nothing to compare."
	diskFull         = "golangci-lint ran out of disk space on the test machine, so there is nothing to compare."
)

var (
	ownCommit  = regexp.MustCompile(`\| vxc \S+ \(commit ([0-9a-f]{40})\)`)
	noneReused = regexp.MustCompile(` Reused (0), `)
)

func agreed(from folders) ([]agreement, error) {
	pairs, err := decoded[listPair](filepath.Join(from["comparisons"], "comparisons"))
	if err != nil {
		return nil, err
	}
	peer, err1 := said(from, "report", peerRelease)
	commit, err2 := said(from, "report", ownCommit)
	own, err3 := said(from, "changes", ownRelease)
	_, err4 := said(from, "report", noneReused)
	if err := errors.Join(err1, err2, err3, err4); err != nil {
		return nil, err
	}
	var rows []agreement
	for _, p := range pairs {
		if p.Path != "vxc-readthrough" {
			continue
		}
		same, note, err := p.answer()
		if err != nil {
			return nil, err
		}
		about := agreement{Repository: p.Repository, Family: cmp.Or(origins[p.Repository], p.Repository), Note: note}
		first, second := about, about
		first.Tool, first.Version = "golangci", peer
		second.Tool, second.Version, second.Commit = "vxc", own, commit
		if same != nil {
			right := true
			first.Same, second.Same = &right, same
			first.count(p.Comparison.Golangci, p.Comparison.Matched)
			second.count(p.Comparison.Vxc, p.Comparison.Matched)
		}
		rows = append(rows, first, second)
	}
	slices.SortFunc(rows, func(a, b agreement) int {
		return cmp.Or(cmp.Compare(a.Repository, b.Repository), cmp.Compare(a.Tool, b.Tool))
	})
	return rows, nil
}

func (a *agreement) count(list findingList, shared int) {
	findings := list.All - list.Build
	a.Findings, a.Build, a.Shared = &findings, &list.Build, &shared
}

func (p listPair) answer() (same *bool, note string, err error) {
	yes, no := true, false
	pair := p.Comparison
	peer, own := pair.Golangci, pair.Vxc
	each := func(holds func(listDifference) bool) bool {
		return len(pair.Differences) > 0 && !slices.ContainsFunc(pair.Differences, func(d listDifference) bool { return !holds(d) })
	}
	switch {
	case pair.Verdict == "identical" && len(pair.Differences) == 0 && peer == own && peer.Errors == 0 && pair.Matched == peer.All:
		if peer.Build > 0 {
			note = sameBuildErrors
		}
		return &yes, note, nil
	case peer.Errors > 0 && own.Errors > 0 && peer.All == 0 && own.All == 0 && peer.Exit == own.Exit:
		return nil, bothStopped, nil
	case slices.ContainsFunc(pair.Differences, func(d listDifference) bool { return d.Side == "golangci" && d.full() }):
		return nil, diskFull, nil
	case each(func(d listDifference) bool { return d.Finding.Linter == "typecheck" && !d.full() }):
		return &no, otherBuildErrors, nil
	case each(func(d listDifference) bool { return strings.HasSuffix(d.Known, "#revive-rule-order") }):
		return &no, otherRule, nil
	}
	return nil, "", fmt.Errorf("%s: nobody has said yet why its lists differ in %d places", p.Repository, len(pair.Differences))
}

func (d listDifference) full() bool {
	return strings.Contains(d.Finding.Message, "no space left on device")
}
