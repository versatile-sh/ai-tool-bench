//go:build go1.24

package order

import (
	"strings"
	"testing"

	"github.com/thedevsaddam/gojsonq/v2"
)

func names(t *testing.T, list any) string {
	t.Helper()
	items, ok := list.([]any)
	if !ok {
		t.Fatalf("the result is %T", list)
	}
	var all strings.Builder
	for _, one := range items {
		all.WriteString(one.(map[string]any)["name"].(string))
	}
	return all.String()
}

func source() []any {
	return []any{map[string]any{"name": "b", "rank": 2.0}, map[string]any{"name": "c", "rank": 3.0}, map[string]any{"name": "a", "rank": 1.0}, map[string]any{"name": "d", "rank": 2.0}}
}

func TestSourceKeepsItsOrder(t *testing.T) {
	for order, right := range map[string]string{"asc": "abdc", "desc": "cbda"} {
		data := source()
		if got := names(t, gojsonq.New().FromInterface(data).SortBy("rank", order).Get()); got != right {
			t.Errorf("%s gives %s, not %s", order, got, right)
		}
		if got := names(t, any(data)); got != "bcad" {
			t.Errorf("the source has the order %s after %s", got, order)
		}
	}
}

func TestNextQuerySeesTheOldOrder(t *testing.T) {
	q := gojsonq.New().FromString(`{"items":[{"name":"b","p":2},{"name":"c","p":3},{"name":"a","p":1}]}`)
	if got := names(t, q.From("items").SortBy("p").Get()); got != "abc" {
		t.Errorf("sorted it is %s", got)
	}
	if got := names(t, q.Reset().From("items").Get()); got != "bca" {
		t.Errorf("after Reset it is %s", got)
	}
}

func TestSortingStillWorks(t *testing.T) {
	q := gojsonq.New().FromString(`{"items":[{"name":"b","p":2},{"name":"c","p":3},{"name":"a","p":1},{"name":"d","p":9}]}`)
	if got := names(t, q.From("items").Where("p", "<", 5).SortBy("name", "desc").Limit(2).Get()); got != "cb" {
		t.Errorf("with a condition and a limit it is %s", got)
	}
	if q := gojsonq.New().FromString(`{"items":[{"name":{"first":"b"}},{"name":{"first":"c"}}]}`).From("items").SortBy("name.middle"); q.Get() == nil || q.Error() == nil {
		t.Error("a property that is not there gives no error")
	}
}
