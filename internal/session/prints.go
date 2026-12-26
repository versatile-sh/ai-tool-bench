package session

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/versatile-sh/ai-tool-bench/internal/earlier"
	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

const firstHome = "/home/bench/"

type prints struct {
	plan                   string
	settings, work, checks map[string]string
	allWords               map[string]string
	tasks                  map[string]Task
}

func (p *Plan) prints() (out prints, err error) {
	if out.plan, err = p.Fingerprint(); err != nil {
		return out, err
	}
	if out.settings, err = p.Settings(); err != nil {
		return out, err
	}
	out.work, out.checks, out.allWords, out.tasks = map[string]string{}, map[string]string{}, map[string]string{}, map[string]Task{}
	fixed, folders := p.fixed()
	fixed.CheckCommand, fixed.CheckSeconds, fixed.Lib, fixed.Judge = "", 0, "", ""
	for _, task := range p.Queue {
		files, err := task.handedOver()
		if err != nil {
			return out, err
		}
		out.tasks[task.ID] = task
		seen, checks := task.apart()
		if out.work[task.ID], err = hashWork([]any{sandbox.Image, fixed, seen, p.Inputs[task.Repo], files}, folders); err != nil {
			return out, err
		}
		seen.Origin, seen.Requests = task.Origin, task.Requests
		if out.allWords[task.ID], err = hashWork([]any{sandbox.Image, fixed, seen, p.Inputs[task.Repo], files}, folders); err != nil {
			return out, err
		}
		judges := append([]string{p.lib()}, p.judges()...)
		if hidden := filepath.Join(task.Dir, checkFolder); task.Dir != "" {
			if _, err := os.Stat(hidden); err == nil {
				judges = append(judges, hidden)
			}
		}
		if task.Checks.Promised != "" {
			judges = append(judges, p.promised())
		}
		if out.checks[task.ID], err = hashOf([]any{p.CheckCommand, p.CheckSeconds, checks}, judges); err != nil {
			return out, err
		}
	}
	return out, nil
}

func hashWork(values []any, dirs []string) (string, error) {
	raw, err := json.Marshal(values)
	if err != nil {
		return "", err
	}
	return hashText(bytes.ReplaceAll(raw, []byte(homeDir+"/"), []byte(firstHome)), dirs)
}

func (t Task) apart() (seen Task, checks []Checks) {
	checks = []Checks{t.Checks}
	t.Checks, t.Origin, t.Requests = Checks{}, "", nil
	second := make([]Second, len(t.Second))
	for i, s := range t.Second {
		checks = append(checks, s.Checks)
		s.Checks, second[i] = Checks{}, s
	}
	t.Second = second
	return t, checks
}

func (t Task) handedOver() (map[string]string, error) {
	files := map[string]string{}
	names := []string{startPatch, personFile, filepath.Join(earlier.Folder, earlier.Kept)}
	for _, s := range t.Second {
		if s.Patch != "" {
			names = append(names, s.Patch)
		}
	}
	for _, name := range names {
		raw, err := os.ReadFile(filepath.Join(t.Dir, name))
		if t.Dir == "" || errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		files[name] = string(raw)
	}
	return files, nil
}

func (row *Row) print(p prints) {
	row.Settings, row.WorkSettings, row.CheckSettings = p.settings[row.Task], p.work[row.Task], p.checks[row.Task]
}

func (p prints) sameWork(row *Row) bool {
	if row.WorkSettings == p.allWords[row.Task] {
		return true
	}
	_, now := p.tasks[row.Task].asked(row.Run)
	asked := row.Part > 0 || (now == nil && row.Request == nil) || (now != nil && row.Request != nil && now.SHA256 == row.Request.SHA256)
	return asked && row.WorkSettings == p.work[row.Task]
}

func (r *Recording) fits(now prints, later bool) error {
	apart := false
	for i := range r.Sessions {
		for _, row := range r.Sessions[i].parts() {
			switch apart = apart || row.WorkSettings != ""; {
			case row.WorkSettings == "" && (row.Settings == "" || row.Settings != now.settings[row.Task]),
				row.WorkSettings != "" && !now.sameWork(row):
				return fmt.Errorf("the job %s was recorded with other settings; use a new folder. When only its checks changed since, run sessions judge", row.Task)
			case later:
			case row.unjudged():
				return fmt.Errorf("no check has judged the job %s yet; run sessions judge", row.Task)
			case row.WorkSettings != "" && row.CheckSettings != now.checks[row.Task]:
				return fmt.Errorf("other checks than the ones of this plan judged the job %s; run sessions judge", row.Task)
			}
		}
	}
	if !apart && r.Plan != now.plan {
		return errors.New("recorded with another plan; use a new folder")
	}
	return nil
}
