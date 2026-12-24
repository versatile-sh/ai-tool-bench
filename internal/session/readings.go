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

// ReadingsFile has what the blind readers said about the free answers and the unclear changes of a published recording.
const ReadingsFile = "readings.json"

// The texts that only the readers get. TruthFolder has one for each job with a free answer, and ChangesFolder one for
// each job whose check can call a change unclear.
const (
	TruthFolder   = "sessions/readings/truth"
	ChangesFolder = "sessions/readings/changes"
)

const checkOfFiles = "code unchanged"

// Read returns the flat rows of a recording. Where readers judged a free answer or an unclear change, their decision counts.
// For an answer the check still decides whether the files were left alone, and what it said about the words stays beside it.
func (r *Recording) Read(readings *blind.Readings) ([]Measures, error) {
	out, rows := r.Measures(), r.Comparable()
	if readings == nil {
		readings = &blind.Readings{}
	}
	for i := range rows {
		row, m := &rows[i], &out[i]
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
	return out, nil
}

func (row *Row) failed(check string) bool {
	return slices.ContainsFunc(row.Checks, func(v Verdict) bool { return v.Name == check && !v.Passed })
}

func (r *Recording) asked(row *Row) string {
	task, _ := r.Tasks.Get(row.Task)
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
	free := []string{}
	for _, task := range p.Plan.Work(p.Size) {
		_, err := os.Stat(filepath.Join(p.Root, TruthFolder, task.ID+".md"))
		if err == nil {
			free = append(free, task.ID)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	if len(p.Readings) == 0 {
		return nil, unread(rec, free)
	}
	read, err := blind.LoadReadings(p.Readings...)
	if err != nil {
		return nil, err
	}
	for _, id := range free {
		if _, ok := read.Truths[id]; !ok {
			return nil, fmt.Errorf("%s has no readings of the job %s", strings.Join(p.Readings, " and "), id)
		}
	}
	return &read, read.Same(p.Root)
}

func unread(rec *Recording, free []string) error {
	if len(free) > 0 {
		return fmt.Errorf("%d jobs have a free answer, and two readers have to judge it first: --readings", len(free))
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
