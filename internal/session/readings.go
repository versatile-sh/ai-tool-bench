package session

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// ReadingsFile has what the blind readers said about the answers and the changes of a published recording.
const ReadingsFile = "readings.json"

// The texts that only the readers get. TruthFolder has one for each job with a free answer, ChangesFolder one for each job
// whose check can call a change unclear, and PassedFolder one for each job whose changes need the check and the readers.
const (
	TruthFolder   = "sessions/readings/truth"
	ChangesFolder = "sessions/readings/changes"
	PassedFolder  = "sessions/readings/passed"
)

const checkOfFiles = "code unchanged"

// Read returns the flat rows of a recording. Where readers judged a free answer or an unclear change, their decision counts.
// For an answer the check still decides about the files. A change of a job in PassedFolder is right when both say so.
func (r *Recording) Read(readings *blind.Readings) ([]Measures, error) {
	out, rows := r.Measures(), r.Comparable()
	if readings == nil {
		readings = &blind.Readings{}
	}
	for i := range rows {
		row, m := &rows[i], &out[i]
		for _, part := range row.parts() {
			if err := part.sameAsRequests(); err != nil {
				return nil, fmt.Errorf("%s: %w", part.folder(), err)
			}
		}
		folder := path.Dir(readings.Truths[row.Task].File)
		if row.Open > 0 {
			return nil, fmt.Errorf("%d lines of the answer to %s in run %d are open, and nobody has read them", row.Open, row.Task, row.Run)
		}
		if row.Unclear != "" {
			said, ok := readings.Of(row.Task, r.asked(row), row.Unclear)
			if !ok || folder != ChangesFolder || len(row.Second) > 0 {
				return nil, fmt.Errorf("the check could not judge what %s changed in run %d, and nobody has read it", row.Task, row.Run)
			}
			m.Passed, m.Correct = new(said.Right && (row.Safe == nil || *row.Safe)), &said.Right
			continue
		}
		if folder == PassedFolder {
			if err := m.agree(row, readings); err != nil {
				return nil, err
			}
		}
		if folder != TruthFolder {
			continue
		}
		m.NamesFact = m.Correct
		if !row.Finished {
			m.Passed, m.Correct = new(bool), new(bool)
			continue
		}
		said, ok := readings.Of(row.Task, r.asked(row), row.Reply)
		if !ok {
			return nil, fmt.Errorf("nobody has read the answer of %s, run %d", row.Task, row.Run)
		}
		clean := !said.AlsoFalse
		if m.NothingFalse = &clean; m.Correct != nil {
			right := said.Right && !row.failed(checkOfFiles)
			m.Passed, m.Correct = &right, &right
		}
	}
	return out, r.besideVersions(out, rows, readings)
}

func (m *Measures) agree(row *Row, readings *blind.Readings) error {
	if m.PassesCheck = m.Passed; m.Correct == nil || !*m.Correct {
		return nil
	}
	said, ok := readings.Named(row.Task, row.ReadAs)
	if !ok {
		return fmt.Errorf("nobody has read what %s changed in run %d, and the check let it pass", row.Task, row.Run)
	}
	if m.Correct = &said.Right; m.Passed != nil {
		m.Passed = new(*m.Passed && said.Right)
	}
	return nil
}

func (r *Recording) nameChanges(from string, readings *blind.Readings) error {
	for i := range r.Sessions {
		row := &r.Sessions[i]
		if readings == nil || path.Dir(readings.Truths[row.Task].File) != PassedFolder || row.Diff == "" {
			continue
		}
		changes, err := os.ReadFile(filepath.Join(from, row.Diff))
		if err != nil {
			return err
		}
		if strings.HasPrefix(string(changes), leftOut) {
			continue
		}
		if row.ReadAs = ""; len(changes) > 0 {
			row.ReadAs = blind.ID(row.Task, r.asked(row), string(changes))
		}
	}
	return nil
}

func (row *Row) failed(check string) bool {
	return slices.ContainsFunc(row.Checks, func(v Verdict) bool { return v.Name == check && !v.Passed })
}

func (r *Recording) asked(row *Row) string {
	task, _ := r.Tasks.Get(row.Task)
	if len(task.Requests) == 0 {
		return strings.TrimSpace(task.Prompt)
	}
	for _, one := range task.Requests {
		if row.Request != nil && one.ID == row.Request.ID {
			return one.Text
		}
	}
	return ""
}

func (r *Recording) unclear() int {
	return len(slices.DeleteFunc(r.Comparable(), func(row Row) bool { return row.Unclear == "" }))
}

func (p Publication) readings(rec *Recording) (*blind.Readings, error) {
	texts := []string{}
	for _, task := range p.Plan.Work(p.Size) {
		for _, folder := range []string{TruthFolder, PassedFolder} {
			text := path.Join(folder, task.ID+".md")
			_, err := os.Stat(filepath.Join(p.Root, text))
			if err == nil {
				texts = append(texts, text)
			} else if !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		}
	}
	if len(p.Readings) == 0 {
		return nil, unread(rec, texts)
	}
	read, err := blind.LoadReadings(p.Readings...)
	if err != nil {
		return nil, err
	}
	for _, text := range texts {
		if id := strings.TrimSuffix(path.Base(text), ".md"); read.Truths[id].File != text {
			return nil, fmt.Errorf("%s has no readings of the job %s with %s", strings.Join(p.Readings, " and "), id, text)
		}
	}
	return &read, read.Same(p.Root)
}

func unread(rec *Recording, texts []string) error {
	if len(texts) > 0 {
		return fmt.Errorf("%d jobs have an answer or a change that two readers have to judge first: --readings", len(texts))
	}
	if waiting := rec.unclear(); waiting > 0 {
		return fmt.Errorf("the check could not judge %d sessions, and two readers have to do it first: --readings", waiting)
	}
	return nil
}

func published(dir string) (*blind.Readings, error) {
	read, err := blind.LoadReadings(filepath.Join(dir, ReadingsFile))
	if err != nil {
		return nil, ignoreMissing(err)
	}
	return &read, nil
}

func writeReadings(dir string, readings *blind.Readings) error {
	path := filepath.Join(dir, ReadingsFile)
	if readings == nil {
		return ignoreMissing(os.Remove(path))
	}
	raw, err := result.JSON(readings)
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}
