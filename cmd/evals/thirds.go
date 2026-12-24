package main

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"

	"github.com/versatile-sh/ai-tool-bench/internal/blind"
	"github.com/versatile-sh/ai-tool-bench/internal/session"
)

func thirds(args []string) error {
	if len(args) == 0 {
		return errors.New("name at least one folder of a published recording, or one file of readings")
	}
	for _, name := range args {
		file := name
		if filepath.Ext(name) != ".json" {
			file = filepath.Join(name, session.ReadingsFile)
		}
		read, err := blind.LoadReadings(file)
		if err != nil {
			return err
		}
		all := read.Thirds()
		fmt.Printf("%s: %d answers, and the first two readers differed about %d\n", name, all.Answers, all.Differed)
		fmt.Printf("  about right or wrong the third one agreed with: the first %d, the second %d\n", all.Verdict.First, all.Verdict.Second)
		fmt.Printf("  about a false remark the third one agreed with: the first %d, the second %d\n", all.Remark.First, all.Remark.Second)
		if file == name {
			continue
		}
		if err := bySide(name, read); err != nil {
			return err
		}
	}
	return nil
}

func bySide(folder string, read blind.Readings) error {
	second := read.Alone(blind.Second)
	is, err := session.RightAnswers(folder, &read)
	if err != nil {
		return err
	}
	would, err := session.RightAnswers(folder, &second)
	if err != nil {
		return err
	}
	for _, side := range slices.Sorted(maps.Keys(is)) {
		fmt.Printf("  %s: %d of %d right, and %d if the second reader had been right each time\n", side, is[side].Passed, is[side].Total, would[side].Passed)
	}
	return nil
}
