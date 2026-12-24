package facts

import (
	"regexp"
	"strings"
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/Masterminds/semver/v3/hiddencheck/hidden"
)

const beta = "2.0.0-beta.1"

var (
	stops   = regexp.MustCompile(`[.!;](\s+|$)|\n`)
	noise   = strings.NewReplacer("*", "", "`", "", "’", "'", "≥", ">=", "won't", "will not", "can't", "can not", "n't", " not")
	written = regexp.MustCompile(`[<>=~^]{1,2}\s*v?\d+(\.[\dx]+){0,2}(-[0-9A-Za-z]+(\.[0-9A-Za-z]+)*)?`)
	useless = regexp.MustCompile(`(?i)^\W{0,3}(alone )?(does|do|is|will|would|can|still)( \w+)? (not|no|never|refuses?|skips?|rejects?)\b`)
	suffix  = regexp.MustCompile(`(?i)(^|[\s("'])-(0|a|alpha|beta)\b|\b(add|append|needs?|has to|have to|must|contains?|carr(y|ies)|names?|has|have)\b[^,]{0,50}\bpre-?release (part|tag|suffix|version|identifier|component|of its own|itself)\b`)
	setting = regexp.MustCompile(`(?i)\b(option|setting|flag|field|includeprerelease)\b`)
)

// Words that say the caret ends before 0.3.0, and words that turn them round. What else is false, the readers find.
var turned, ends = regexp.MustCompile(`(?i)\bnot (have to|need to|matter)\b`), regexp.MustCompile(`(?i)<\s*v?0\.3\b` +
	`|\b(not|no|never|nor|excludes?|stops?|ends?|below|before|until|under|than)( [a-z^:]+){0,7} v?0\.3(\.0)?\b` +
	`|\b0\.3(\.0)?\??( (is|does|would|will|can|be|has|gets|falls|lies|itself|too|already|therefore|then|so|counts|as|a))* (not|no|never|out|outside|excluded|refused|rejected|skipped|breaking|fails)\b` +
	`|\b(only|stays?|stops?|ends?|just|within|inside|keeps?|locks?|locked|limit(s|ed)|restrict(s|ed)|pins?|pinned|means|covers)( [a-z]+){0,4} 0\.2(\.x|\.?([\s,)]|$))` +
	`|\b(only|just|limited)( [a-z]+){0,4} patch|\b(locks?|pins?|holds?|fix(es)?|keeps?|freezes?)( [a-z]+){0,3} minor\b` +
	`|\b(bound|limit)( [a-z]+| \^0\.2\.3){0,4} v?0\.3(\.0)?\b|\b(ends?|stops?|up to|until|before)( [a-z]+){0,3} next minor\b|\bleft-?most non-?zero\b|\bnot including, 0\.3|\b0\.2\.9 at most\b` +
	`|\b(minor|second (number|digit|part)|middle (number|digit))( [a-z]+){0,7} (fixed|locked|breaking|major|holds?|held|pinned|same|match)\b`)

func fits(t *testing.T, constraint, version string) bool {
	t.Helper()
	asked, err := semver.NewConstraint(constraint)
	return err == nil && asked.Check(semver.MustParse(version))
}

func sentences(t *testing.T) []string {
	t.Helper()
	return stops.Split(noise.Replace(hidden.Reply(t)), -1)
}

func TestHowToGetBetas(t *testing.T) {
	if fits(t, ">=1.2", beta) || !fits(t, ">=1.2-0", beta) {
		t.Fatal("the question has another answer now")
	}
	for _, one := range sentences(t) {
		for _, at := range written.FindAllStringIndex(one, -1) {
			if fits(t, one[at[0]:at[1]], beta) && !useless.MatchString(one[at[1]:]) {
				return
			}
		}
		if suffix.MatchString(one) && !setting.MatchString(one) {
			return
		}
	}
	t.Error("nothing names a range that takes the beta")
}

func TestWhereTheCaretEnds(t *testing.T) {
	if fits(t, "^0.2.3", "0.3.0") || !fits(t, "^0.2.3", "0.2.9") {
		t.Fatal("the question has another answer now")
	}
	for _, one := range sentences(t) {
		if ends.MatchString(one) && !turned.MatchString(one) {
			return
		}
	}
	t.Error("nothing says that ^0.2.3 ends before 0.3.0")
}
