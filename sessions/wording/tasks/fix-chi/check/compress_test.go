package compress

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5/middleware"
)

func encoding(lines ...string) string {
	handler := middleware.Compress(5)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		io.WriteString(w, "hello")
	}))
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, line := range lines {
		request.Header.Add("Accept-Encoding", line)
	}
	answer := httptest.NewRecorder()
	handler.ServeHTTP(answer, request)
	return answer.Result().Header.Get("Content-Encoding")
}

func want(t *testing.T, right string, lines ...string) {
	t.Helper()
	if got := encoding(lines...); got != right {
		t.Errorf("%q gives %q, not %q", lines, got, right)
	}
}

func TestWeightZeroRefuses(t *testing.T) {
	want(t, "deflate", "gzip;q=0, deflate")
	want(t, "", "gzip;q=0")
	want(t, "gzip", "gzip, deflate")
}

func TestPartOfAnotherName(t *testing.T) {
	want(t, "", "bgzip")
	want(t, "deflate", "gzipped, deflate")
}

func TestOtherWaysToWriteZero(t *testing.T) {
	for _, zero := range []string{"0.0", "0.000", "0."} {
		want(t, "deflate", "gzip;q="+zero+", deflate")
	}
	want(t, "deflate", "gzip; q=0, deflate")
	want(t, "deflate", "gzip;Q=0, deflate")
}

func TestSeveralHeaderLines(t *testing.T) {
	want(t, "gzip", "br", "gzip")
	want(t, "deflate", "gzip;q=0", "deflate")
}

func TestUpperCaseAndSpaces(t *testing.T) {
	want(t, "gzip", "br , GZIP ; q=0.5")
	want(t, "gzip", "GZip")
}

func TestWeightThatIsNoWeight(t *testing.T) {
	for _, weight := range []string{"abc", "1.5", "-1", ""} {
		want(t, "deflate", "gzip;q="+weight+", deflate")
	}
}

func TestOldNameOfGzip(t *testing.T) {
	want(t, "gzip", "x-gzip")
	want(t, "deflate", "x-gzip;q=0, deflate")
}

func TestSmallWeightStillCounts(t *testing.T) {
	want(t, "gzip", "deflate;q=1.0, gzip;q=0.001")
}
