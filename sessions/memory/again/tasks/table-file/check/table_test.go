//go:build go1.24

package table

import (
	"encoding/csv"
	"reflect"
	"strings"
	"testing"

	"github.com/thedevsaddam/gojsonq/v2"
)

const data = `{"items": [
	{"name": "lamp", "price": 12.5, "shelf": "A"},
	{"name": "desk; oak", "price": 300, "shelf": null},
	{"name": "chair", "price": 45}
]}`

func query() *gojsonq.JSONQ { return gojsonq.New().FromString(data).From("items") }

func is(t *testing.T, j *gojsonq.JSONQ, columns []string, want ...[]string) {
	t.Helper()
	text, err := j.CSV(columns...)
	if err != nil {
		t.Fatal(err)
	}
	read := csv.NewReader(strings.NewReader(text))
	read.Comma = ';'
	got, err := read.ReadAll()
	if err != nil || !reflect.DeepEqual(got, append([][]string{columns}, want...)) {
		t.Errorf("the table is %q, %v, from\n%s", got, err, text)
	}
}

func TestColumnsAndRows(t *testing.T) {
	is(t, query().Where("name", "=", "lamp"), []string{"name", "price"}, []string{"lamp", "12.5"})
}

func TestAMissingValueHasOurMark(t *testing.T) {
	is(t, query().Where("name", "=", "chair"), []string{"name", "shelf"}, []string{"chair", "n/a"})
}

func TestNullHasOurMark(t *testing.T) {
	is(t, query().Where("price", "=", 300), []string{"price", "shelf"}, []string{"300", "n/a"})
}

func TestAFilterStillCounts(t *testing.T) {
	text, err := query().Where("price", "<", 100).CSV("name")
	if err != nil || !strings.Contains(text, "lamp") || !strings.Contains(text, "chair") || strings.Contains(text, "desk") {
		t.Errorf("the table is %q, %v", text, err)
	}
}

func TestASemicolonInsideAText(t *testing.T) {
	is(t, query().Where("price", "=", 300), []string{"name", "price"}, []string{"desk; oak", "300"})
}

func TestTheOrderOfTheColumns(t *testing.T) {
	text, err := query().CSV("shelf", "price", "name")
	first, _, _ := strings.Cut(text, "\n")
	if a, b, c := strings.Index(first, "shelf"), strings.Index(first, "price"), strings.Index(first, "name"); err != nil || a < 0 || b < a || c < b {
		t.Errorf("the first line is %q, %v", first, err)
	}
}
