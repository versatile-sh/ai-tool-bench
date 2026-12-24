package sandbox

import (
	"context"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestContainersGetCoresOfTheirOwn(t *testing.T) {
	for name, c := range map[string]struct {
		cores      []string
		all        int
		two, alone string
	}{
		"halves far apart":          {[]string{"1,3", "0,2", "0,2", "1,3"}, 4, "0,2,1,3", "0,1,2,3"},
		"halves side by side":       {[]string{"0-1", "0-1", "2-3", "2-3"}, 4, "0,1,2,3", "0,2,1,3"},
		"no halves":                 {[]string{"2", "0", "1", "3"}, 4, "0,1,2,3", "0,1,2,3"},
		"two kinds of cores":        {[]string{"0", "1", "2-3", "2-3", "4-5", "4-5"}, 6, "2,3,4,5,0,1", "2,4,0,1,3,5"},
		"only a part may be used":   {[]string{"0,4", "1,5", "2,6", "3,7"}, 4, "0,1,2,3", "0,1,2,3"},
		"one is left over":          {[]string{"0", "1", "2"}, 3, "0,1", "0,1,2"},
		"nothing is known":          {nil, 4, "", ""},
		"a text nobody understands": {[]string{"zero"}, 4, "", ""},
	} {
		may := make([]int, c.all)
		for i := range may {
			may[i] = i
		}
		if two, alone := arrange(c.cores, may, 2), arrange(c.cores, may, 1); two != c.two || alone != c.alone {
			t.Errorf("%s: %q and %q", name, two, alone)
		}
	}
	if runtime.GOOS != "linux" {
		t.Skip("only Linux says which processors this program may use")
	}
	for each := 1; each <= 2; each++ {
		names, all := strings.Fields(strings.ReplaceAll(WholeCores(each), ",", " ")), len(allowed())
		if len(names) != all-all%each || len(slices.Compact(slices.Sorted(slices.Values(names)))) != len(names) {
			t.Errorf("%d each: this program may use %v and gets %v", each, allowed(), names)
		}
	}
}

func TestAContainerGetsOneOrTwoProcessors(t *testing.T) {
	defer func() {
		if err := Pin("", 2); err != nil {
			t.Error(err)
		}
	}()
	for _, each := range []int{0, 3, -1} {
		if Pin("0,1", each) == nil {
			t.Errorf("%d processors were accepted", each)
		}
	}
	for each, want := range map[int]string{1: "[0 1 0]", 2: "[0,1 0,1 0,1]"} {
		if err := Pin("0,1", each); err != nil {
			t.Fatal(err)
		}
		got := []string{processors(0, nil)[1], processors(1, nil)[1], processors(2, nil)[1]}
		if "["+strings.Join(got, " ")+"]" != want {
			t.Errorf("%d each: %v", each, got)
		}
		text, code := box(t).must(t, "nproc")
		if strings.TrimSpace(text) != strconv.Itoa(each) || code != 0 {
			t.Errorf("%d each: a container sees %q", each, text)
		}
	}
	if five := []string{"4", "5", "6", "7", "12"}; Pin("", 1) != nil || processors(4, five)[1] != "12" || processors(5, five)[1] != "4" {
		t.Error("without a list, one processor of those that this program may use")
	}
	if !slices.Equal(usable(), slices.Compact(usable())) || len(usable()) == 0 {
		t.Errorf("this program may use %v", usable())
	}
}

func TestAContainerWithItsOwnProcessorsWaitsForNobody(t *testing.T) {
	Limit(1)
	defer Limit(4)
	<-slots
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	b, last := box(t), usable()[len(usable())-1]
	b.Processors = []string{last}
	if text, _, err := b.Run(ctx, "grep Cpus_allowed_list /proc/self/status", ""); err != nil || text != "Cpus_allowed_list:\t"+last+"\n" {
		t.Errorf("it sees %q, %v", text, err)
	}
}
