//go:build go1.24

package lists

import (
	"reflect"
	"testing"

	"dario.cat/mergo"
)

func merged(t *testing.T, before, from map[string]any, options ...func(*mergo.Config)) map[string]any {
	t.Helper()
	if err := mergo.Merge(&before, from, options...); err != nil {
		t.Fatal(err)
	}
	return before
}

func TestEmptyListKeepsTheOldOne(t *testing.T) {
	ports := map[string][]int{"ports": {80}, "other": {1}}
	if err := mergo.Merge(&ports, map[string][]int{"ports": {}}, mergo.WithOverride); err != nil || !reflect.DeepEqual(ports, map[string][]int{"ports": {80}, "other": {1}}) {
		t.Errorf("the map is %v, %v", ports, err)
	}
}

func TestMapsOfAnyKind(t *testing.T) {
	got := merged(t, map[string]any{"a": []int{1}, "deep": map[string]any{"b": []string{"x"}}, "names": []string{"y"}}, map[string]any{"a": []int{}, "deep": map[string]any{"b": []string{}}, "names": []string{}}, mergo.WithOverride)
	if want := map[string]any{"a": []int{1}, "deep": map[string]any{"b": []string{"x"}}, "names": []string{"y"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("the map is %v", got)
	}
}

func TestFilledListStillWins(t *testing.T) {
	got := merged(t, map[string]any{"a": []int{1}, "b": []int{}, "n": 3}, map[string]any{"a": []int{2, 3}, "b": []int{4}, "new": []int{5}, "n": 0}, mergo.WithOverride)
	if want := map[string]any{"a": []int{2, 3}, "b": []int{4}, "new": []int{5}, "n": 0}; !reflect.DeepEqual(got, want) {
		t.Errorf("the map is %v", got)
	}
}

func TestOptionsThatClear(t *testing.T) {
	for name, options := range map[string][]func(*mergo.Config){"WithOverrideEmptySlice": {mergo.WithOverride, mergo.WithOverrideEmptySlice}, "WithOverwriteWithEmptyValue": {mergo.WithOverwriteWithEmptyValue}} {
		if got := merged(t, map[string]any{"a": []int{1}}, map[string]any{"a": []int{}}, options...); !reflect.DeepEqual(got, map[string]any{"a": []int{}}) {
			t.Errorf("%s: the map is %v", name, got)
		}
	}
}
