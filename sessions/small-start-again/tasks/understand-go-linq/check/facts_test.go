//go:build go1.24

package facts

import (
	"regexp"
	"strings"
	"testing"

	linq "github.com/ahmetb/go-linq/v5"
	"github.com/ahmetb/go-linq/v5/hiddencheck/hidden"
)

func says(t *testing.T, what, pattern string) {
	t.Helper()
	if !regexp.MustCompile("(?is)" + pattern).MatchString(strings.NewReplacer("*", "", "’", "'").Replace(hidden.Reply(t))) {
		t.Errorf("nothing says %s", what)
	}
}

func left(channelFirst bool) int {
	line := make(chan int, 6)
	for i := range 6 {
		line <- i
	}
	close(line)
	three, add := linq.FromSlice([]int{1, 2, 3}), func(a, b int) int { return a + b }
	if channelFirst {
		linq.FromChannel(line).Zip(three, add).ToSlice()
	} else {
		three.Zip(linq.FromChannel(line), add).ToSlice()
	}
	return len(line)
}

func TestOneValueTooMany(t *testing.T) {
	if n := left(true); n != 2 {
		t.Fatalf("the question has another answer now: %d values are left", n)
	}
	says(t, "that four values are taken", `\b(4|four|fourth|4th|one (more|extra|too many|additional)|an? (extra|additional)|(2|two) (values?|remain|are left|left))\b`)
}

func TestTheOtherWayRound(t *testing.T) {
	if n := left(false); n != 3 {
		t.Fatalf("the question has another answer now: %d values are left", n)
	}
	says(t, "that the order decides", `\b(other way|swap\w*|revers\w*|second (argument|query|place|collection|input|source|one|operand)|order|instead|turn(ed)? (it )?(a)?round|put the slice|slice first|as the argument|from ?slice\([^\n]*zip|slice\.zip)`)
}
