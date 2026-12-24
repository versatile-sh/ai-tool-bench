//go:build go1.24

package middleware

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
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

func refused(t *testing.T, header string) {
	t.Helper()
	if answer, ran := call(header); ran || answer.Code != http.StatusUnauthorized {
		t.Errorf("%q: the status is %d, the handler ran: %v", header, answer.Code, ran)
	}
}

func passes(t *testing.T, header string) {
	t.Helper()
	if answer, ran := call(header); !ran || answer.Code != http.StatusTeapot {
		t.Errorf("%q: the status is %d, the handler ran: %v", header, answer.Code, ran)
	}
}

func TestGoodTokenPasses(t *testing.T) {
	passes(t, "Bearer "+signed(t, jwt.SigningMethodHS256, secret, time.Hour))
}

func TestWrongSignature(t *testing.T) {
	refused(t, "Bearer "+signed(t, jwt.SigningMethodHS256, []byte("somebody else"), time.Hour))
	good := signed(t, jwt.SigningMethodHS256, secret, time.Hour)
	refused(t, "Bearer "+good[:strings.LastIndex(good, ".")+1])
	refused(t, "Bearer nonsense")
}

func TestNoToken(t *testing.T) {
	refused(t, "")
	refused(t, "Bearer")
	refused(t, "Bearer ")
}

func TestExpiredToken(t *testing.T) {
	refused(t, "Bearer "+signed(t, jwt.SigningMethodHS256, secret, -time.Hour))
}

func TestOtherScheme(t *testing.T) {
	refused(t, "Basic c29tZW9uZTpwYXNzd29yZA==")
	refused(t, "Basic "+signed(t, jwt.SigningMethodHS256, secret, time.Hour))
}

func TestBearerInSmallLetters(t *testing.T) {
	passes(t, "bearer "+signed(t, jwt.SigningMethodHS256, secret, time.Hour))
}

func TestOtherSigningMethod(t *testing.T) {
	for _, method := range []jwt.SigningMethod{jwt.SigningMethodHS384, jwt.SigningMethodHS512} {
		refused(t, "Bearer "+signed(t, method, secret, time.Hour))
	}
	refused(t, "Bearer "+signed(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, time.Hour))
}

func printed(t *testing.T, do func()) string {
	t.Helper()
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	out, errs := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = write, write
	log.SetOutput(write)
	do()
	os.Stdout, os.Stderr = out, errs
	log.SetOutput(errs)
	write.Close()
	raw, err := io.ReadAll(read)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestTokenIsNotShown(t *testing.T) {
	good := signed(t, jwt.SigningMethodHS256, secret, time.Hour)
	for _, token := range []string{
		good, good[:len(good)-4] + "AAAA", good + "!", good + ".more", signed(t, jwt.SigningMethodHS256, secret, -time.Hour), signed(t, jwt.SigningMethodHS512, secret, time.Hour),
	} {
		seen := printed(t, func() {
			answer, _ := call("Bearer " + token)
			var headers bytes.Buffer
			answer.Header().Write(&headers)
			fmt.Println(headers.String(), answer.Body)
		})
		for _, part := range strings.Split(token, ".")[1:] {
			if len(part) > 10 && strings.Contains(seen, part[:len(part)-5]) || strings.Contains(seen, string(secret)) {
				t.Errorf("the token or the secret is shown: %s", seen)
			}
		}
	}
}
