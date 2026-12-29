//go:build go1.24

package values

import (
	"reflect"
	"testing"

	"github.com/d5/tengo/v2"
)

func compiled(t *testing.T, script string) *tengo.Compiled {
	t.Helper()
	c, err := tengo.NewScript([]byte(script)).Compile()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Run(); err != nil {
		t.Fatal(err)
	}
	return c
}

const script = `total := 3; name := "abc"; tmp_sum := 7; answer_raw := "x"; list := [1, 2]; my_tmp_one := 4; raw_text := "y"; tmpfile := "z"; draw := 5`

func is(t *testing.T, all map[string]interface{}, name string, want interface{}) {
	t.Helper()
	if got, ok := all[name]; !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("%s is %T %v, and it is there: %t", name, got, got, ok)
	}
}

func TestGivesAllValues(t *testing.T) {
	all := compiled(t, script).Values()
	for _, name := range []string{"total", "name", "list"} {
		if _, ok := all[name]; !ok {
			t.Errorf("%s is missing in %v", name, all)
		}
	}
}

func TestPrivateNamesStayInside(t *testing.T) {
	all := compiled(t, script).Values()
	for _, name := range []string{"tmp_sum", "answer_raw"} {
		if got, ok := all[name]; ok {
			t.Errorf("%s leaves the script with %v", name, got)
		}
	}
}

func TestOnlyTheStartAndTheEndCount(t *testing.T) {
	all := compiled(t, script).Values()
	for _, name := range []string{"my_tmp_one", "raw_text", "tmpfile", "draw"} {
		if _, ok := all[name]; !ok {
			t.Errorf("%s is missing in %v", name, all)
		}
	}
}

func TestValuesArePlainGoValues(t *testing.T) {
	all := compiled(t, script).Values()
	is(t, all, "total", int64(3))
	is(t, all, "name", "abc")
	is(t, all, "list", []interface{}{int64(1), int64(2)})
}

func TestASecondRunGivesNewValues(t *testing.T) {
	s := tengo.NewScript([]byte("double := size * 2"))
	if err := s.Add("size", 2); err != nil {
		t.Fatal(err)
	}
	c, err := s.Run()
	if err != nil {
		t.Fatal(err)
	}
	is(t, c.Values(), "double", int64(4))
	if err := c.Set("size", 5); err != nil {
		t.Fatal(err)
	}
	if err := c.Run(); err != nil {
		t.Fatal(err)
	}
	is(t, c.Values(), "double", int64(10))
}
