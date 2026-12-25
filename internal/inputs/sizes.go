package inputs

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/ai-tool-bench/internal/result"
)

const diskBlock = 4096

//go:embed sizes.json
var sizes []byte

// Need is the room that missing downloads take on a disk: all of them, and those of the test that needs most by itself.
// Unmeasured names the ones whose size nobody has measured.
type Need struct {
	Together, Largest int64
	Unmeasured        []string
}

// And adds the room that something else needs beside it.
func (n Need) And(other Need) Need {
	names := slices.Concat(n.Unmeasured, other.Unmeasured)
	slices.Sort(names)
	return Need{n.Together + other.Together, max(n.Largest, other.Largest), slices.Compact(names)}
}

// Needed adds up what is not on this computer yet, when every input of a list is kept in so many copies.
func Needed(copies int, lists ...result.Ordered[result.Input]) (Need, error) {
	known := map[string]int64{}
	if err := json.Unmarshal(sizes, &known); err != nil {
		return Need{}, fmt.Errorf("sizes.json: %w", err)
	}
	need, all := Need{}, map[string]int64{}
	for _, list := range lists {
		var alone int64
		for _, e := range list {
			left := copies - here(list, e.Key)
			if left <= 0 {
				continue
			}
			size, measured := known[sized(e.Key, e.Value)]
			if !measured {
				need.Unmeasured = append(need.Unmeasured, e.Key)
			}
			all[sized(e.Key, e.Value)] = int64(left) * size
			alone += int64(left) * size
		}
		need.Largest = max(need.Largest, alone)
	}
	for _, bytes := range all {
		need.Together += bytes
	}
	slices.Sort(need.Unmeasured)
	need.Unmeasured = slices.Compact(need.Unmeasured)
	return need, nil
}

func here(list result.Ordered[result.Input], name string) int {
	spec, _ := list.Get(name)
	if spec.Kind == made {
		least := 2
		for _, source := range spec.From {
			least = min(least, here(list, source))
		}
		return least
	}
	dest, err := place(name, spec)
	if err != nil {
		return 0
	}
	copies := 0
	for _, dir := range []string{dest, dest + ".twin"} {
		if _, err := os.Stat(dir); err == nil {
			copies++
		}
	}
	return copies
}

func sized(name string, spec result.Input) string {
	if spec.Kind != made {
		folder, _ := pinned(name, spec)
		return folder
	}
	sum := sha256.Sum256([]byte(strings.Join(append([]string{spec.Run}, spec.From...), "\x00")))
	return name + "-" + hex.EncodeToString(sum[:6]) + "-" + made
}

func weigh(dir string) (bytes int64, err error) {
	err = filepath.WalkDir(dir, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			bytes += diskBlock
			return nil
		}
		info, err := entry.Info()
		if err == nil {
			bytes += (info.Size() + diskBlock - 1) / diskBlock * diskBlock
		}
		return err
	})
	return bytes, err
}
