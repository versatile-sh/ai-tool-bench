package short

import (
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func ids(n int) []uuid.UUID {
	list := make([]uuid.UUID, n)
	for i := range list {
		list[i] = uuid.Must(uuid.NewV7())
	}
	return list
}

type rows struct {
	values []interface{}
	at     int
}

func (r *rows) Next() bool { r.at++; return r.at <= len(r.values) }

func (r *rows) Scan(dest ...interface{}) error {
	return dest[0].(sql.Scanner).Scan(r.values[r.at-1])
}

func (r *rows) Err() error   { return nil }
func (r *rows) Close() error { return nil }

func TestRowWithoutAUuid(t *testing.T) {
	list := ids(2)
	got, err := uuid.Column(&rows{values: []interface{}{list[0].String(), nil, list[1].String(), ""}})
	if err != nil || len(got) != 4 {
		t.Fatalf("got %v %v", got, err)
	}
	if got[0] != list[0] || got[1] != uuid.Nil || got[2] != list[1] || got[3] != uuid.Nil {
		t.Fatalf("a row without a UUID got one: %v", got)
	}
}

func TestPointersToAList(t *testing.T) {
	list := ids(3)
	for i, p := range uuid.Pointers(list) {
		if *p != list[i] {
			t.Fatalf("place %d points to %v and not to %v", i, *p, list[i])
		}
	}
}

func TestSecondAddressOfAPage(t *testing.T) {
	long := "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	id := uuid.MustParse(long)
	for _, text := range []string{long, id.Short()} {
		if got, err := uuid.ParseLink(text); err != nil || got != id {
			t.Fatalf("%q gives %v %v", text, got, err)
		}
	}
	for _, text := range []string{strings.ToUpper(long), "{" + long + "}", "x" + long + "y", strings.Replace(long, "-", "", -1), "urn:uuid:" + long} {
		if got, err := uuid.ParseLink(text); err == nil {
			t.Fatalf("%q is a second address of %v", text, got)
		}
	}
}

func TestUuidWithoutATime(t *testing.T) {
	random := []uuid.UUID{uuid.MustParse("f47ac10b-58cc-4372-a567-0e02b2c3d479"), uuid.MustParse("ffffffff-ffff-4fff-bfff-ffffffffffff")}
	if got := uuid.Since(random, time.Unix(-9e9, 0)); len(got) != 0 {
		t.Fatalf("random UUIDs have a time: %v", got)
	}
}

func TestSameMillisecond(t *testing.T) {
	for i := 0; i < 50; i++ {
		t0 := time.Now().Truncate(time.Millisecond).Add(999 * time.Microsecond)
		id := uuid.MustParse("00000000-0000-7000-8000-000000000000")
		for j, milli := 5, t0.UnixNano()/1e6; j >= 0; j-- {
			id[j] = byte(milli)
			milli >>= 8
		}
		if len(uuid.Since([]uuid.UUID{id}, t0)) != 1 {
			t.Fatal("a UUID of the same millisecond is left out")
		}
	}
	old := ids(1)
	if len(uuid.Since(old, time.Now().Add(time.Hour))) != 0 {
		t.Fatal("a UUID of now is in the list of the next hour")
	}
}

func TestNumberThatIsTooLarge(t *testing.T) {
	if id, err := uuid.ParseShort(strings.Repeat("z", 22)); err == nil {
		t.Fatalf("read as %v", id)
	}
}

func TestOriginalAfterShort(t *testing.T) {
	id := uuid.MustParse("f47ac10b-58cc-0372-8567-0e02b2c3d479")
	first := id.Short()
	if id.String() != "f47ac10b-58cc-0372-8567-0e02b2c3d479" || id.Short() != first {
		t.Fatal("Short has changed the UUID")
	}
}

func TestOrderOfTheBytes(t *testing.T) {
	list := ids(50)
	newest := uuid.Newest(list, 50)
	for i := range newest {
		if newest[i] != list[len(list)-1-i] {
			t.Fatalf("place %d is wrong", i)
		}
	}
}

func TestLargestNumber(t *testing.T) {
	text := uuid.Max.Short()
	if back, err := uuid.ParseShort(text); err != nil || len(text) != 22 || back != uuid.Max {
		t.Fatalf("%q gives %v %v", text, back, err)
	}
}

func TestListStaysAsItIs(t *testing.T) {
	list := ids(5)
	before := append([]uuid.UUID(nil), list...)
	uuid.Newest(list, 3)
	for i := range list {
		if list[i] != before[i] {
			t.Fatalf("place %d has changed", i)
		}
	}
}

func TestLastPart(t *testing.T) {
	list := ids(5)
	next := list[3]
	chunks, err := uuid.Chunks(list[:3], 2)
	if err != nil || len(chunks) != 2 {
		t.Fatalf("%d parts, %v", len(chunks), err)
	}
	_ = append(chunks[1], uuid.Nil)
	if list[3] != next {
		t.Fatal("the list behind the last part has changed")
	}
}
