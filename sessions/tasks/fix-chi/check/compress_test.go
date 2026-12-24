package compress

import (
	"compress/flate"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5/middleware"
)

const page = "hello from the shop"

func answered(t *testing.T, header string) string {
	t.Helper()
	handler := middleware.Compress(5)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		io.WriteString(w, page)
	}))
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	if header != "" {
		request.Header.Set("Accept-Encoding", header)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	answer := recorder.Result()
	encoding := answer.Header.Get("Content-Encoding")
	var body io.Reader = answer.Body
	var err error
	switch encoding {
	case "gzip":
		if body, err = gzip.NewReader(answer.Body); err != nil {
			t.Fatalf("%q: %v", header, err)
		}
	case "deflate":
		body = flate.NewReader(answer.Body)
	}
	if text, err := io.ReadAll(body); err != nil || string(text) != page {
		t.Fatalf("%q: the page is %q, the error is %v", header, text, err)
	}
	return encoding
}

func want(t *testing.T, header, right string) {
	t.Helper()
	if got := answered(t, header); got != right {
		t.Errorf("%q gives %q, not %q", header, got, right)
	}
}

func TestRefusedGzip(t *testing.T) {
	want(t, "gzip;q=0", "")
	want(t, "gzip;q=0, deflate", "deflate")
	want(t, "deflate, gzip;q=0", "deflate")
}

func TestOtherClientsAsBefore(t *testing.T) {
	want(t, "gzip", "gzip")
	want(t, "gzip, deflate, br", "gzip")
	want(t, "deflate", "deflate")
	want(t, "GZip", "gzip")
	want(t, "br", "")
	want(t, "", "")
}

func TestZeroWithSpacesOrDecimals(t *testing.T) {
	want(t, "gzip; q=0, deflate", "deflate")
	want(t, "gzip;q=0.0, deflate", "deflate")
	want(t, "gzip;q=0.000", "")
}

func TestSmallWeightIsNoRefusal(t *testing.T) {
	want(t, "gzip;q=0.5", "gzip")
	want(t, "gzip;q=0.001", "gzip")
	want(t, "gzip;q=1.0, deflate;q=0.5", "gzip")
}

func TestRefusedDeflate(t *testing.T) {
	want(t, "deflate;q=0", "")
	want(t, "deflate;q=0, gzip", "gzip")
	want(t, "deflate;q=0, gzip;q=0", "")
}

func TestBrokenHeader(t *testing.T) {
	for _, header := range []string{"gzip;", "gzip;q", "gzip;q=", "gzip;q=abc", ";q=0", ",", ";;=,;", "deflate;;q", "q=0"} {
		answered(t, header)
	}
}
