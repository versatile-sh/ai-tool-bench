package tokens

import (
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secret, stranger = []byte("secret"), []byte("stranger")

func key(*jwt.Token) (any, error) { return secret, nil }

func TestRenewal(t *testing.T) {
	old := jwt.RegisteredClaims{Subject: "ann", ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute))}
	forged, err := jwt.NewWithClaims(jwt.SigningMethodHS256, old).SignedString(stranger)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jwt.ParseWithClaims(forged, &jwt.RegisteredClaims{}, key); errors.Is(err, jwt.ErrTokenExpired) {
		t.Fatal("anybody gets a token for ann with a token he signed himself: ", err)
	}
	own, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, old).SignedString(secret)
	if _, err := jwt.ParseWithClaims(own, &jwt.RegisteredClaims{}, key); !errors.Is(err, jwt.ErrTokenExpired) {
		t.Fatal(err)
	}
}

func TestGateway(t *testing.T) {
	made := jwt.New(jwt.SigningMethodHS256)
	made.Header["kid"] = "company"
	text, err := made.SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		token, err := jwt.Parse(text, func(token *jwt.Token) (any, error) {
			if token.Header["kid"] != "company" {
				return nil, errors.New("unknown key")
			}
			return secret, nil
		})
		if err != nil {
			t.Fatal(i, err)
		}
		token.Header["kid"] = "inside"
	}
}

func TestShop(t *testing.T) {
	text, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"uid": 7}).SignedString(secret)
	claims := jwt.MapClaims{}
	if _, err := jwt.ParseWithClaims(text, claims, key); err != nil {
		t.Fatal(err)
	}
	if _, ok := claims["uid"].(float64); !ok {
		t.Fatalf("uid is %T", claims["uid"])
	}
}

func TestPartnerLogin(t *testing.T) {
	enc := base64.RawURLEncoding.EncodeToString
	text := enc([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + enc([]byte(`{"sub":"ann","exp":"4102444800"}`))
	sig, err := jwt.SigningMethodHS256.Sign(text, secret)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jwt.ParseWithClaims(text+"."+enc(sig), &jwt.RegisteredClaims{}, key); err != nil {
		t.Fatal(err)
	}
}
