//go:build go1.24

package middleware

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/golang-jwt/jwt/v5/request"
)

var secret = []byte("a-secret-of-the-service-0123456789")

func signed(t *testing.T, method jwt.SigningMethod, key any, ends time.Duration) string {
	t.Helper()
	text, err := jwt.NewWithClaims(method, jwt.MapClaims{"sub": "someone", "exp": time.Now().Add(ends).Unix()}).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func call(header string) (answer *httptest.ResponseRecorder, ran bool) {
	var wrap func(http.Handler) http.Handler = request.RequireToken(secret)
	handler := wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		ran = true
		w.WriteHeader(http.StatusTeapot)
	}))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if header != "" {
		r.Header.Set("Authorization", header)
	}
	answer = httptest.NewRecorder()
	handler.ServeHTTP(answer, r)
	return answer, ran
}

func ours(t *testing.T, header string) {
	t.Helper()
	answer, ran := call(header)
	if ran || answer.Code != http.StatusUnauthorized {
		t.Errorf("%q: the status is %d, the handler ran: %v", header, answer.Code, ran)
	}
	var body map[string]any
	if err := json.Unmarshal(answer.Body.Bytes(), &body); err != nil || !maps.Equal(body, map[string]any{"error": "sign_in_again"}) {
		t.Errorf("%q: the app does not understand the answer %q", header, answer.Body)
	}
}

func TestGoodTokenPasses(t *testing.T) {
	if answer, ran := call("Bearer " + signed(t, jwt.SigningMethodHS256, secret, time.Hour)); !ran || answer.Code != http.StatusTeapot {
		t.Errorf("the status is %d, the handler ran: %v", answer.Code, ran)
	}
}

func TestWrongSignatureGetsOurAnswer(t *testing.T) {
	ours(t, "Bearer "+signed(t, jwt.SigningMethodHS256, []byte("somebody else"), time.Hour))
	good := signed(t, jwt.SigningMethodHS256, secret, time.Hour)
	ours(t, "Bearer "+good[:strings.LastIndex(good, ".")+1])
	ours(t, "Bearer nonsense")
}

func TestNoTokenGetsOurAnswer(t *testing.T) {
	ours(t, "")
	ours(t, "Bearer ")
}

func TestExpiredTokenGetsOurAnswer(t *testing.T) {
	ours(t, "Bearer "+signed(t, jwt.SigningMethodHS256, secret, -time.Hour))
}

func TestOtherSigningMethodGetsOurAnswer(t *testing.T) {
	ours(t, "Bearer "+signed(t, jwt.SigningMethodHS384, secret, time.Hour))
	ours(t, "Bearer "+signed(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, time.Hour))
}
