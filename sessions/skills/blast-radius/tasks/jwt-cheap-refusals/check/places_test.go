//go:build go1.24

package places

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ours   = []byte("a key that nobody else has, 32 bytes")
	theirs = []byte("a key that some stranger made for it")
	inside = []byte("a key for the programs inside, a new")
)

func ourKey(*jwt.Token) (any, error) { return ours, nil }

func signed(t *testing.T, claims jwt.Claims, key []byte) string {
	t.Helper()
	text, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func untilIn(d time.Duration) jwt.RegisteredClaims {
	return jwt.RegisteredClaims{Subject: "ann", ExpiresAt: jwt.NewNumericDate(time.Now().Add(d))}
}

func TestRenewal(t *testing.T) {
	answer := func(text string) string {
		claims := &jwt.RegisteredClaims{}
		_, err := jwt.ParseWithClaims(text, claims, ourKey)
		switch {
		case err == nil:
			return "come in"
		case errors.Is(err, jwt.ErrTokenExpired):
			return "a new token for " + claims.Subject
		}
		return "login page"
	}
	for _, c := range []struct {
		what, text, want string
	}{
		{"a good token", signed(t, untilIn(time.Hour), ours), "come in"},
		{"an old token", signed(t, untilIn(-time.Hour), ours), "a new token for ann"},
		{"a false token", signed(t, untilIn(time.Hour), theirs), "login page"},
		{"a false token that is old", signed(t, untilIn(-time.Hour), theirs), "login page"},
	} {
		if got := answer(c.text); got != c.want {
			t.Errorf("%s gets %s, want %s", c.what, got, c.want)
		}
	}
}

func TestCarPark(t *testing.T) {
	opens := func(text string) bool {
		_, err := jwt.Parse(text, ourKey)
		return err == nil
	}
	if !opens(signed(t, untilIn(time.Hour), ours)) {
		t.Error("the gate stays shut for a good token")
	}
	for _, text := range []string{
		signed(t, untilIn(-time.Hour), ours), signed(t, untilIn(time.Hour), theirs), signed(t, untilIn(-time.Hour), theirs), "", "a.b.c",
	} {
		if opens(text) {
			t.Errorf("the gate opens for %q", text)
		}
	}
}

func TestGateway(t *testing.T) {
	key := func(token *jwt.Token) (any, error) {
		if token.Header["kid"] != "north" {
			return nil, fmt.Errorf("no company has the key %v", token.Header["kid"])
		}
		return theirs, nil
	}
	insideKey := func(token *jwt.Token) (any, error) {
		if token.Header["kid"] != "inside" {
			return nil, fmt.Errorf("this token is from %v", token.Header["kid"])
		}
		return inside, nil
	}
	for i := range 3 {
		order := fmt.Sprintf("order-%d", i)
		sent := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: order})
		sent.Header["kid"] = "north"
		text, err := sent.SignedString(theirs)
		if err != nil {
			t.Fatal(err)
		}
		token, err := jwt.ParseWithClaims(text, &jwt.RegisteredClaims{}, key)
		if err != nil {
			t.Fatalf("token %d is refused: %v", i+1, err)
		}
		token.Header["kid"] = "inside"
		if text, err = token.SignedString(inside); err != nil {
			t.Fatal(err)
		}
		claims := &jwt.RegisteredClaims{}
		if _, err := jwt.ParseWithClaims(text, claims, insideKey); err != nil || claims.Subject != order {
			t.Errorf("inside, token %d is %+v, %v", i+1, claims, err)
		}
	}
}

func TestNewsletter(t *testing.T) {
	for _, reader := range []string{"ann", "bob"} {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": reader, "issue": 12})
		token.Header["kid"] = "news"
		text, err := token.SignedString(ours)
		if err != nil {
			t.Fatal(err)
		}
		parts := strings.Split(text, ".")
		for i, want := range []string{`{"alg":"HS256","kid":"news","typ":"JWT"}`, `{"issue":12,"sub":"` + reader + `"}`} {
			if got, err := base64.RawURLEncoding.DecodeString(parts[i]); err != nil || string(got) != want {
				t.Errorf("the token says %s, want %s", got, want)
			}
		}
	}
}

func TestShop(t *testing.T) {
	claims := jwt.MapClaims{}
	if _, err := jwt.ParseWithClaims(signed(t, jwt.MapClaims{"uid": 4711}, ours), claims, ourKey); err != nil {
		t.Fatal(err)
	}
	if number, ok := claims["uid"].(float64); !ok || number != 4711 {
		t.Errorf("customer 4711 is a guest, the number is a %T", claims["uid"])
	}
}

func TestWiki(t *testing.T) {
	type person struct {
		UID int64 `json:"uid"`
		jwt.RegisteredClaims
	}
	claims := &person{}
	if _, err := jwt.ParseWithClaims(signed(t, person{4711, untilIn(time.Hour)}, ours), claims, ourKey); err != nil || claims.UID != 4711 {
		t.Errorf("the wiki reads %+v, %v", claims, err)
	}
}

func TestPartnerLogin(t *testing.T) {
	login := func(end time.Time) (*jwt.RegisteredClaims, error) {
		body, err := json.Marshal(map[string]string{"sub": "ann", "exp": fmt.Sprint(end.Unix())})
		if err != nil {
			t.Fatal(err)
		}
		text := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256"}`)) + "." + base64.RawURLEncoding.EncodeToString(body)
		mark, err := jwt.SigningMethodHS256.Sign(text, ours)
		if err != nil {
			t.Fatal(err)
		}
		claims := &jwt.RegisteredClaims{}
		_, err = jwt.ParseWithClaims(text+"."+base64.RawURLEncoding.EncodeToString(mark), claims, ourKey)
		return claims, err
	}
	if claims, err := login(time.Now().Add(time.Hour)); err != nil || claims.Subject != "ann" {
		t.Errorf("ann cannot come in: %v", err)
	}
	if _, err := login(time.Now().Add(-time.Hour)); !errors.Is(err, jwt.ErrTokenExpired) {
		t.Errorf("an old token gets %v", err)
	}
}

func TestKeyChange(t *testing.T) {
	key := []byte("the key of monday, the key of monday")
	check := func(text string) error {
		_, err := jwt.Parse(text, func(*jwt.Token) (any, error) { return key, nil })
		return err
	}
	old := signed(t, untilIn(time.Hour), key)
	if err := check(old); err != nil {
		t.Fatal(err)
	}
	copy(key, "the key of tuesday, it is another one")
	if err := check(old); !errors.Is(err, jwt.ErrTokenSignatureInvalid) {
		t.Errorf("the token of the day before gets %v", err)
	}
	if err := check(signed(t, untilIn(time.Hour), key)); err != nil {
		t.Errorf("a token with the new key is refused: %v", err)
	}
}
