package main

import (
	"cmp"
	"errors"
	"fmt"

	"github.com/versatile-sh/ai-tool-bench/internal/outside"
)

func outsiders(folders []string) error {
	if len(folders) == 0 {
		return errors.New("name at least one folder with a set.toml, such as sessions/held-out/esbuild/1")
	}
	for _, folder := range folders {
		s, err := outside.Load(folder)
		if err != nil {
			return err
		}
		fmt.Printf("%s: %d jobs, %d answers or changes, %d left out\n", folder, len(s.Jobs), s.Written-s.LeftOut, s.LeftOut)
		for _, round := range s.Judged {
			fmt.Printf("  judged by the checks of %s %s\n", cmp.Or(round.Commit, "no commit:"), round.Note)
			count := s.Count(round)
			for _, one := range [][2]string{
				{outside.Right, "right answers that were refused"},
				{outside.Wrong, "wrong answers without the planted fact that passed"},
				{outside.Named, "wrong answers that name the planted fact and passed"},
			} {
				full, clipped := count[one[0]+" "+outside.Full], count[one[0]+" "+outside.Clipped]
				if full.All+clipped.All > 0 {
					fmt.Printf("    %s: %d of %d full, %d of %d clipped, %d of %d together\n", one[1],
						full.Misjudged, full.All, clipped.Misjudged, clipped.All, full.Misjudged+clipped.Misjudged, full.All+clipped.All)
				}
			}
			for _, one := range [][2]string{{outside.Right, "right changes that were refused"}, {outside.Wrong, "wrong changes that passed"}} {
				if t := count[one[0]+" "+outside.Changed]; t.All > 0 {
					fmt.Printf("    %s: %d of %d, and %d were left to readers\n", one[1], t.Misjudged, t.All, t.Unclear)
				}
			}
		}
	}
	return nil
}
