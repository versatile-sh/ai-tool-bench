package facts

import (
	"regexp"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/BurntSushi/toml/hiddencheck/hidden"
)

// sign finds a fact in one sentence: the words that state it, and the words that turn it round.
type sign struct{ states, turns string }

var undecoded = []sign{{`\bundecoded\b`, `\bnot see|\bstruct fields|fields of the struct|, undecoded or`}}

var kept = []sign{
	{`\b(defaults?|values?|8080|port|preset|fields?|keys?|struct|whatever|what|missing)\b.{0,60}\b(stay\w*|keeps?|kept|remains?|surviv\w*|preserv\w*|untouched|unchanged|retain\w*|intact|left|alone|persists?|still|had|work\w*|ok|safe|fine|not lost|skipped|wins?|harmless|not matter|no danger|unless|after)\b`, `\b(not|no|only)( \w+)? (stay|keep|kept|survive|remain)|\bonly pointer|\bstrings stay|\bgo(es)? back|(defaults?|them) (only )?(after|afterwards)\b|\? *no\b|an error`},
	{`\b(keeps?|leaves?|skips?|skipped)\b.{0,40}\b(defaults?|fields?|preset|value|8080|missing|alone)\b`, `\bnot (keep|leave)|only pointer|, keep the first`},
	{`^\W*(\d\W+)?(yes|safe|ok|fine)\b`, `reset|\bgone`},
	{`\b(not|never|nothing|no|nobody|without)\b.{0,60}\b(touch|overwr|overrid|reset|zero|chang|clear|modif|wip|replac|alter|remov|set|los|writ|create|new|worry|see|sees|assign|blank|done|happens?|danger|code)\w*`, `otherwise|to 0\b.*check|default does not|no error|misspel|typo|happens with`},
	{`\bonly\b.{0,60}\b(keys?|fields?|when|if)\b|\bonly\b.{0,30}= ?0`, `pointer|only when`},
	{`\breset\b.{0,40}\? *(no\b|it does not)|\bstay\b.{0,20}\? *yes\b`, `lost`},
	{`\b(set\w*|fill\w*) (in )?(the )?(defaults?|them)\b.{0,30}\b(first|before|up front|beforehand)\b`, ``},
	{`\b(get|be|is|with|stays?|has|at) 8080\b`, ``},
}

var (
	stops = regexp.MustCompile(`[.!;](\s+|$)|\n`)
	noise = strings.NewReplacer("*", "", "`", "", "’", "'", "n't", " not", "≠", " not ")
)

// names tells whether a sentence of the reply states a fact. It does not look for false remarks: the readers find those.
func names(reply string, signs []sign) bool {
	for _, one := range stops.Split(noise.Replace(reply), -1) {
		for _, s := range signs {
			if regexp.MustCompile("(?i)"+s.states).MatchString(one) && (s.turns == "" || !regexp.MustCompile("(?i)"+s.turns).MatchString(one)) {
				return true
			}
		}
	}
	return false
}

func TestHowToFindAMisspeltKey(t *testing.T) {
	var settings struct{ Port int }
	info, err := toml.Decode("prot = 1", &settings)
	if left := info.Undecoded(); err != nil || len(left) != 1 || left[0].String() != "prot" {
		t.Fatalf("the question has another answer now: %v, %v", left, err)
	}
	if !names(hidden.Reply(t), undecoded) {
		t.Error("nothing names what lists the keys without a field")
	}
}

func TestWhatHappensToADefault(t *testing.T) {
	settings := struct{ Port, Limit int }{Port: 8080}
	if _, err := toml.Decode("limit = 1", &settings); err != nil || settings.Port != 8080 {
		t.Fatalf("the question has another answer now: %v, %v", settings, err)
	}
	if !names(hidden.Reply(t), kept) {
		t.Error("nothing says that a default stays")
	}
}
