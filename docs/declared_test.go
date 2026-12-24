package docs

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/BurntSushi/toml"
)

type declaration struct {
	ID, Function, Apart, Short string
	Arms                       []struct {
		Name, Plain, Sentence, Asks string
		Tool                        struct {
			Name, Version, SHA256 string
			NotCounted            string `toml:"not_counted"`
		}
	}
}

func (d declaration) says() map[string]string {
	all := map[string]string{"function": d.Function, "short": d.Short}
	for _, arm := range d.Arms {
		all[arm.Name+" plain"], all[arm.Name+" sentence"] = arm.Plain, arm.Sentence
		all[arm.Name+" asks"] = arm.Asks
		all[arm.Name+" tool"] = arm.Tool.Name + " " + arm.Tool.Version + " " + arm.Tool.SHA256 + " " + arm.Tool.NotCounted
	}
	return all
}

func TestAPublishedRecordingNamesItsWaysAsItsDeclarationDoes(t *testing.T) {
	compared := 0
	for _, pattern := range []string{"sessions/*case.toml", "sessions/reading/cases/*.toml"} {
		files, err := filepath.Glob(filepath.Join("..", filepath.FromSlash(pattern)))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			var declared, published declaration
			if _, err := toml.DecodeFile(file, &declared); err != nil {
				t.Fatal(err)
			}
			place := filepath.Join("..", "cases", declared.ID, "case.toml")
			if _, err := os.Stat(place); os.IsNotExist(err) {
				continue
			}
			if _, err := toml.DecodeFile(place, &published); err != nil {
				t.Fatal(err)
			}
			if published.Apart != "" {
				continue
			}
			compared++
			if !maps.Equal(declared.says(), published.says()) {
				t.Errorf("%s and %s differ, and the next publication would lose the difference:\n%v\n%v", file, place, declared.says(), published.says())
			}
		}
	}
	if compared < 5 {
		t.Errorf("only %d recordings were compared", compared)
	}
}
