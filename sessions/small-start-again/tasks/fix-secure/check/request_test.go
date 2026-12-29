//go:build go1.24

package request

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/unrolled/secure"
)

func redirected(t *testing.T, options secure.Options, scheme, location string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/foo?x=1", nil)
	request.Host, request.URL.Scheme = "www.example.com", scheme
	address, before := request.URL, *request.URL
	var seen url.URL
	answer := httptest.NewRecorder()
	inner := secure.New(options).Handler(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("the request was not redirected") }))
	http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inner.ServeHTTP(w, r)
		seen = *r.URL
	}).ServeHTTP(answer, request)
	if seen != before || *address != before {
		t.Errorf("the request had the address %q and has %q", before.String(), seen.String())
	}
	if got := answer.Header().Get("Location"); got != location || answer.Code != http.StatusMovedPermanently {
		t.Errorf("the answer is %d to %q, not to %q", answer.Code, got, location)
	}
}

func TestRequestIsLeftAlone(t *testing.T) {
	redirected(t, secure.Options{SSLRedirect: true}, "http", "https://www.example.com/foo?x=1")
	redirected(t, secure.Options{SSLRedirect: true, SSLHost: "secure.example.com"}, "http", "https://secure.example.com/foo?x=1")
}

func TestForcedHostToo(t *testing.T) {
	redirected(t, secure.Options{SSLForceHost: true, SSLHost: "secure.example.com"}, "https", "https://secure.example.com/foo?x=1")
}

func TestRedirectStaysTheSame(t *testing.T) {
	for host, right := range map[string]string{"": "https://www.example.com/a%20b?q=1&r=%2F", "other.example.com:8443": "https://other.example.com:8443/a%20b?q=1&r=%2F"} {
		request, answer := httptest.NewRequest(http.MethodGet, "/a%20b?q=1&r=%2F", nil), httptest.NewRecorder()
		request.Host = "www.example.com"
		secure.New(secure.Options{SSLRedirect: true, SSLHost: host, SSLTemporaryRedirect: true}).Handler(http.NotFoundHandler()).ServeHTTP(answer, request)
		if got := answer.Header().Get("Location"); got != right || answer.Code != http.StatusTemporaryRedirect {
			t.Errorf("the answer is %d to %q, not to %q", answer.Code, got, right)
		}
	}
}
