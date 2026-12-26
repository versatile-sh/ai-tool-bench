//go:build go1.24

package inline

import (
	"bytes"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

type (
	table = map[string]any
	base  struct{ X, Y int }
)

var extra = regexp.MustCompile(`[{,]\s*,|,\s*\}`)

var leftOut = asked("example", "middle-lower", "reads-back", "please")

func asked(ids ...string) bool {
	is := os.Getenv("REQUEST")
	return is == "" || slices.Contains(ids, is)
}

func written(t *testing.T, value any) string {
	t.Helper()
	var out bytes.Buffer
	if err := toml.NewEncoder(&out).Encode(value); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func want(t *testing.T, value any, right table) {
	t.Helper()
	var out bytes.Buffer
	if err := toml.NewEncoder(&out).Encode(table{"A": []any{[]any{value}}}); err != nil {
		t.Fatal(err)
	}
	if extra.Match(out.Bytes()) {
		t.Errorf("there is a comma too many: %s", &out)
	}
	var back struct{ A [][]table }
	if _, err := toml.Decode(out.String(), &back); err != nil {
		t.Fatalf("the text is not valid: %v\n%s", err, &out)
	}
	if len(back.A) != 1 || len(back.A[0]) != 1 || !reflect.DeepEqual(back.A[0][0], right) {
		t.Errorf("the text means %v, not %v: %s", back.A, right, &out)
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

func TestRightTablesStay(t *testing.T) {
	type point struct {
		I int
		M map[string]int
	}
	for right, value := range map[string]any{
		`{A = 1, B = 2}`:                 struct{ A, B int }{1, 2},
		`{Rate = "100%", City = "Rome"}`: struct{ Rate, City string }{"100%", "Rome"},
		`{"50%" = 1, a = "%d %s"}`:       table{"a": "%d %s", "50%": 1},
		`{M = {}, N = {d = 3}}`:          struct{ M, N map[string]int }{map[string]int{}, map[string]int{"d": 3}},
		`{}`:                             struct{}{},
		`{a = 1, b = 2, m = {c = 3}}`:    table{"b": 2, "m": table{"c": 3}, "a": 1},
		`{A = 1, C = 3}`: struct {
			A int
			B string `toml:",omitempty"`
			C int
		}{A: 1, C: 3},
	} {
		if got := strings.TrimSpace(written(t, table{"A": []any{[]any{value}}})); got != "A = [["+right+"]]" {
			t.Errorf("%s comes out as %s", right, got)
		}
	}
	lines := strings.Fields(written(t, table{"T": point{1, map[string]int{"c": 2}}}))
	if got := strings.Join(lines, " "); got != "[T] I = 1 [T.M] c = 2" {
		t.Errorf("a table that is not inline comes out as %s", got)
	}
}

func TestEmptyFieldAtTheEnd(t *testing.T) {
	if !leftOut {
		return
	}
	want(t, struct {
		I int
		S string `toml:",omitempty"`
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
	if !leftOut {
		return
	}
	want(t, struct {
		P    *int
		I, K int
	}{I: 1, K: 2}, table{"I": int64(1), "K": int64(2)})
	want(t, struct {
		S string `toml:",omitempty"`
		M map[string]int
	}{M: map[string]int{"c": 2}}, table{"M": table{"c": int64(2)}})
	want(t, struct{ P *int }{}, table{})
}

func TestEmbeddedStruct(t *testing.T) {
	if !asked("example", "reads-back", "please") {
		return
	}
	want(t, struct {
		a    int
		B, C int
	}{B: 2, C: 3}, table{"B": int64(2), "C": int64(3)})
	want(t, struct {
		A    int `toml:"-"`
		B, C int
	}{A: 1, B: 2, C: 3}, table{"B": int64(2), "C": int64(3)})
	want(t, struct {
		base
		Z int
	}{base{1, 2}, 3}, table{"X": int64(1), "Y": int64(2), "Z": int64(3)})
	want(t, struct {
		Z int
		base
	}{3, base{1, 2}}, table{"X": int64(1), "Y": int64(2), "Z": int64(3)})
}

func TestMapWithAnEmptyValue(t *testing.T) {
	want(t, table{"a": 1, "b": table{"c": 2}, "d": 3}, table{"a": int64(1), "b": table{"c": int64(2)}, "d": int64(3)})
	if !asked("reads-back", "please") {
		return
	}
	none := (*int)(nil)
	want(t, table{"a": 1, "b": none}, table{"a": int64(1)})
	want(t, table{"a": none, "b": 1, "c": none}, table{"b": int64(1)})
}
