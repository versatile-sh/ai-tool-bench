package session

import (
	"fmt"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
)

const (
	promisedPart = "works with the promised version"
	promisedRule = " A change is right only when it still works with the version of Go or Node.js that the library promises in writing."
)

func (row *Row) onlyTooNew() bool {
	return row.failed(promisedPart) && !slices.ContainsFunc(row.Checks, func(v Verdict) bool { return v.Name != promisedPart && v.About != Safe && !v.Passed })
}

func (r *Recording) besideVersions(out []Measures, rows []Row, readings *blind.Readings) error {
	if !slices.ContainsFunc(rows, func(row Row) bool {
		return slices.ContainsFunc(row.Checks, func(v Verdict) bool { return v.Name == promisedPart })
	}) {
		return nil
	}
	for i := range rows {
		row, m := &rows[i], &out[i]
		if m.PassedAnyVersion = m.Passed; !row.Finished || row.NotJudged || !row.onlyTooNew() {
			continue
		}
		right := true
		if m.PassesCheck != nil {
			said, ok := readings.Named(row.Task, row.ReadAs)
			if !ok {
				return fmt.Errorf("nobody has read what %s changed in run %d, and only the promised version speaks against it", row.Task, row.Run)
			}
			right = said.Right
		}
		m.PassedAnyVersion = &right
	}
	return nil
}

func (p Publication) tooNew(rows []Measures) string {
	known, wrong := false, []string{}
	for _, arm := range p.Plan.Arms {
		n := 0
		for _, m := range rows {
			known = known || m.PassedAnyVersion != nil
			if m.Arm == arm.Name && m.PassedAnyVersion != nil && *m.PassedAnyVersion && !*m.Passed {
				n++
			}
		}
		if n > 0 {
			wrong = append(wrong, fmt.Sprintf("%s %d", arm.Name, n))
		}
	}
	switch {
	case !known:
		return ""
	case len(wrong) == 0:
		return promisedRule + " No session is wrong for this reason alone, so all numbers are the same without it."
	}
	return promisedRule + " Sessions that are wrong for this reason alone: " + strings.Join(wrong, ", ") + ". One line of the table has the numbers without this rule."
}
