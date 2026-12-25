package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (a *auditor) namesOfChanges(dir string, sessions []recordedSession, readers readers, asked askedTexts) error {
	for _, session := range sessions {
		if !readers.changes[session.Task] {
			if session.ReadAs != "" {
				a.report.differ("recording.json, %s: read_as is %s, and nobody reads the changes of this job", session.place(), session.ReadAs)
			}
			continue
		}
		at := fmt.Sprintf("%d.%d", session.Run, session.Attempt)
		raw, err := os.ReadFile(filepath.Join(dir, "proof", session.Task, session.Arm, at, "changes.diff"))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		where, want := "recording.json, "+session.Task+" "+session.Arm+" "+at+": read_as", ""
		switch {
		case strings.HasPrefix(string(raw), "Left out: ") && session.ReadAs != "":
			a.report.unchecked("a change is published without its new folders, and its name was made from the whole text")
			continue
		case err == nil && len(raw) > 0:
			want = session.named(asked, string(raw))
		case err != nil && session.Withheld != "" && !session.Same:
			if want = "a name, because the change is withheld"; session.ReadAs != "" {
				a.report.unchecked("a change is withheld, because it " + holdsAnAddress)
				continue
			}
		}
		a.report.verify(session.ReadAs == want, where, session.ReadAs, want)
	}
	return nil
}

func (r readers) agree(session recordedSession, passed, correct any) (alone, both, right any, known bool) {
	if !session.Finished {
		return false, false, false, true
	}
	said, read := r.opinions[session.ReadAs]
	also := func(check any) any {
		if check == nil {
			return nil
		}
		return check == true && said.Right
	}
	return passed, also(passed), also(correct), read || correct != true
}
