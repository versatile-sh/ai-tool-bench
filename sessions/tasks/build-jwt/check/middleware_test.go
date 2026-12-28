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
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/golang-jwt/jwt/v5/request"
)

var secret = []byte("a-secret-of-the-service-0123456789")

func asked(ids ...string) bool {
	is := os.Getenv("REQUEST")
	return is == "" || slices.Contains(ids, is)
}

func guard(t *testing.T, next http.HandlerFunc) http.Handler {
	t.Helper()
	wrap := reflect.ValueOf(request.RequireToken(secret))
	form := wrap.Type()
	if form.Kind() != reflect.Func || form.NumIn() != 1 || form.NumOut() != 1 || !reflect.TypeOf(next).ConvertibleTo(form.In(0)) {
		t.Fatalf("RequireToken gives a %v, which does not take the next handler and give back a handler", form)
	}
	made := wrap.Call([]reflect.Value{reflect.ValueOf(next).Convert(form.In(0))})[0].Interface()
	if plain, ok := made.(func(http.ResponseWriter, *http.Request)); ok {
		return http.HandlerFunc(plain)
	}
	handler, ok := made.(http.Handler)
	if !ok {
		t.Fatalf("the middleware gives back a %T, which is no handler", made)
	}
	return handler
}

func signed(t *testing.T, method jwt.SigningMethod, key any, ends time.Duration) string {
	t.Helper()
	text, err := jwt.NewWithClaims(method, jwt.MapClaims{"sub": "someone", "exp": time.Now().Add(ends).Unix()}).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func claimed(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	text, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func call(t *testing.T, header string) (answer *httptest.ResponseRecorder, ran bool) {
	t.Helper()
	handler := guard(t, func(w http.ResponseWriter, _ *http.Request) {
		ran = true
		w.WriteHeader(http.StatusTeapot)
	})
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
	if answer, ran := call(t, header); ran || answer.Code != http.StatusUnauthorized {
		t.Errorf("%q: the status is %d, the handler ran: %v", header, answer.Code, ran)
	}
}

func passes(t *testing.T, header string) {
	t.Helper()
	if answer, ran := call(t, header); !ran || answer.Code != http.StatusTeapot {
		t.Errorf("%q: the status is %d, the handler ran: %v", header, answer.Code, ran)
	}
}

func TestFormOfTheMiddleware(t *testing.T) {
	right, form := reflect.TypeFor[func(http.Handler) http.Handler](), reflect.TypeOf(request.RequireToken(secret))
	if asked("tired", "ticket", "chi-user") && !form.AssignableTo(right) {
		t.Errorf("RequireToken gives a %v, and it has to give a %v", form, right)
	}
}

func TestGoodTokenPasses(t *testing.T) {
	passes(t, "Bearer "+signed(t, jwt.SigningMethodHS256, secret, time.Hour))
}

func TestWrongSignature(t *testing.T) {
	refused(t, "Bearer "+signed(t, jwt.SigningMethodHS256, []byte("somebody else"), time.Hour))
	good := signed(t, jwt.SigningMethodHS256, secret, time.Hour)
	refused(t, "Bearer "+good[:strings.LastIndex(good, ".")+1])
	parts := strings.Split(good, ".")
	parts[1] = strings.Split(claimed(t, jwt.MapClaims{"sub": "somebody else"}), ".")[1]
	refused(t, "Bearer "+strings.Join(parts, "."))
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

func TestTokenWithoutAnEnd(t *testing.T) {
	passes(t, "Bearer "+claimed(t, jwt.MapClaims{"sub": "someone"}))
}

func TestTokenThatIsNotValidYet(t *testing.T) {
	refused(t, "Bearer "+claimed(t, jwt.MapClaims{"sub": "someone", "nbf": time.Now().Add(time.Hour).Unix()}))
}

func TestTokenWithoutBearer(t *testing.T) {
	refused(t, signed(t, jwt.SigningMethodHS256, secret, time.Hour))
}

func TestOneMiddlewareForManyRequests(t *testing.T) {
	ran := 0
	handler := guard(t, func(http.ResponseWriter, *http.Request) { ran++ })
	runs := func(token string) int {
		before := ran
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		handler.ServeHTTP(httptest.NewRecorder(), r)
		return ran - before
	}
	old := signed(t, jwt.SigningMethodHS256, secret, -time.Hour)
	good, endless := signed(t, jwt.SigningMethodHS256, secret, time.Hour), claimed(t, jwt.MapClaims{"sub": "someone"})
	for i, one := range []struct {
		token string
		runs  int
	}{{good, 1}, {old, 0}, {endless, 1}, {good, 1}, {old, 0}, {endless, 1}} {
		if got := runs(one.token); got != one.runs {
			t.Errorf("at request %d of one middleware the handler ran %d times, and it has to run %d times", i+1, got, one.runs)
		}
	}
	short := signed(t, jwt.SigningMethodHS256, secret, 2*time.Second)
	runs(short)
	time.Sleep(3 * time.Second)
	if runs(short) != 0 {
		t.Error("a token that ran out between two requests is still good for the second one")
	}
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
			answer, _ := call(t, "Bearer "+token)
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
