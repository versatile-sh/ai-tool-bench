package session

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

func TestALabelOfLengthIsTakenFromTheTextThatWasAsked(t *testing.T) {
	sum := sha256.Sum256([]byte("who calls it"))
	old := &Asked{ID: "1", Style: "middle", SHA256: hex.EncodeToString(sum[:])}
	other := &Asked{ID: "2", Style: "middle", SHA256: "0"}
	rec := &Recording{
		Sessions: []Row{{Task: "job", Request: old}, {Task: "job", Request: other}, {Task: "job"}},
		Tasks:    result.Ordered[TaskText]{{Key: "job", Value: TaskText{Requests: []Wording{{ID: "1", Style: "middle", Text: "who calls it"}}}}},
	}
	rec.relabel([]Task{{ID: "job", Requests: []Wording{{ID: "1", Style: "short", Text: " who calls it\n"}}}})
	if got := rec.Sessions[0].Request.Style; got != "short" || old.Style != "middle" {
		t.Errorf("the session says %q", got)
	}
	if got := rec.Sessions[1].Request.Style; got != "middle" {
		t.Errorf("a session of another text says %q", got)
	}
	if got := rec.Tasks[0].Value.Requests[0].Style; got != "short" {
		t.Errorf("the job says %q", got)
	}
}
