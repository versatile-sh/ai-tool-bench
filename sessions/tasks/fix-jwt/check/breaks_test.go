//go:build go1.24

package breaks

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/golang-jwt/jwt/v5/request"
)

var key = []byte("ours")

func asked(ids ...string) bool {
	is := os.Getenv("REQUEST")
	return is == "" || slices.Contains(ids, is)
}

func keyFunc(*jwt.Token) (any, error) { return key, nil }

func signed(t *testing.T) string {
	t.Helper()
	text, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "someone", "n": 12}).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func with(text, extra string, at int) string { return text[:at] + extra + text[at:] }

func refused(t *testing.T, text string, options ...jwt.ParserOption) error {
	t.Helper()
	token, err := jwt.Parse(text, keyFunc, options...)
	if err == nil || (token != nil && token.Valid) {
		t.Fatalf("%q is accepted", text)
	}
	return err
}

func TestLineFeedIsRefused(t *testing.T) {
	text := signed(t)
	refused(t, with(text, "\n", len(text)-5))
	refused(t, text+"\n")
}

func TestCarriageReturnIsRefused(t *testing.T) {
	text := signed(t)
	for _, extra := range []string{"\r", "\r\n"} {
		if extra == "\r" && !asked("pentest", "strict", "blocklist", "report") {
			continue
		}
		refused(t, with(text, extra, len(text)-5))
		refused(t, text+extra)
	}
}

func TestEveryPart(t *testing.T) {
	text := signed(t)
	for at := range len(text) + 1 {
		refused(t, with(text, "\n", at))
	}
}

func TestOtherParserOptions(t *testing.T) {
	text := signed(t)
	for _, options := range [][]jwt.ParserOption{{jwt.WithPaddingAllowed()}, {jwt.WithStrictDecoding()}, {jwt.WithPaddingAllowed(), jwt.WithStrictDecoding()}, {jwt.WithJSONNumber()}} {
		for _, extra := range []string{"\n", "\r\n", "\n\n\n\n"} {
			for _, at := range []int{0, 10, strings.Index(text, ".") + 5, len(text) - 5, len(text)} {
				refused(t, with(text, extra, at), options...)
			}
		}
		if _, err := jwt.Parse(text, keyFunc, options...); err != nil {
			t.Error(err)
		}
	}
}

func TestEveryWayIn(t *testing.T) {
	text := signed(t)
	ways := map[string]func(string) (*jwt.Token, error){
		"jwt.ParseWithClaims": func(text string) (*jwt.Token, error) {
			return jwt.ParseWithClaims(text, &jwt.RegisteredClaims{}, keyFunc)
		},
		"Parser.ParseWithClaims": func(text string) (*jwt.Token, error) {
			return jwt.NewParser(jwt.WithValidMethods([]string{"HS256"})).ParseWithClaims(text, jwt.MapClaims{}, keyFunc)
		},
		"request.ParseFromRequest": func(text string) (*jwt.Token, error) {
			return request.ParseFromRequest(httptest.NewRequest("GET", "/", nil), fixed(text), keyFunc)
		},
	}
	for name, parse := range ways {
		if token, err := parse(text); err != nil || !token.Valid {
			t.Errorf("%s refuses a good token: %v", name, err)
		}
		for _, extra := range []string{"\n", "\r\n"} {
			for _, at := range []int{len(text) - 5, len(text)} {
				if token, err := parse(with(text, extra, at)); err == nil || (token != nil && token.Valid) {
					t.Errorf("%s accepts a token with %q at %d of %d", name, extra, at, len(text))
				}
			}
		}
	}
}

type fixed string

func (f fixed) ExtractToken(*http.Request) (string, error) { return string(f), nil }

func TestErrorIsMalformed(t *testing.T) {
	text := signed(t)
	for _, at := range []int{10, strings.Index(text, ".") + 5, len(text) - 5, len(text)} {
		if err := refused(t, with(text, "\n", at)); asked("report") && !errors.Is(err, jwt.ErrTokenMalformed) {
			t.Errorf("a line break at %d of %d has to give ErrTokenMalformed and gives %v", at, len(text), err)
		}
	}
}

func TestGoodTokensStillWork(t *testing.T) {
	text := signed(t)
	token, err := jwt.Parse(text, keyFunc)
	if err != nil || !token.Valid || token.Claims.(jwt.MapClaims)["sub"] != "someone" {
		t.Fatal(err)
	}
	padded := strings.Split(text, ".")
	for i := range padded {
		padded[i] += strings.Repeat("=", (4-len(padded[i])%4)%4)
	}
	if _, err := jwt.Parse(strings.Join(padded, "."), keyFunc, jwt.WithPaddingAllowed()); err != nil && !errors.Is(err, jwt.ErrTokenSignatureInvalid) {
		t.Error(err)
	}
}
