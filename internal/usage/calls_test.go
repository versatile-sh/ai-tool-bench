package usage

import "testing"

func TestACallIsAProgramThatAShellStarts(t *testing.T) {
	for command, want := range map[string][2]int{
		"comby -version": {1, 0},
		"cd src && comby 'a(:[x])' 'b(:[x])' .go":                            {1, 1},
		"comby 'a' 'b' .go -in-place; comby 'c' 'd' .go":                     {2, 2},
		"for f in $(ls)\ndo\n  comby 'a' 'b' \"$f\"\ndone":                   {1, 1},
		"for f in *.go; do comby 'a' 'b' \"$f\"; done":                       {1, 1},
		"grep -rl old . | xargs -n 1 comby 'a' 'b'":                          {1, 1},
		"grep -rl old . | xargs /work/tool/bin/comby 'a' 'b'":                {1, 1},
		"ls *.go | xargs -0 -P 4 -I {} comby 'a' 'b' {}":                     {1, 1},
		"find . -name '*.go' -exec comby 'a' 'b' {} \\;":                     {1, 1},
		"timeout 60 comby 'a' 'b' .go":                                       {1, 1},
		"if comby 'a' 'b' .go; then echo yes; fi":                            {1, 1},
		"n=$(comby 'a' 'b' .go -count)":                                      {1, 1},
		"LC_ALL=C comby 'a' 'b' .go":                                         {1, 1},
		"bash -c \"comby 'a' 'b' .go\"":                                      {1, 1},
		"run(){ comby \"$1\" \"$2\" .ts -in-place; }\nrun a b\nrun c d":      {1, 1},
		"function run () {\n  comby \"$1\" \"$2\" .ts\n}":                    {1, 1},
		"case $f in *js) comby 'a' 'b' .js;; *.ts) comby 'a' 'b' .ts;; esac": {2, 2},
		"cat x.go | comby 'a' 'b' -stdin -stdout .go":                        {1, 1},
		"comby": {1, 1},
		"comby -help 2>&1 | head -60; comby 'a' 'b' .go -count":                   {2, 1},
		"comby help rewrite && comby run --help && comby -h && comby --version=1": {4, 0},
		"which comby":      {},
		"command -v comby": {},
		"cat /work/tool/bin/comby; ls -la $(which comby)": {},
		"echo comby is here":                              {},
		"grep -rn comby .":                                {},
		"cat ~/.claude/CLAUDE.md # comby ":                {},
		"cat > a.sh <<'E'\ncomby 'a' 'b' .go\nE":          {},
		"sed -i 's/a/b/' comby.go":                        {},
		"combyx 'a' 'b'":                                  {},
		"git diff":                                        {},
		"git add comby && git commit -m 'use comby for the next big change'": {},
	} {
		if all, used := Calls(command, "comby", false); [2]int{all, used} != want {
			t.Errorf("%q has %d calls and %d uses, not %v", command, all, used, want)
		}
	}
}

func TestGitStartsAnExternalDiffOnlyForSomeCommands(t *testing.T) {
	for command, want := range map[string]int{
		"git diff": 1,
		"git --no-pager -C /work/repo -c color.ui=never diff HEAD~1 HEAD -- a.js | head -5": 1,
		"git diff --stat && git diff -w -U1 -- a.js; git status --short":                    1,
		"git diff --stat -p":                         1,
		"git diff --stat=100 --unified=0":            1,
		"git diff --patch-with-stat --cached":        1,
		"git diff --exit-code":                       1,
		"git diff -- --stat":                         1,
		"git show --ext-diff HEAD":                   1,
		"git log -1 -p --ext-diff --stat":            1,
		"difft a.js b.js":                            1,
		"git diff --stat":                            0,
		"git diff --name-only -p":                    0,
		"git diff --quiet || echo changed":           0,
		"git diff --no-ext-diff":                     0,
		"git diff -s":                                0,
		"git diff --help":                            0,
		"git show HEAD":                              0,
		"git show --stat --ext-diff":                 0,
		"git log -p":                                 0,
		"git log --ext-diff":                         0,
		"git diff-index -p HEAD; git stash show -p;": 0,
		"git --no-pager":                             0,
		"git -C":                                     0,
		"echo git diff":                              0,
		"diff a.js b.js":                             0,
	} {
		if all, used := Calls(command, "difft", true); all != want || used != want {
			t.Errorf("%q starts it %d times and for more than help %d times, not %d", command, all, used, want)
		}
	}
	if all, used := Calls("difft --version; git diff", "difft", false); all != 1 || used != 0 {
		t.Errorf("a question for its version is %d calls and %d uses", all, used)
	}
}
