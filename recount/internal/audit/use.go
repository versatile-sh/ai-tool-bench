package audit

import (
	"fmt"
	"regexp"
	"strings"
)

type toolRuns struct {
	Used, Of int
	Where    string
}

var (
	fieldOfUse = regexp.MustCompile(`, field (\w+)`)
	showsUse   = map[string]func(recordedSession) bool{
		"program_calls":   func(s recordedSession) bool { return s.Program.Used > 0 },
		"rewritten_chars": func(s recordedSession) bool { return s.Changed > 0 },
		"started":         func(s recordedSession) bool { return s.Started },
	}
)

func (a *auditor) runsWithTool(compared []recordedSession) {
	for _, arm := range a.spec.Arms {
		if arm.ToolRuns == nil {
			continue
		}
		published, place := *arm.ToolRuns, "case.toml, tool_runs of "+arm.Name+" > "
		field := strings.TrimPrefix(fieldOfUse.FindString(published.Where), ", field ")
		counts, known := showsUse[field]
		if !known {
			a.report.differ("%swhere: it names no field of recording.json that shows the use of the tool", place)
			continue
		}
		of, used, ran := 0, 0, 0
		for _, session := range compared {
			if session.Arm != arm.Name {
				continue
			}
			if of++; counts(session) {
				used++
			}
			if session.Program.All > 0 {
				ran++
			}
		}
		a.report.verify(published.Of == of, place+"of", fmt.Sprint(published.Of), fmt.Sprint(of))
		a.report.verify(published.Used == used, place+"used", fmt.Sprint(published.Used), fmt.Sprint(used))
		if field == "program_calls" {
			words := fmt.Sprintf(" ran in %d sessions, and in %d of them for more than its help or its version", ran, used)
			a.report.verify(strings.HasSuffix(published.Where, words), place+"where", fmt.Sprintf("%q", published.Where), fmt.Sprintf("%q at its end", words))
		}
	}
}
