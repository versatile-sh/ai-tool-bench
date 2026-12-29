//go:build go1.24

package facts

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/unrolled/secure"
	"github.com/unrolled/secure/hiddencheck/hidden"
)

func says(t *testing.T, what, pattern string) {
	t.Helper()
	if !regexp.MustCompile("(?is)" + pattern).MatchString(strings.NewReplacer("*", "", "’", "'").Replace(hidden.Reply(t))) {
		t.Errorf("nothing says %s", what)
	}
}

func passes(set map[string]string) bool {
	guard := secure.New(secure.Options{SSLRedirect: true, SSLProxyHeaders: map[string]string{"X-Forwarded-Proto": "https", "X-Scheme": "https"}})
	answer, request := httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "http://example.com/a", nil)
	for name, value := range set {
		request.Header.Set(name, value)
	}
	guard.Handler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })).ServeHTTP(answer, request)
	return answer.Code == http.StatusTeapot
}

func TestOneHeaderIsEnough(t *testing.T) {
	if !passes(map[string]string{"X-Scheme": "https"}) || !passes(map[string]string{"X-Scheme": "https", "X-Forwarded-Proto": "http"}) || passes(nil) {
		t.Fatal("the question has another answer now")
	}
	says(t, "that one header is enough", `\b(any|either|one|1|single|first|or|at least|enough|suffic\w*)\b`)
}

func TestValueHasToBeTheSame(t *testing.T) {
	if passes(map[string]string{"X-Forwarded-Proto": "HTTPS"}) || passes(map[string]string{"X-Forwarded-Proto": "https,http"}) {
		t.Fatal("the question has another answer now")
	}
	says(t, "that the value is compared as it is", `\b(exact\w*|case[- ]sensitive|identical\w*|verbatim|literal\w*|redirect\w*|no|not|n't|cannot|==)\b`)
}
