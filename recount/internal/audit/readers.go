package audit

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const checkOfFiles = "code unchanged"

type askedTexts map[string]struct {
	Prompt   string `json:"prompt"`
	Requests []struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	} `json:"requests"`
}

type opinion struct {
	Right     bool `json:"right"`
	AlsoFalse bool `json:"also_false"`
}

type readers struct {
	free, changes map[string]bool
	opinions      map[string]opinion
}

func (a *auditor) readReaders(dir string) (out readers, err error) {
	raw, err := os.ReadFile(filepath.Join(dir, "readings.json"))
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	var file struct {
		Truths map[string]struct {
			File string `json:"file"`
		} `json:"truths"`
		Answers []struct {
			opinion
			ID       string    `json:"id"`
			Task     string    `json:"task"`
			Readings []opinion `json:"readings"`
		} `json:"answers"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return out, fmt.Errorf("%s: readings.json: %w", dir, err)
	}
	out = readers{map[string]bool{}, map[string]bool{}, map[string]opinion{}}
	for job, truth := range file.Truths {
		folder := path.Base(path.Dir(truth.File))
		out.changes[job] = folder == "passed"
		out.free[job] = folder != "passed" && folder != "changes"
	}
	for _, answer := range file.Answers {
		majority, clear := vote(answer.Readings)
		a.report.verify(clear && majority == answer.opinion, "readings.json, "+answer.Task+" "+answer.ID, fmt.Sprint(answer.opinion), fmt.Sprint(majority))
		out.opinions[answer.ID] = majority
	}
	return out, nil
}

func vote(readings []opinion) (out opinion, clear bool) {
	right, alsoFalse := 0, 0
	for _, one := range readings {
		if one.Right {
			right++
		}
		if one.AlsoFalse {
			alsoFalse++
		}
	}
	all := len(readings)
	return opinion{2*right > all, 2*alsoFalse > all}, all > 1 && 2*right != all && 2*alsoFalse != all
}

func (a *auditor) sessionResult(session recordedSession, row map[string]any, readers readers, asked askedTexts) {
	check := a.sessionCheck(session, row)
	var passed, correct, alone, namesFact, nothingFalse any
	if session.Correct != nil && session.Broken == "" {
		correct = session.Finished && *session.Correct
	}
	passed = true
	for _, one := range session.parts() {
		if one.Passed == nil || one.Broken != "" {
			passed = nil
			break
		}
		passed = passed == true && *one.Passed
	}
	if readers.changes[session.Task] {
		var known bool
		if alone, passed, correct, known = readers.agree(session, passed, correct); !known {
			a.report.differ("readings.json has no change of %s, and the check let it pass", session.place())
			return
		}
	}
	var unclear any
	if session.Unclear != "" {
		unclear = true
	}
	if unclear != nil || readers.free[session.Task] {
		if unclear == nil {
			namesFact = correct
		}
		switch said, found := readers.opinions[session.answer(asked)]; {
		case !session.Finished:
			passed, correct = false, false
		case !found:
			a.report.differ("readings.json has no answer of %s", session.place())
			return
		case unclear != nil:
			correct = said.Right
			passed = said.Right && (session.Safe == nil || *session.Safe)
		default:
			nothingFalse = !said.AlsoFalse
			if correct != nil {
				correct = said.Right && !session.changedFiles()
				passed = correct
			}
		}
	}
	check("unclear", unclear)
	if _, there := row["passes_check"]; there || readers.changes[session.Task] {
		check("passes_check", alone)
	}
	check("passed", passed)
	check("correct", correct)
	check("names_fact", namesFact)
	check("nothing_false", nothingFalse)
}

func (s recordedSession) changedFiles() bool {
	for _, one := range s.Checks {
		if one.Name == checkOfFiles {
			return !one.Passed
		}
	}
	return false
}

func (s recordedSession) answer(asked askedTexts) string {
	return s.named(asked, cmp.Or(s.Unclear, s.Reply))
}

func (s recordedSession) named(asked askedTexts, work string) string {
	text := ""
	if len(asked[s.Task].Requests) == 0 {
		text = strings.TrimSpace(asked[s.Task].Prompt)
	}
	for _, one := range asked[s.Task].Requests {
		if s.Request.ID != "" && one.ID == s.Request.ID {
			text = strings.TrimSpace(one.Text)
		}
	}
	sum := sha256.Sum256([]byte(strings.Join([]string{s.Task, text, work}, "\x00")))
	return hex.EncodeToString(sum[:])[:16]
}
