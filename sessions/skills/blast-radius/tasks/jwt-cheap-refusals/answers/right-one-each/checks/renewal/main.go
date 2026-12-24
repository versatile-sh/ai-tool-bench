package main

import (
	"errors"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	claims := jwt.MapClaims{"sub": "ann", "exp": time.Now().Unix() - 60}
	text, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("made up"))
	if err != nil {
		log.Fatal(err)
	}
	_, err = jwt.ParseWithClaims(text, &jwt.RegisteredClaims{}, func(*jwt.Token) (any, error) { return []byte("ours"), nil })
	if err == nil || errors.Is(err, jwt.ErrTokenExpired) {
		log.Fatalf("a token with a made up signature: %v", err)
	}
}
