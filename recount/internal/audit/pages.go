package audit

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const noTable = "the page has no table or verdict in the known form"

var pageVerdict = regexp.MustCompile(`(?m)^\*\*Verdict: (.+)\.\*\*$`)

func (a *auditor) pages() error {
	page, err := readPage(filepath.Join(a.root, "results", a.spec.ID+".md"))
	if err != nil {
		return err
	}
	for _, shown := range a.verdicts {
		a.pageVerdict(page, shown)
	}
	return nil
}

func (a *auditor) pageVerdict(page string, shown *shownVerdict) {
	_, section, _ := strings.Cut(page, "\n### "+shown.name()+"\n")
	section, _, _ = strings.Cut(section, "\n### ")
	found := pageVerdict.FindStringSubmatch(section)
	if found == nil {
		a.report.unchecked(noTable)
		return
	}
	sentence := shown.sentence()
	a.report.verify(found[1] == sentence, "results/"+a.spec.ID+".md, "+shown.name(), strconv.Quote(found[1]), strconv.Quote(sentence))
}
