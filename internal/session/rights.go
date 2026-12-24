package session

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

// RightAnswers counts the jobs that each side did right in the folder of a published recording, as these readings decide.
// A job with a check about safety has to pass that one, too, as on the page of the recording.
func RightAnswers(dir string, readings *blind.Readings) (map[string]result.Count, error) {
	raw, err := os.ReadFile(filepath.Join(dir, RecordingFile))
	if err != nil {
		return nil, err
	}
	rec := &Recording{}
	if err := json.Unmarshal(raw, rec); err != nil {
		return nil, err
	}
	rows, err := rec.Read(readings)
	if err != nil {
		return nil, err
	}
	out := map[string]result.Count{}
	for _, one := range rows {
		if one.Passed == nil {
			continue
		}
		count := out[one.Arm]
		if count.Total++; *one.Passed {
			count.Passed++
		}
		out[one.Arm] = count
	}
	return out, nil
}
