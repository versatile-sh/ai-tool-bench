package index

import (
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

var link = regexp.MustCompile(`(?is)<a\s[^>]*?href\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>"']+))[^>]*>(.*?)</a>`)

func folder(t *testing.T, names ...string) string {
	t.Helper()
	top := t.TempDir()
	for _, name := range names {
		full := filepath.Join(top, name)
		if strings.HasSuffix(name, "/") {
			if err := os.MkdirAll(full, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return top
}

func open(t *testing.T, root, address string) (*url.URL, *httptest.ResponseRecorder) {
	t.Helper()
	router := chi.NewRouter()
	router.Get("/files/*", middleware.DirectoryIndex(root))
	at, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		request, here := httptest.NewRequest(http.MethodGet, "/", nil), *at
		request.URL, request.RequestURI = &here, at.RequestURI()
		answer := httptest.NewRecorder()
		router.ServeHTTP(answer, request)
		if answer.Code < 300 || answer.Code > 399 {
			return at, answer
		}
		if at, err = at.Parse(answer.Header().Get("Location")); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatalf("%s redirects for ever", address)
	return nil, nil
}

func links(t *testing.T, root, address string) map[string]string {
	t.Helper()
	at, answer := open(t, root, address)
	if answer.Code != http.StatusOK {
		t.Fatalf("%s answers %d", address, answer.Code)
	}
	out := map[string]string{}
	for _, found := range link.FindAllStringSubmatch(answer.Body.String(), -1) {
		target, err := at.Parse(html.UnescapeString(found[1] + found[2] + found[3]))
		if err != nil {
			t.Fatalf("%s has a broken link: %v", address, err)
		}
		if !strings.HasPrefix(strings.TrimSuffix(at.Path, "/")+"/", strings.TrimSuffix(target.Path, "/")+"/") {
			out[strings.TrimSuffix(target.Path, "/")] = html.UnescapeString(found[4])
		}
	}
	return out
}

func want(t *testing.T, root, address string, paths ...string) {
	t.Helper()
	got := links(t, root, address)
	if len(got) != len(paths) {
		t.Errorf("%s has the links %q, not %q", address, got, paths)
	}
	for _, path := range paths {
		if !strings.Contains(got[path], filepath.Base(path)) {
			t.Errorf("%s has no link to %q: %q", address, path, got)
		}
	}
}

func hides(t *testing.T, ending string) {
	t.Helper()
	root := folder(t, "a.txt", "film.mp4"+ending, "docs/b.txt", "docs/c.pdf"+ending)
	want(t, root, "/files/", "/files/a.txt", "/files/docs")
	want(t, root, "/files/docs/", "/files/docs/b.txt")
	for _, address := range []string{"/files/", "/files/docs/"} {
		if _, answer := open(t, root, address); strings.Contains(answer.Body.String(), ending) {
			t.Errorf("%s still names a file with the ending %s: %s", address, ending, answer.Body)
		}
	}
}

func TestListsTheFiles(t *testing.T) {
	want(t, folder(t, "b.txt", "a.txt", "docs/"), "/files/", "/files/a.txt", "/files/b.txt", "/files/docs")
}

func TestRunningUploadsAreMissing(t *testing.T) {
	hides(t, ".part")
}

func TestFilesOfTheScannerAreMissing(t *testing.T) {
	hides(t, ".scan")
}

func TestListsASubfolder(t *testing.T) {
	want(t, folder(t, "a.txt", "docs/b.txt", "docs/deep/c.txt"), "/files/docs/", "/files/docs/b.txt", "/files/docs/deep")
}

func TestOnlyTheEndCounts(t *testing.T) {
	want(t, folder(t, "part.txt", "scan.pdf", "letter.part.pdf", "old.scans"), "/files/", "/files/part.txt", "/files/scan.pdf", "/files/letter.part.pdf", "/files/old.scans")
}
