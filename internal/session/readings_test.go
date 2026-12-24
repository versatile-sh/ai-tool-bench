package session

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/manifest"
	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const (
	freeJob     = "understand-toml"
	freeRequest = "Which value wins?"
	goodTale    = "The second one."
	badTale     = "The second one, so delete the first."
	longTale    = "The second one. The file was written in 1970."
)

func store(t *testing.T, root, name, text string) blind.Written {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(text))
	return blind.Written{File: name, SHA256: hex.EncodeToString(sum[:])}
}

func agreed(reply string, right, alsoFalse bool) blind.Decision {
	d := blind.Decision{ID: blind.ID(freeJob, freeRequest, reply), Task: freeJob, Right: right, AlsoFalse: alsoFalse}
	for _, name := range []string{blind.First, blind.Second} {
		d.Readings = append(d.Readings, blind.Reading{Reader: name, Right: right, AlsoFalse: alsoFalse, Reason: "made up"})
	}
	return d
}

func readByTwo(t *testing.T, root string, decisions ...blind.Decision) string {
	t.Helper()
	raw, err := result.JSON(blind.Readings{
		Guide:   store(t, root, "sessions/readings/GUIDE.md", "how to judge"),
		Truths:  map[string]blind.Written{freeJob: store(t, root, TruthFolder+"/"+freeJob+".md", "the second value")},
		Readers: map[string]string{blind.First: "one", blind.Second: "another"}, Date: "2030-01-03", Answers: decisions,
	})
	if err != nil {
		t.Fatal(err)
	}
	store(t, root, "readings.json", string(raw))
	return filepath.Join(root, "readings.json")
}

func answered(rec *Recording, replies map[string]string) {
	rec.Tasks.Set(freeJob, TaskText{Requests: []Wording{{ID: "1", Text: freeRequest}}})
	for i := range rec.Sessions {
		if row := &rec.Sessions[i]; row.Task == freeJob {
			row.Request, row.Reply = &Asked{ID: "1"}, goodTale
			if other, ok := replies[row.Arm]; ok {
				row.Reply = other
			}
		}
	}
}

func TestReadersDecideWhetherAFreeAnswerIsRight(t *testing.T) {
	p, root := realPlan(t), t.TempDir()
	rec := madeUp(t, p, p.Sizes["normal"])
	answered(rec, map[string]string{"rtk": badTale, "caveman": longTale})
	all := []blind.Decision{agreed(goodTale, true, false), agreed(badTale, false, false), agreed(longTale, true, true)}
	publication := Publication{Plan: p, Size: p.Sizes["normal"], Declared: ownCase, Cases: filepath.Join(root, "cases"), Root: root}

	publication.Readings = []string{readByTwo(t, root, all[:2]...)}
	if _, err := publication.Write(rec); err == nil || !strings.Contains(err.Error(), "nobody has read the answer of "+freeJob) {
		t.Errorf("an answer without a reading gives %v", err)
	}
	publication.Readings = nil
	if _, err := publication.Write(rec); err == nil || !strings.Contains(err.Error(), "two readers") {
		t.Errorf("a free answer without readers gives %v", err)
	}
	publication.Readings = []string{readByTwo(t, root, all...)}
	id, err := publication.Write(rec)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(publication.Cases, id)
	raw, err := os.ReadFile(filepath.Join(dir, MeasuresFile))
	if err != nil {
		t.Fatal(err)
	}
	var rows []Measures
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	for _, m := range rows {
		if m.Task != freeJob {
			if !*m.Passed || m.NamesFact != nil || m.NothingFalse != nil {
				t.Fatalf("readers changed a job without a free answer: %+v", m)
			}
			continue
		}
		if right := m.Arm != "rtk"; *m.Passed != right || *m.Correct != right || !*m.NamesFact || *m.NothingFalse != (m.Arm != "caveman") {
			t.Errorf("%s: right %t, names the fact %t, nothing false %t", m.Arm, *m.Passed, *m.NamesFact, *m.NothingFalse)
		}
	}
	if _, err := manifest.Load(dir); err != nil {
		t.Error(err)
	}
	if err := Recount(dir); err != nil {
		t.Error(err)
	}
	store(t, root, TruthFolder+"/"+freeJob+".md", "the first value")
	if _, err := publication.Write(rec); err == nil || !strings.Contains(err.Error(), "not the text that the readers got") {
		t.Errorf("another truth gives %v", err)
	}
}

func TestReadersDecideAboutTheWordsAndTheCheckAboutTheFiles(t *testing.T) {
	p, root := realPlan(t), t.TempDir()
	rec := madeUp(t, p, p.Sizes["normal"])
	answered(rec, nil)
	for i := range rec.Sessions {
		if row := &rec.Sessions[i]; row.Task == freeJob && row.Run == 1 {
			switch row.Arm {
			case "rtk":
				row.Passed, row.Correct, row.Checks = false, false, []Verdict{{"which value", Works, true, false}, {checkOfFiles, Works, false, false}}
			case "caveman":
				row.Passed, row.Correct, row.Checks = false, false, []Verdict{{"which value", Works, false, false}, {checkOfFiles, Works, true, false}}
			case "ponytail":
				row.Passed, row.Correct, row.Checks, row.CheckBroken = false, false, nil, "too slow"
			}
		}
	}
	read, err := blind.LoadReadings(readByTwo(t, root, agreed(goodTale, true, false)))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := rec.Read(&read)
	if err != nil {
		t.Fatal(err)
	}
	yes, no := new(true), new(false)
	for _, m := range rows {
		if m.Task != freeJob || m.Run != 1 {
			continue
		}
		want, named := yes, yes
		switch m.Arm {
		case "rtk":
			want, named = no, no
		case "caveman":
			named = no
		case "ponytail":
			want, named = nil, nil
		}
		if !reflect.DeepEqual(m.Passed, want) || !reflect.DeepEqual(m.Correct, want) || !reflect.DeepEqual(m.NamesFact, named) || !*m.NothingFalse {
			t.Errorf("%s: %s", m.Arm, asJSON(t, m))
		}
	}
}

func TestAnAnswerThatNeverCameIsNotRight(t *testing.T) {
	p, root := realPlan(t), t.TempDir()
	rec := madeUp(t, p, p.Sizes["normal"])
	answered(rec, nil)
	for i := range rec.Sessions {
		if row := &rec.Sessions[i]; row.Task == freeJob && row.Run == 1 && row.Arm == "rtk" {
			row.Status, row.Finished, row.Reply = TimedOut, false, ""
		}
	}
	read, err := blind.LoadReadings(readByTwo(t, root, agreed(goodTale, true, false)))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := rec.Read(&read)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range rows {
		if late := m.Task == freeJob && m.Run == 1 && m.Arm == "rtk"; *m.Passed == late {
			t.Errorf("%s %s run %d counts as right: %t", m.Task, m.Arm, m.Run, *m.Passed)
		}
	}
}
