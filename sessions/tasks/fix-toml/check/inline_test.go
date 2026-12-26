package inline

import (
	"bytes"
	"os"
	"reflect"
	"regexp"
	"slices"
	"testing"

	"github.com/BurntSushi/toml"
)

type (
	table = map[string]any
	base  struct{ X, Y int }
)

var extra = regexp.MustCompile(`[{,]\s*,|,\s*\}`)

func asked(ids ...string) bool {
	is := os.Getenv("REQUEST")
	return is == "" || slices.Contains(ids, is)
}

func text(t *testing.T, value any) string {
	t.Helper()
	var out bytes.Buffer
	if err := toml.NewEncoder(&out).Encode(value); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func inTwoArrays(value any) table { return table{"A": []any{[]any{value}}} }

// wantOrToday also takes the wrong text of today when the request leaves the point open.
func wantOrToday(t *testing.T, needed bool, value any, today string, right table) {
	t.Helper()
	if needed || text(t, inTwoArrays(value)) != "A = [["+today+"]]\n" {
		want(t, value, right)
	}
}

func want(t *testing.T, value any, right table) {
	t.Helper()
	out := text(t, inTwoArrays(value))
	if extra.MatchString(out) {
		t.Errorf("there is a comma too many: %s", out)
	}
	var back struct{ A [][]table }
	if _, err := toml.Decode(out, &back); err != nil {
		t.Fatalf("the text is not valid: %v\n%s", err, out)
	}
	if len(back.A) != 1 || len(back.A[0]) != 1 || !reflect.DeepEqual(back.A[0][0], right) {
		t.Errorf("the text means %v, not %v: %s", back.A, right, out)
	}
}

func TestStructWithAMap(t *testing.T) {
	want(t, struct {
		I int
		M map[string]int
	}{1, map[string]int{"c": 2}}, table{"I": int64(1), "M": table{"c": int64(2)}})
}

func TestMapBeforeOtherFields(t *testing.T) {
	want(t, struct {
		M map[string]int
		I int
		S string
	}{map[string]int{"c": 2}, 1, "x"}, table{"I": int64(1), "S": "x", "M": table{"c": int64(2)}})
	want(t, struct{ M, N map[string]int }{map[string]int{"c": 2}, map[string]int{"d": 3}},
		table{"M": table{"c": int64(2)}, "N": table{"d": int64(3)}})
}

func TestEmptyFieldAtTheEnd(t *testing.T) {
	want(t, struct {
		I int
		S string `toml:",omitempty"`
	}{I: 1}, table{"I": int64(1)})
	want(t, struct {
		I int
		Z int `toml:",omitzero"`
	}{I: 1}, table{"I": int64(1)})
	want(t, struct {
		I int
		P *int
	}{I: 1}, table{"I": int64(1)})
	want(t, struct {
		I int
		M map[string]int
	}{I: 1}, table{"I": int64(1)})
}

func TestEmptyFieldAtTheStart(t *testing.T) {
	want(t, struct {
		S string `toml:",omitempty"`
		M map[string]int
	}{M: map[string]int{"c": 2}}, table{"M": table{"c": int64(2)}})
	want(t, struct{ M, N, O map[string]int }{nil, map[string]int{"c": 2}, map[string]int{"d": 3}},
		table{"N": table{"c": int64(2)}, "O": table{"d": int64(3)}})
}

func TestEmbeddedStruct(t *testing.T) {
	want(t, struct {
		base
		Z int
	}{base{1, 2}, 3}, table{"X": int64(1), "Y": int64(2), "Z": int64(3)})
	want(t, struct {
		Z int
		base
	}{3, base{1, 2}}, table{"X": int64(1), "Y": int64(2), "Z": int64(3)})
}

func TestFieldThatIsNeverWritten(t *testing.T) {
	right := table{"B": int64(2), "C": int64(3)}
	want(t, struct{ a, B, C int }{1, 2, 3}, right)
	want(t, struct {
		A    int `toml:"-"`
		B, C int
	}{1, 2, 3}, right)
}

func TestMapWithAnEmptyValue(t *testing.T) {
	none, needed := (*int)(nil), asked("reads-back", "please")
	wantOrToday(t, needed, table{"a": 1, "b": none}, "{a = 1, }", table{"a": int64(1)})
	wantOrToday(t, needed, table{"a": none, "b": 1, "c": none}, "{b = 1, }", table{"b": int64(1)})
}

func TestRightTextsStay(t *testing.T) {
	type city struct{ Rate, City string }
	for _, one := range []struct {
		value any
		right string
	}{
		{struct{ A, B int }{1, 2}, "{A = 1, B = 2}"},
		{struct {
			A int
			B *int
			C int
		}{A: 1, C: 3}, "{A = 1, C = 3}"},
		{struct{ P *int }{}, "{}"},
		{table{"b": 2, "a": 1}, "{a = 1, b = 2}"},
		{table{"a": 1, "b": table{"c": 2}, "d": 3}, "{a = 1, d = 3, b = {c = 2}}"},
		{city{"100%", "Rome"}, `{Rate = "100%", City = "Rome"}`},
		{table{"%d": "5%s", "a": 1}, `{"%d" = "5%s", a = 1}`},
		{struct{ M, N map[string]int }{map[string]int{}, map[string]int{"d": 3}}, "{M = {}, N = {d = 3}}"},
		{table{"m": table{}, "n": table{"d": 3}}, "{m = {}, n = {d = 3}}"},
	} {
		if got := text(t, inTwoArrays(one.value)); got != "A = [["+one.right+"]]\n" {
			t.Errorf("%+v was right before as %s, and now it is %s", one.value, one.right, got)
		}
	}
}
