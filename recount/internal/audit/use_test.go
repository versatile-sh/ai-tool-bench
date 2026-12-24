package audit

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestTheRunsThatUsedTheToolAreCountedAgain(t *testing.T) {
	const words = "recording.json of this case, field program_calls: comby ran in 1 sessions, and in 1 of them for more than its help or its version"
	report := func(recording, rows string, runs toolRuns) *Report {
		return auditSpec(t, filepath.Join(t.TempDir(), "cases", "one"), caseFile{Arms: []armSpec{{Name: "none"}, {Name: "tool", ToolRuns: &runs}}}, recording, rows, "")
	}
	with := func(fields string) string {
		return swap(t, oneRecording, `"finished": true`, fields+`, "finished": true`)
	}
	ran := with(`"program_calls": {"all": 3, "used": 2}`)
	for name, c := range map[string]struct {
		recording string
		runs      toolRuns
		want      []string
	}{
		"its program":                          {ran, toolRuns{1, 1, words}, nil},
		"more sessions than there are":         {ran, toolRuns{1, 2, words}, []string{"tool_runs of tool > of: published 2, recounted 1"}},
		"nobody used it":                       {ran, toolRuns{0, 1, words}, []string{"tool_runs of tool > used: published 0, recounted 1"}},
		"only its help":                        {with(`"program_calls": {"all": 3, "used": 0}`), toolRuns{1, 1, words}, []string{"> used: published 1, recounted 0", "> where"}},
		"another number in the words":          {ran, toolRuns{1, 1, strings.Replace(words, "in 1 sessions", "in 2 sessions", 1)}, []string{"> where"}},
		"the words are missing":                {ran, toolRuns{1, 1, "recording.json of this case, field program_calls"}, []string{"> where"}},
		"the output that it changed":           {oneRecording, toolRuns{1, 1, "recording.json of this case, field rewritten_chars"}, nil},
		"a program does not change the output": {swap(t, ran, `"rewritten_chars": 50`, `"rewritten_chars": 0`), toolRuns{1, 1, "recording.json of this case, field rewritten_chars"}, []string{"> used: published 1, recounted 0", "rewritten_share_pct"}},
		"a skill that was loaded":              {with(`"started": true`), toolRuns{1, 1, "recording.json of this case, field started"}, nil},
		"a skill that was not loaded":          {with(`"started": false`), toolRuns{1, 1, "recording.json of this case, field started"}, []string{"> used: published 1, recounted 0"}},
		"no field":                             {ran, toolRuns{1, 1, "recording.json of this case"}, []string{"it names no field"}},
	} {
		differs(t, name, report(c.recording, oneRow, c.runs), c.want...)
	}
	loaded := swap(t, ran, `"npm view": 1}}`, `"npm view": 1}, "library": true}`)
	differs(t, "a round that is left out", report(loaded, "[]", toolRuns{0, 0, strings.ReplaceAll(words, "in 1", "in 0")}))
	differs(t, "a round that is left out and counted", report(loaded, "[]", toolRuns{1, 1, words}), "> of", "> used", "> where")
}
