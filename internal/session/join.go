package session

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

const (
	withdrawnFolder = "withdrawn"
	withdrawnInputs = "inputs.toml"
)

// Joining puts recordings of one part into one new folder. It refuses a session that the plan would record in another
// way now, and it changes no number.
type Joining struct {
	Recorder
	// Recorded is the plan as it was at a recording, for rows that have only one fingerprint for everything.
	Recorded *Plan
	// From are the folders of the recordings.
	From []string
}

// Joined counts over all sides together, so it says nothing about any of them.
type Joined struct {
	// Sessions are in the new folder. Other checks than those of the plan gave the verdict of the Unjudged ones.
	Sessions, Unjudged int
	// Withdrawn counts the sessions that stay out, by job.
	Withdrawn map[string]int
}

// Join proves every session first, then copies its files and saves the new recording.
func (j *Joining) Join() (out Joined, err error) {
	if _, err := os.Stat(j.Out); err == nil || !errors.Is(err, fs.ErrNotExist) {
		return out, errors.Join(err, fmt.Errorf("%s is there already; a joined recording needs a new folder", j.Out))
	}
	now, err := j.Plan.prints()
	if err != nil {
		return out, err
	}
	then := now
	if j.Recorded != nil {
		if then, err = j.Recorded.prints(); err != nil {
			return out, err
		}
	}
	if j.guard, err = NewGuard(j.secrets(), j.Lookup); err != nil {
		return out, err
	}
	j.rec, out.Withdrawn = &Recording{Plan: now.plan, Part: j.Plan.Part}, map[string]int{}
	source := map[string]string{}
	for _, from := range j.From {
		rec, err := j.one(from, then, now, &out)
		if err == nil {
			err = j.rec.add(rec)
		}
		if err != nil {
			return out, fmt.Errorf("%s: %w", from, err)
		}
		for i := range rec.Sessions {
			if row := &rec.Sessions[i]; row.Status != Withheld {
				source[row.folder()] = from
			}
		}
	}
	out.Sessions = len(j.rec.Sessions)
	release, err := takeFolder(j.Out)
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, release()) }()
	for _, folder := range slices.Sorted(maps.Keys(source)) {
		if err := copyTree(filepath.Join(source[folder], folder), filepath.Join(j.Out, folder)); err != nil {
			return out, err
		}
	}
	j.Key = j.rec.SignIn == withKey
	return out, errors.Join(j.describe(), j.rec.save(j.guard, j.file()))
}

func (j *Joining) one(from string, then, now prints, out *Joined) (rec *Recording, err error) {
	path := filepath.Join(from, sessionsFile)
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	release, err := takeFolder(from)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, release()) }()
	_, rec, err = j.Plan.recording(path)
	if err != nil {
		return nil, err
	}
	kept := rec.Sessions[:0]
	for _, row := range rec.Sessions {
		if _, known := now.tasks[row.Task]; known {
			kept = append(kept, row)
			continue
		}
		if !j.Plan.withdrew(row.Task) {
			return nil, fmt.Errorf("the plan has no job %s, and no folder of %s says that it was withdrawn", row.Task, j.Plan.withdrawn())
		}
		out.Withdrawn[row.Task]++
	}
	rec.Sessions = kept
	_, rows, err := rec.outdated(then, now, false)
	for _, some := range rows {
		out.Unjudged += len(some)
	}
	return rec, err
}

func (r *Recording) add(other *Recording) error {
	if r.SignIn != "" && r.SignIn != other.SignIn {
		return fmt.Errorf("it was recorded with the sign-in %s and the one before with %s", other.SignIn, r.SignIn)
	}
	r.SignIn = other.SignIn
	for _, one := range other.Versions {
		if old, seen := r.Versions.Get(one.Key); seen && old != one.Value {
			return fmt.Errorf("the version of %s is %q, and %q in the one before", one.Key, one.Value, old)
		}
		r.Versions.Set(one.Key, one.Value)
	}
	for i := range other.Sessions {
		row := &other.Sessions[i]
		if n, _ := r.blocks(row.Task, row.Run); n > 0 {
			return fmt.Errorf("run %d of the job %s is in another folder too", row.Run, row.Task)
		}
		if slices.ContainsFunc(r.Sessions, func(old Row) bool { return old.Task == row.Task && old.Processors != row.Processors }) {
			return fmt.Errorf("the sessions of the job %s had another number of processors in another folder", row.Task)
		}
	}
	for i := range other.Sessions {
		for _, part := range other.Sessions[i].parts() {
			part.Start += len(r.Starts)
		}
	}
	r.Starts = append(r.Starts, other.Starts...)
	r.LostUSD += other.LostUSD + other.ReservedUSD
	r.Sessions = append(r.Sessions, other.Sessions...)
	return nil
}

func (p *Plan) withdrawn() string { return filepath.Join(filepath.Dir(p.Tasks), withdrawnFolder) }

func (p *Plan) withdrew(job string) bool {
	return Task{Dir: filepath.Join(p.Dir, p.withdrawn(), job)}.has("task.toml")
}

// TakeBack brings back the jobs that were recorded and then withdrawn, with the inputs that they had. Choose comes after it.
func (p *Plan) TakeBack() error {
	before := len(p.Queue)
	if err := p.loadTasks(p.withdrawn()); err != nil {
		return err
	}
	if len(p.Queue) == before {
		return fmt.Errorf("no job is in %s", p.withdrawn())
	}
	var had struct {
		Inputs map[string]Input `toml:"inputs"`
	}
	if err := strict(filepath.Join(p.Dir, p.withdrawn(), withdrawnInputs), &had); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	maps.Copy(p.Inputs, had.Inputs)
	return p.validateTasks()
}

// OnlyRecorded takes out the jobs without a session, such as those that came in the place of the withdrawn ones.
func (p *Plan) OnlyRecorded(rec *Recording) {
	p.Queue = slices.DeleteFunc(p.Queue, func(t Task) bool {
		return !slices.ContainsFunc(rec.Sessions, func(row Row) bool { return row.Task == t.ID })
	})
}
