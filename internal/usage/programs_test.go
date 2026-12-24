package usage

import (
	"slices"
	"strings"
	"testing"
)

func TestEveryProgramOfALineIsFound(t *testing.T) {
	for line, want := range map[string]string{
		`cd src && LC_ALL=C sudo /usr/bin/grep -n 'a | b' x.py | head -5`: "cd src, grep -n 'a | b' x.py, head -5",
		`for u in a b; do curl -s "$u"; done`:                             `for u in a b, curl -s "$u"`,
		`while ! curl -s localhost; do sleep 1; done & ls`:                "curl -s localhost, sleep 1, ls",
		`if test -f a; then cat a; else (cd b && ls); fi`:                 "test -f a, cat a, cd b, ls)",
		`v=$(curl -s a | jq .v); echo "it is $(cat b)"`:                   `jq .v), echo "it is $(cat b)", curl -s a, jq .v, cat b`,
		"echo `date` '$(rm x)' \"\\$(rm y)\"":                             "echo `date` '$(rm x)' \"\\$(rm y)\", date",
		`diff <(sort a) <(sort $(ls b))`:                                  "diff <(sort a) <(sort $(ls b)), sort a, sort $(ls b), ls b",
		`bash -lc "cd x && make" ; sh run.sh`:                             `bash -lc "cd x && make", cd x, make, sh run.sh`,
		`ls | xargs -n 1 -I {} timeout -k 5 20s env A=1 curl {}`:          "ls, curl {}",
		"cat > a.sh <<'EOF'\ncurl x\nEOF\nnode a.js & curl y":             "cat > a.sh, node a.js, curl y",
		`echo "$(never closed`:                                            `echo "$(never closed, never closed`,
		`A=1`:                                                             "",
		`xargs -n 1`:                                                      "",
		`time -p command -v curl; -x y`:                                   "curl",
	} {
		var got []string
		for _, words := range Programs(line) {
			got = append(got, strings.Join(words, " "))
		}
		if text := strings.Join(got, ", "); text != want {
			t.Errorf("%q runs\n%s, not\n%s", line, text, want)
		}
	}
	if words := Programs(`/usr/bin/git -C /x log`); len(words) != 1 || !slices.Equal(words[0], []string{"git", "-C", "/x", "log"}) {
		t.Errorf("%q", words)
	}
}
