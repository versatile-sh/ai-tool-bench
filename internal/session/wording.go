package session

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

const requestsFile = "requests.toml"

// Styles are the ways to ask that a wording can have, from the roughest to the one with the most detail.
var Styles = []string{"short", "middle", "detailed"}

// Wording is one way in which a person could ask for the job.
type Wording struct {
	ID    string `toml:"id" json:"id"`
	Style string `toml:"style" json:"style"`
	Text  string `toml:"text" json:"text"`
}

// Asked says which wording a session got; SHA256 is the one of its text without the space around it.
type Asked struct {
	ID     string `json:"id"`
	Style  string `json:"style"`
	SHA256 string `json:"sha256"`
}

func (t *Task) loadRequests() error {
	if !t.has(requestsFile) {
		return nil
	}
	var file struct {
		Request []Wording `toml:"request"`
	}
	path := filepath.Join(t.Dir, requestsFile)
	if err := strict(path, &file); err != nil {
		return err
	}
	if t.Prompt != "" {
		return fmt.Errorf("%s: the task has a prompt too; keep one of the two", path)
	}
	if t.Requests = file.Request; len(t.Requests) == 0 {
		return fmt.Errorf("%s has no request", path)
	}
	return nil
}

func (t *Task) validateRequests() error {
	ids, texts := map[string]bool{}, map[string]bool{}
	for _, one := range t.Requests {
		text := strings.TrimSpace(one.Text)
		if one.ID == "" || text == "" || !slices.Contains(Styles, one.Style) {
			return fmt.Errorf("the request %q needs an id, a text and one of the styles %s", one.ID, strings.Join(Styles, ", "))
		}
		if ids[one.ID] || texts[text] {
			return errors.New("the request " + one.ID + " is there twice")
		}
		ids[one.ID], texts[text] = true, true
	}
	for _, id := range t.Checks.NotJudged {
		if !ids[id] {
			return fmt.Errorf("the request %q is not judged, and the job has no such request", id)
		}
	}
	return nil
}

func (p *Plan) arrange() error {
	for id, letters := range p.Order {
		at := slices.IndexFunc(p.Queue, func(t Task) bool { return t.ID == id })
		if at < 0 || len(p.Queue[at].Requests) == 0 || letters == "" || strings.Trim(letters, "smd") != "" {
			return fmt.Errorf("order: %s = %q needs a job with requests.toml and one letter for each run, s, m or d", id, letters)
		}
		p.Queue[at].arrange(letters)
	}
	return nil
}

func (t *Task) arrange(letters string) {
	left := make([]int, len(t.Requests))
	for i := range left {
		left[i] = i
	}
	t.order = nil
	for i := range letters {
		at := slices.IndexFunc(left, func(one int) bool { return t.Requests[one].Style[0] == letters[i] })
		if at < 0 {
			t.order = append(t.order, missing)
			continue
		}
		t.order, left = append(t.order, left[at]), slices.Delete(left, at, at+1)
	}
	t.order = append(t.order, left...)
}

const missing = -1

func (t Task) asked(run int) (Task, *Asked) {
	if len(t.Requests) == 0 {
		return t, nil
	}
	at := (run - 1) % len(t.Requests)
	if len(t.order) > 0 {
		at = t.order[(run-1)%len(t.order)]
	}
	if at == missing {
		t.Prompt = ""
		return t, &Asked{}
	}
	one := t.Requests[at]
	t.Prompt, t.wording = strings.TrimSpace(one.Text), one.ID
	sum := sha256.Sum256([]byte(t.Prompt))
	return t, &Asked{one.ID, one.Style, hex.EncodeToString(sum[:])}
}
