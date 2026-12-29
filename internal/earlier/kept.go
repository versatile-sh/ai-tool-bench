package earlier

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// What is left of a recorded talk stands in Folder, in the folder of its job. Kept is written last and pins every other file.
const (
	Folder = "old"
	Kept   = "about.json"
	// Project is what the agent saved about the talk by itself. The instructions of the agent are in it, so it is not in Git.
	Project = "project"
	// Memory is what the agent wrote when it was asked to remember the talk, and Said has the requests and answers for people.
	Memory = "memory"
	Said   = "talk.json"
	// SecondMemory is what it wrote after the same talk when the person asked with the second sentence of the plan.
	SecondMemory = "second-memory"
	// Changed is what the talk changed in the project.
	Changed = "changes.patch"
	// Start is what changed in the project until the job begins: the change of the talk, or of somebody else after a talk that
	// changes nothing. It stands beside the job, where the recorder looks for it.
	Start = "start.patch"
)

// About says when and how a talk was recorded, and what it cost at list price.
type About struct {
	Recorded string `json:"recorded"`
	Agent    string `json:"agent"`
	Model    string `json:"model"`
	// Asked is the SHA-256 of File at that time, so a talk is never used with other requests.
	Asked   string  `json:"asked_sha256"`
	TalkUSD float64 `json:"talk_list_price_usd"`
	NoteUSD float64 `json:"note_list_price_usd"`
	// SecondUSD is the price of the note in SecondMemory.
	SecondUSD float64 `json:"second_note_list_price_usd,omitempty"`
	// Before says why each talk before this one did not count.
	Before []string `json:"talks_before,omitempty"`
	// Files has the SHA-256 of every other file in Folder.
	Files map[string]string `json:"files_sha256"`
}

// Exchange is one request and what the agent answered.
type Exchange struct {
	Asked    string `json:"asked"`
	Answered string `json:"answered"`
}

// Sum is the hash with which About pins a file.
func Sum(raw []byte) string { return fmt.Sprintf("%x", sha256.Sum256(raw)) }

// Files reads every file below the folder of a talk.
func Files(folder string) (map[string][]byte, error) {
	files, root := map[string][]byte{}, os.DirFS(folder)
	err := fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		files[name], err = fs.ReadFile(root, name)
		return err
	})
	return files, err
}

// Check refuses a recorded talk that another model, another agent or other requests made, and one whose files are not what they
// were. When only files are missing that are not in Git, the error is fs.ErrNotExist too.
func Check(job, model, agent string) error {
	if err := check(job, model, agent); err != nil {
		return fmt.Errorf("the talk before %s: %w; to record another one, move the folder %s of this job away and run go run ./cmd/earlier", filepath.Base(job), err, Folder)
	}
	return nil
}

func check(job, model, agent string) error {
	files, err := Files(filepath.Join(job, Folder))
	if err != nil {
		return err
	}
	beside := os.DirFS(job)
	asked, err := fs.ReadFile(beside, File)
	if err != nil {
		return err
	}
	about := About{}
	if err := json.Unmarshal(files[Kept], &about); err != nil {
		return fmt.Errorf("%s: %w", Kept, err)
	}
	delete(files, Kept)
	switch start, _ := fs.ReadFile(beside, Start); {
	case about.Model != model || about.Agent != agent:
		return fmt.Errorf("%s answered in version %s of the agent, and the plan has %s and version %s", about.Model, about.Agent, model, agent)
	case about.Asked != Sum(asked):
		return fmt.Errorf("it was recorded with other requests than the ones in %s", File)
	case about.Files[Changed] != "" && about.Files[Changed] != Sum(start):
		return fmt.Errorf("%s is not what the talk changed", Start)
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if about.Files[name] != Sum(files[name]) {
			return fmt.Errorf("%s is not a file that was recorded", name)
		}
	}
	lost := slices.DeleteFunc(slices.Sorted(maps.Keys(about.Files)), func(name string) bool { _, here := files[name]; return here })
	for _, name := range lost {
		if !strings.HasPrefix(name, Project+"/") {
			return fmt.Errorf("%s is missing", name)
		}
	}
	if len(lost) > 0 {
		return fmt.Errorf("%w: %s, which is not in Git because the instructions of the agent are in it", fs.ErrNotExist, lost[0])
	}
	return nil
}
