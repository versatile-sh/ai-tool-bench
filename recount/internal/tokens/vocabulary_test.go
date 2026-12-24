package tokens

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestABusyServerIsAskedAgainAndAClearNoIsNot(t *testing.T) {
	usual := pauses
	pauses = slices.Repeat([]time.Duration{time.Millisecond}, len(usual))
	defer func() { pauses = usual }()
	for name, c := range map[string]struct {
		answers []int
		asked   int
		fine    bool
	}{
		"busy twice":  {[]int{429, 503, 200}, 3, true},
		"always busy": {[]int{503}, len(usual) + 1, false},
		"a clear no":  {[]int{404}, 1, false},
	} {
		asked := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(c.answers[min(asked, len(c.answers)-1)])
			asked++
			_, _ = w.Write([]byte("text"))
		}))
		content, err := download(t.Context(), server.URL)
		server.Close()
		if asked != c.asked || (err == nil) != c.fine || c.fine && string(content) != "text" {
			t.Errorf("%s: asked %d times, %q, %v", name, asked, content, err)
		}
	}
}
