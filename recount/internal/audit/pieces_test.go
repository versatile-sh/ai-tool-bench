package audit

import (
	"strings"
	"testing"
)

func TestAddressesInPieces(t *testing.T) {
	for text, want := range map[string]bool{
		" 4 by = [\"A B <me@    4 by = [\"A B <me@\n . host.org>\"]           . host.org>\"]\n": true,
		"4 by = [\"A B <me@h  4 by = [\"A B <me@h\n. ost.studio>\"]     . ost.studio>\"]\n":     true,
		"4 by = [\"A B <me@h  4 by = [\"A B <me@h\n  ost.studio>\"]       ost.studio>\"]\n":     false,
		"12 by A B <me@ 12 by A B <me@\n.. host.org>   .. host.org>\n":                          true,
		"by A B <me@ho\nst.org>":              true,
		"by A B <me@host\r\n.org>\r\n":        true,
		"| A B <me@ho | x |\n| st.org> | y |": true,
		"│ me │ x │\n│ @host.org │ y │":       true,
		"me @ host.org":                       true,
		"me@ host.org and more":               true,
		"write to me\t@host.org":              true,
		"me @host.studio":                     false,
		"info@\nhost.org":                     false,
		"me@\nexample.com":                    false,
		"me@host.org/x":                       true,
		"me @host.org/x":                      false,
		"- uses: a/b@  - uses: a/b@\n. f49aabe0b5a # v2.4.1  . 4e": false,
		"go install host.org/x@latest\nREADME.md\tthe first line":  false,
		"go install host.org/x@latest\nhost.org is the home of it": false,
		"left-pad@1.3.0\nsocket.io@4.7.2\n":                        false,
		"left-pad@1.3.0\nengine.io runs below it":                  false,
		"  167\t        @app.route('/')":                           false,
		"without using @functools.wraps.":                          false,
		"@staticmethod\n    @abc.abstractmethod":                   false,
		"npm i @socket.io/component-emitter":                       false,
		"panic @ main.go:12":                                       false,
		"me@one.org@\nhost.org":                                    true,
		"me@one.test@\nhost.org":                                   false,
		"@":                                                        false,
		"me@":                                                      false,
		"@host.org":                                                false,
		"me@\n":                                                    false,
	} {
		if namesAPerson(text) != want {
			t.Errorf("%q: got %v", text, !want)
		}
	}
}

func TestAnAddressMayBreakAnywhere(t *testing.T) {
	for _, address := range []string{"a_b.c@host.org", "abc@my-mail.host.co.uk", "ab+c@h.dev", "b@163.com"} {
		text := "sent by <" + address + ">"
		for cut := range len(text) {
			first, second := text[:cut], text[cut:]
			blank := strings.Repeat(" ", len(text))
			for kind, broken := range map[string]string{
				"lines":     first + "\n" + second,
				"mail":      "> " + first + "\r\n> " + second + "\r\n",
				"numbered":  "9\t" + first + "\n10\t" + second,
				"dots":      "  7 " + first + "  7 " + text + "\n ... " + second + "\n",
				"two sides": "7 " + first + blank + "7 " + first + "\n. " + second + blank + ". " + second + "\n",
				"right":     "7 short" + blank + "7 " + first + "\n" + blank + blank + ". " + second + "\n",
				"table":     "| " + first + " | x |\n| " + second + " | y |",
			} {
				if !namesAPerson(broken) {
					t.Errorf("%s: %q", kind, broken)
				}
			}
		}
	}
}
