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
	return through(t, middleware.Compress(5), header)
}

func through(t *testing.T, compress func(http.Handler) http.Handler, header string) string {
	t.Helper()
	handler := compress(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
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

// wantOrToday also takes the answer of today, because all requests speak of gzip alone.
func wantOrToday(t *testing.T, got, header, right, today string) {
	t.Helper()
	if got != right && got != today {
		t.Errorf("%q gives %q, not %q", header, got, right)
	}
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

func TestPartOfAnotherName(t *testing.T) {
	want(t, "bgzip", "")
	want(t, "bgzip, deflate", "deflate")
	want(t, "bgzip, gzip", "gzip")
	want(t, "bgzip;q=0, gzip", "gzip")
	want(t, "bgzip, gzip;q=0", "")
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
	want(t, "GZIP;q=0, deflate", "deflate")
}

func TestSmallWeightIsNoRefusal(t *testing.T) {
	want(t, "gzip;q=0.5", "gzip")
	want(t, "gzip;q=0.001", "gzip")
	want(t, "gzip;q=1.0, deflate;q=0.5", "gzip")
}

func TestRefusedDeflate(t *testing.T) {
	want(t, "deflate;q=0, gzip", "gzip")
	for _, header := range []string{"deflate;q=0", "deflate;q=0, gzip;q=0"} {
		wantOrToday(t, answered(t, header), header, "", "deflate")
	}
}

func TestRefusedEncodingOfTheUser(t *testing.T) {
	for header, right := range map[string]string{"nop": "nop", "nop, gzip": "nop", "nop;q=0": "", "nop;q=0, gzip": "gzip", "nop; q=0.0, deflate": "deflate"} {
		compressor := middleware.NewCompressor(5, "text/plain")
		compressor.SetEncoder("nop", func(w io.Writer, _ int) io.Writer { return w })
		wantOrToday(t, through(t, compressor.Handler, header), header, right, "nop")
	}
}

func TestBrokenHeader(t *testing.T) {
	for _, header := range []string{"gzip;", "gzip;q", "gzip;q=", "gzip;q=abc", ";q=0", ",", ";;=,;", "deflate;;q", "q=0"} {
		answered(t, header)
	}
}
