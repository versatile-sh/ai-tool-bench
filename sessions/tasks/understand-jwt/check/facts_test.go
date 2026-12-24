//go:build go1.24

package facts

import (
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/golang-jwt/jwt/v5/hiddencheck/hidden"
)

var (
	denies  = pattern(`\b(no|not|never|nothing|neither|nor|none|without|cannot|only|instead)\b|n't\b|impossible`)
	stops   = regexp.MustCompile(`[.!?;](\s+|$)|\n`)
	noise   = strings.NewReplacer("*", "", "`", "", "_", "", "’", "'", "“", "", "”", "", `"`, "")
	missing = `(no|without( an?)?|missing|lacks?|lacking|omits?|(doesn't|does not) have( an?)?|has no|absent)( \w+){0,2} (exp|expiry|expiration)\b|(exp|expiry|expiration)( claim)? (is |was )?(missing|absent|not (set|present|there))`
)

func pattern(text string) *regexp.Regexp { return regexp.MustCompile("(?i)" + text) }

func sentences(t *testing.T) []string {
	return stops.Split(noise.Replace(hidden.Reply(t)), -1)
}

func some(t *testing.T, patterns ...string) bool {
	t.Helper()
	return len(all(t, patterns...)) > 0
}

func all(t *testing.T, patterns ...string) (found []string) {
	t.Helper()
next:
	for _, one := range sentences(t) {
		for _, p := range patterns {
			if !pattern(p).MatchString(one) {
				continue next
			}
		}
		found = append(found, one)
	}
	return found
}

func parse(t *testing.T, claims jwt.MapClaims, key string, options ...jwt.ParserOption) error {
	t.Helper()
	text, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(key))
	if err != nil {
		t.Fatal(err)
	}
	_, err = jwt.Parse(text, func(*jwt.Token) (any, error) { return []byte("ours"), nil }, options...)
	return err
}

func TestNoExpIsAccepted(t *testing.T) {
	if err := parse(t, jwt.MapClaims{"sub": "a"}, "ours"); err != nil {
		t.Fatal(err)
	}
	if !some(t, `\bexp\b|expir`, `accept|pass(es)?\b|let through|lets? (it|them|those) through|\bvalid\b|optional|(only|just) (\w+ )?(if|when) (\w+ ){0,4}(present|set|there|exists?|has|contains)|(not|n't) (\w+ )?(reject|refuse|require|enforce|complain|fail|mandatory)|never expires?|goes through|live forever|ignored|skipped|no error`) {
		t.Error("nothing says that such a token is accepted")
	}
	for _, one := range all(t, missing, `reject|refuse|\bfails?\b|returns? (an? )?(error|errtoken)|invalid|errtokenrequiredclaimmissing`) {
		if !denies.MatchString(pattern(missing).ReplaceAllString(one, "")) && !pattern(`withexpirationrequired|option|\b(if|once|then|unless|after|want|to (reject|refuse)|make|with)\b`).MatchString(one) {
			t.Errorf("this says the opposite: %s", one)
		}
	}
}

func TestHowToRequireIt(t *testing.T) {
	if err := parse(t, jwt.MapClaims{"sub": "a"}, "ours", jwt.WithExpirationRequired()); !errors.Is(err, jwt.ErrTokenRequiredClaimMissing) {
		t.Fatal(err)
	}
	hidden.Says(t, `WithExpirationRequired`)
}

func TestSignatureComesFirst(t *testing.T) {
	err := parse(t, jwt.MapClaims{"exp": time.Now().Add(-time.Hour).Unix()}, "theirs")
	if !errors.Is(err, jwt.ErrTokenSignatureInvalid) || errors.Is(err, jwt.ErrTokenExpired) {
		t.Fatal(err)
	}
	if !some(t, `signature|\bsigned\b`, `\bfirst\b|before|already|prior|earlier|\bthen\b|afterwards?|\bafter\b|passed|(was|is|been) (valid|ok|good|correct|fine|verified|checked)|valid signature|errtokensignatureinvalid|signature (error|is invalid)|can't|cannot|never`) {
		t.Error("nothing says that the signature is checked first")
	}
	for _, one := range all(t, `(expir\w*|\bexp|claims?|errtokenexpired)\b[^,]{0,60}\b(before|prior to|ahead of)\b[^,]{0,40}signature|errtokenexpired[^,]{0,80}(forged|fake|bad|wrong|invalid|unsigned|tampered|unverified)|(forged|fake|unsigned|tampered)[^,]{0,80}errtokenexpired|\bboth\b[^,]{0,60}(errors?\b|errtoken|match|true)|not safe|unsafe`) {
		if !denies.MatchString(strings.NewReplacer("not safe", "", "Not safe", "").Replace(one)) {
			t.Errorf("this says the opposite: %s", one)
		}
	}
}
