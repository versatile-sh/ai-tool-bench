package session

import (
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/sandbox"
)

func TestTwoPlansRecordAtOnceAndBothStopAtTheLimit(t *testing.T) {
	var (
		account sync.Mutex
		used    int
		meet    sync.WaitGroup
		runs    sync.WaitGroup
		once    [2]sync.Once
		took    [2]*Recording
		stopped [2]error
	)
	meet.Add(2)
	recorders := [2]*Recorder{}
	for i := range recorders {
		s := newStage()
		s.say = func(string, sandbox.Box) ([]string, int) {
			once[i].Do(meet.Done)
			meet.Wait()
			account.Lock()
			defer account.Unlock()
			if used++; used > 14 {
				return []string{`{"event":"end","final":{"api_status":429}}`}, 0
			}
			return []string{goodEnd}, 0
		}
		recorders[i] = recorder(t, s, 9, 1000)
		recorders[i].Plan.OrderSeed = []string{"first", "second"}[i]
		recorders[i].Plan.Queue[0].Prompt = recorders[i].Plan.OrderSeed
	}
	for i, r := range recorders {
		runs.Go(func() { took[i], stopped[i] = r.Record(t.Context()) })
	}
	runs.Wait()
	good := 0
	for i, rec := range took {
		if !errors.Is(stopped[i], ErrLimit) || rec == nil {
			t.Fatalf("recorder %d ended with %v", i, stopped[i])
		}
		if len(rec.Sessions)%3 != 0 || rec.ReservedUSD != 0 || rec.Plan == took[1-i].Plan {
			t.Errorf("recorder %d left %d sessions and $%v open", i, len(rec.Sessions), rec.ReservedUSD)
		}
		if text, _ := rec.Tasks.Get("t"); text.Prompt != recorders[i].Plan.OrderSeed {
			t.Errorf("recorder %d kept the prompt %q", i, text.Prompt)
		}
		good += len(rec.Sessions) - len(slices.DeleteFunc(slices.Clone(rec.Sessions), func(row Row) bool { return row.Status == Ended }))
	}
	if good != 14 {
		t.Errorf("%d good sessions are kept, 14 were answered", good)
	}
}

func TestAFolderBelongsToOneRecorder(t *testing.T) {
	r := recorder(t, newStage(), 1, 100)
	release, err := takeFolder(r.Out)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Record(t.Context()); !errors.Is(err, ErrTaken) {
		t.Errorf("a second recorder got %v", err)
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
	record(t, r)
}
