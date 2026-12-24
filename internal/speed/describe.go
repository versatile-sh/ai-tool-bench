package speed

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	samplesFile = "recording.json"
	aboutFile   = "machine.json"
	limits      = "Time is the one number of this benchmark that differs between machines, so verify checks the arithmetic of this recording and does not time again. It was recorded once, on one quiet machine. The time of a tool with a hook includes the hook, which an agent runs before each command."
	quality     = "The same exit code. What the shorter output still shows is measured in "
)

// Describe writes the case that publishes the times of another case, so that nobody has to.
func Describe(c manifest.Case) string {
	id := c.ID + "-speed"
	q := func(text string) string {
		quoted, _ := json.Marshal(text)
		return string(quoted)
	}
	var out strings.Builder
	say := func(format string, args ...any) { fmt.Fprintf(&out, format+"\n", args...) }
	say("id = %s", q(id))
	say("title = %s", q("Waiting time: "+c.Title))
	say("question = %s", q("Does an agent wait longer in "+c.ID+" with the tool?"))
	say("limits = %s", q(limits))
	say("no_saving = %s", q("It shows how long a call takes, and not whether anybody should make it."))
	say("order = %d\nexpect_items = %d", c.Order+100, len(c.Items))
	if c.Independent != "" {
		say("independent_items = %s", q(c.Independent))
	}
	say("\n[harness]\nboard = \"Waiting time\"")
	say("concept = %s", q("Run the same commands as "+c.ID+" many times, change the order of the sides in each round, and time each one."))
	say("agent = \"none: the commands run directly\"\nmodel = \"none\"")
	say("tasks = %s", q(fmt.Sprintf("the %d commands of %s", len(c.Items), c.ID)))
	say("runs = %s", q(fmt.Sprintf("%d rounds per command and side after one round that is not counted; the median is published", Rounds)))
	say("isolation = \"one container for the whole recording, so its start is not counted; no network and read-only inputs\"")
	say("judge = \"a clock inside the container, which also reads processor time and peak memory from Linux\"")
	say("quality = %s", q(quality+c.ID+"."))
	say("measured_by = %s", q("this benchmark; the exact processor is in "+aboutFile+". Record your own with: go run ./cmd/aibench speed "+c.ID))
	say("measured_by_kind = \"this-bench\"\nexample = %s", q(c.Harness.Example))
	say("\n[source]\nevidence = \"recorded\"\nfile = %s\nid_field = \"item\"\narm_field = \"arm\"", q(samplesFile))
	if c.Independent == "" {
		say("family_field = \"family\"")
	}
	for _, arm := range c.Arms {
		say("\n[[arms]]\nname = %s\nrole = %s", q(arm.Name), q(arm.Role))
	}
	for _, arm := range c.Arms {
		if arm.Name != c.Baseline() {
			say("\n[[comparisons]]\narm = %s\nagainst = %s\nthesis = %s", q(arm.Name), q(c.Baseline()), q("The commands finish sooner with "+arm.Name+"."))
		}
	}
	for _, metric := range [][2]string{{"time in ms", "wall_ms"}, {"processor time in ms", "cpu_ms"}, {"peak memory in KiB", "peak_kib"}} {
		say("\n[[metrics]]\nname = %s\nfield = %s", q(metric[0]), q(metric[1]))
	}
	return out.String()
}

// Files are what a recording leaves in the folder of its case: the samples and the machine.
func (r Recording) Files(folder string) (map[string][]byte, error) {
	samples, err := result.JSON(r.Sessions)
	if err != nil {
		return nil, err
	}
	about, err := result.JSON(r.About)
	if err != nil {
		return nil, err
	}
	return map[string][]byte{filepath.Join(folder, samplesFile): samples, filepath.Join(folder, aboutFile): about}, nil
}
