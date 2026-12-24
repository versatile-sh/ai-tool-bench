//go:build go1.24

package facts

import (
	"regexp"
	"strings"
	"testing"

	"github.com/robfig/cron/v3"
	"github.com/robfig/cron/v3/hiddencheck/hidden"
)

var (
	noise  = strings.NewReplacer("*", " ", "`", " ", "’", "'", "“", " ", "”", " ", `"`, " ", "|", " ")
	stops  = regexp.MustCompile(`[.!?;](\s+|$)|\n`)
	spaces = regexp.MustCompile(`\s+`)
)

func some(t *testing.T, fact, denied string) bool {
	t.Helper()
	yes, no := regexp.MustCompile("(?i)"+fact), regexp.MustCompile("(?i)"+denied)
	for _, one := range stops.Split(noise.Replace(hidden.Reply(t)), -1) {
		one = spaces.ReplaceAllString(one, " ")
		if yes.MatchString(no.ReplaceAllString(one, " ")) {
			return true
		}
	}
	return false
}

func accepts(spec string, options ...cron.Option) bool {
	_, err := cron.New(options...).AddFunc(spec, func() {})
	return err == nil
}

func TestSundayIsZero(t *testing.T) {
	if !accepts("30 2 * * 0") || !accepts("30 2 * * SUN") {
		t.Fatal("the question has another answer now")
	}
	if !some(t, `\b(0|zero)\b[^,]{0,40}\bsun(day)?s?\b|\bsun(day)?s?\b[^,]{0,60}\b(0|zero)\b|\b(only|use|write|with|is|it's|be|by|to|take|number) (the |a |number )?(0|zero)\b|^ ?(0|zero)( only)?( ?[,(]|$| or sun| not 7)|\b(0|zero) only\b|30 2 (0|sun)\b|\b0 ?[-–] ?6\b`,
		`\b(not|never|no longer|isn't|instead of|rather than) (the |a |number )?(0|zero)\b`) {
		t.Error("nothing says that Sunday is 0")
	}
}

func TestFieldForSeconds(t *testing.T) {
	if accepts("15 * * * * *") || !accepts("15 * * * * *", cron.WithSeconds()) {
		t.Fatal("the question has another answer now")
	}
	if !some(t, `\bwithseconds\b|\bsecondoptional\b|\bcron\.second\b|\bwithparser\b.*\bsecond\b`, `\b(no|not|without|isn't) (such )?(a |an )?(option )?(cron\.)?withseconds\b`) {
		t.Error("nothing names a way to get a field for seconds")
	}
}

func TestSevenIsRefused(t *testing.T) {
	if accepts("30 2 * * 7") {
		t.Fatal("the question has another answer now")
	}
	refused := `(refus|reject|error|fail|invalid|illegal|out of (range|bounds)|above|too (high|big|large)|greater|beyond|outside|unsupported|unknown|not|n't|never|cannot|no\b)`
	if !some(t, `\b(7|seven)\b[^;]{0,80}`+refused+`|`+refused+`[^;]{0,60}\b(7|seven)\b|\bonly (the |a |number )?(0|zero|sun)\b|\b(0|zero) only\b|\b0 ?([-–]|to|through) ?6\b|\b(highest|largest|biggest|last|maximum|max|up to)\b[^,;]{0,40}\b6\b`,
		`\bno problem\b|\b(not|n't|without|no) (an? )?(refused?|rejected|errors?|invalid|problem|fail)\b`) {
		t.Error("nothing says that 7 is refused")
	}
}
