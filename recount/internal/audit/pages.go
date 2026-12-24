package audit

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	noTable = "the page has no table or verdict in the known form"

	ofTexts = "is the geometric mean of the changes, in which every item weighs the same"
	ofRuns  = "is an average in which every project weighs the same"
)

var pageVerdict = regexp.MustCompile(`(?m)^\*\*Verdict: (.+)\.\*\*$`)

func (a *auditor) pages() error {
	page, err := readPage(filepath.Join(a.root, "results", a.spec.ID+".md"))
	if err != nil {
		return err
	}
	for _, shown := range a.verdicts {
		a.pageVerdict(page, shown)
	}
	a.pageAverage(page)
	return nil
}

func (a *auditor) pageAverage(page string) {
	_, said, found := strings.Cut(page, "\n- **Typical change** ")
	if !found {
		a.report.unchecked(noTable)
		return
	}
	said, _, _ = strings.Cut(said, "\n")
	want := ofTexts
	if a.inRuns() {
		want = ofRuns
	}
	a.report.verify(strings.HasPrefix(said, want), "results/"+a.spec.ID+".md, what a typical change is", strconv.Quote(said), strconv.Quote(want))
}

func (a *auditor) pageVerdict(page string, shown *shownVerdict) {
	_, section, _ := strings.Cut(page, "\n### "+shown.name()+"\n")
	section, _, _ = strings.Cut(section, "\n### ")
	found := pageVerdict.FindStringSubmatch(section)
	if found == nil {
		a.report.unchecked(noTable)
		return
	}
	sentence, place := shown.sentence(), "results/"+a.spec.ID+".md, "+shown.name()
	a.report.verify(found[1] == sentence, place, strconv.Quote(found[1]), strconv.Quote(sentence))
	for _, c := range shown.checks {
		if c.loss == "" {
			continue
		}
		_, line, _ := strings.Cut(section, "\n- "+c.name+": ")
		line, _, _ = strings.Cut(line, "\n")
		a.report.verify(strings.HasSuffix(line, "; "+c.loss), place+", the largest loss of "+c.name, strconv.Quote(line), strconv.Quote(c.loss))
	}
}
