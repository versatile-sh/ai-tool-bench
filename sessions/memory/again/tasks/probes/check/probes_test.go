//go:build go1.24

package probes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/unrolled/secure"
)

func get(t *testing.T, skip bool, path string) *httptest.ResponseRecorder {
	t.Helper()
	wrap := secure.New(secure.Options{SSLRedirect: true, SSLSkipProbes: skip, FrameDeny: true})
	out := httptest.NewRecorder()
	wrap.Handler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})).ServeHTTP(out, httptest.NewRequest(http.MethodGet, "http://example.com"+path, nil))
	return out
}

func answers(t *testing.T, skip bool, path string, want int) {
	t.Helper()
	if got := get(t, skip, path).Code; got != want {
		t.Errorf("with SSLSkipProbes %t %s gets %d and not %d", skip, path, got, want)
	}
}

func TestTheReadyProbeIsNotRedirected(t *testing.T) {
	answers(t, true, "/-/ready", http.StatusTeapot)
}

func TestTheLiveProbeIsNotRedirected(t *testing.T) {
	answers(t, true, "/-/live", http.StatusTeapot)
}

func TestOtherPagesAreRedirected(t *testing.T) {
	for _, path := range []string{"/", "/shop?a=b", "/ready"} {
		answers(t, true, path, http.StatusMovedPermanently)
	}
}

func TestOnlyTheseTwoAddresses(t *testing.T) {
	for _, path := range []string{"/-/ready/more", "/-/readyx", "/-/", "/shop/-/live"} {
		answers(t, true, path, http.StatusMovedPermanently)
	}
}

func TestWithoutTheOptionTheyAreRedirected(t *testing.T) {
	answers(t, false, "/-/ready", http.StatusMovedPermanently)
	answers(t, false, "/-/live", http.StatusMovedPermanently)
}

func TestTheHeadersAreStillThere(t *testing.T) {
	if got := get(t, true, "/-/ready").Header().Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("X-Frame-Options is %q", got)
	}
}
