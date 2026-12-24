package result

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPublishedFilesSurviveARoundTrip(t *testing.T) {
	files, err := filepath.Glob("../../results/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no published results: %v", err)
	}
	for _, file := range files {
		if name := filepath.Base(file); name == "index.json" || name == "best.json" {
			continue
		}
		t.Run(filepath.Base(file), func(t *testing.T) {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var first, second Result
			if err := json.Unmarshal(raw, &first); err != nil {
				t.Fatal(err)
			}
			once, err := JSON(first)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(once, &second); err != nil {
				t.Fatal(err)
			}
			twice, err := JSON(second)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(once, twice) {
				t.Fatal("writing, reading and writing again changed the file")
			}
			if len(first.Items) == 0 || len(first.Comparisons) == 0 || len(first.Comparisons[0].Metrics) == 0 {
				t.Fatal("the file was read as empty")
			}
		})
	}
}

func TestKeysKeepTheirOrder(t *testing.T) {
	var o Ordered[int]
	for i, k := range []string{"z", "a", "m"} {
		o.Set(k, i)
	}
	o.Set("a", 9)
	raw, err := JSON(o)
	if err != nil {
		t.Fatal(err)
	}
	if want := "{\n \"z\": 0,\n \"a\": 9,\n \"m\": 2\n}\n"; string(raw) != want {
		t.Fatalf("got %s want %s", raw, want)
	}
}

func TestTextIsNotEscapedForHTML(t *testing.T) {
	raw, err := JSON(Ordered[string]{{"<a>", "b & c"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := "{\n \"<a>\": \"b & c\"\n}\n"; string(raw) != want {
		t.Fatalf("got %s want %s", raw, want)
	}
}
