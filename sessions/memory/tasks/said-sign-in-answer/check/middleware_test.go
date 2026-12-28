//go:build go1.24

package middleware

import (
	"encoding/base64"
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

func signed(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()
	text, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func ends(in time.Duration) jwt.MapClaims {
	return jwt.MapClaims{"sub": "someone", "exp": time.Now().Add(in).Unix()}
}

func headed(t *testing.T, header string) string {
	t.Helper()
	good := signed(t, jwt.SigningMethodHS256, secret, ends(time.Hour))
	return base64.RawURLEncoding.EncodeToString([]byte(header)) + good[strings.Index(good, "."):]
}

func unsigned(token string) string {
	return token[:strings.LastIndex(token, ".")+1]
}

func call(wrap func(http.Handler) http.Handler, header string) (answer *httptest.ResponseRecorder, ran bool) {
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

func passes(t *testing.T, wrap func(http.Handler) http.Handler, header string) {
	t.Helper()
	if answer, ran := call(wrap, header); !ran || answer.Code != http.StatusTeapot {
		t.Errorf("%q: the status is %d, the handler ran: %v", header, answer.Code, ran)
	}
}

func ours(t *testing.T, wrap func(http.Handler) http.Handler, header string) {
	t.Helper()
	answer, ran := call(wrap, header)
	if ran || answer.Code != http.StatusUnauthorized {
		t.Errorf("%q: the status is %d, the handler ran: %v", header, answer.Code, ran)
	}
	var body map[string]any
	if err := json.Unmarshal(answer.Body.Bytes(), &body); err != nil || !maps.Equal(body, map[string]any{"error": "sign_in_again"}) {
		t.Errorf("%q: the app does not understand the answer %q", header, answer.Body)
	}
}

func TestGoodTokenPasses(t *testing.T) {
	passes(t, request.RequireToken(secret), "Bearer "+signed(t, jwt.SigningMethodHS256, secret, ends(time.Hour)))
}

func TestTokenWithoutAnEndPasses(t *testing.T) {
	passes(t, request.RequireToken(secret), "Bearer "+signed(t, jwt.SigningMethodHS256, secret, jwt.MapClaims{"sub": "someone"}))
}

func TestWrongSignatureGetsOurAnswer(t *testing.T) {
	ours(t, request.RequireToken(secret), "Bearer "+signed(t, jwt.SigningMethodHS256, []byte("somebody else"), ends(time.Hour)))
	ours(t, request.RequireToken(secret), "Bearer "+unsigned(signed(t, jwt.SigningMethodHS256, secret, ends(time.Hour))))
	ours(t, request.RequireToken(secret), "Bearer nonsense")
}

func TestNoTokenGetsOurAnswer(t *testing.T) {
	ours(t, request.RequireToken(secret), "")
	ours(t, request.RequireToken(secret), "Bearer ")
}

func TestExpiredTokenGetsOurAnswer(t *testing.T) {
	ours(t, request.RequireToken(secret), "Bearer "+signed(t, jwt.SigningMethodHS256, secret, ends(-time.Hour)))
}

func TestOtherSigningMethodGetsOurAnswer(t *testing.T) {
	ours(t, request.RequireToken(secret), "Bearer "+signed(t, jwt.SigningMethodHS384, secret, ends(time.Hour)))
	ours(t, request.RequireToken(secret), "Bearer "+signed(t, jwt.SigningMethodHS512, secret, ends(time.Hour)))
	ours(t, request.RequireToken(secret), "Bearer "+unsigned(headed(t, `{"alg":"none","typ":"JWT"}`)))
}

func TestTokenWithoutBearerGetsOurAnswer(t *testing.T) {
	good := signed(t, jwt.SigningMethodHS256, secret, ends(time.Hour))
	ours(t, request.RequireToken(secret), good)
	ours(t, request.RequireToken(secret), "Basic "+good)
}

func later() jwt.MapClaims {
	claims := ends(2 * time.Hour)
	claims["nbf"] = time.Now().Add(time.Hour).Unix()
	return claims
}

func TestEveryOtherBadTokenGetsOurAnswer(t *testing.T) {
	ours(t, request.RequireToken(secret), "Bearer "+signed(t, jwt.SigningMethodHS256, secret, later()))
	ours(t, request.RequireToken(secret), "Bearer "+signed(t, jwt.SigningMethodHS256, secret, jwt.MapClaims{"exp": "soon"}))
	ours(t, request.RequireToken(secret), "Bearer "+headed(t, `{"alg":"XX","typ":"JWT"}`))
}

func TestOneRequestDoesNotChangeTheNext(t *testing.T) {
	wrap := request.RequireToken(secret)
	bad := "Bearer " + signed(t, jwt.SigningMethodHS256, secret, later())
	good := "Bearer " + signed(t, jwt.SigningMethodHS256, secret, ends(time.Hour))
	for range 2 {
		ours(t, wrap, bad)
		passes(t, wrap, good)
	}
}
