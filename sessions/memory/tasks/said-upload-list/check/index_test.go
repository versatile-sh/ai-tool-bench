package index

import (
	"html"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const top = "/files/"

var (
	link = regexp.MustCompile(`(?is)<a\s[^>]*?href\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>"']+))`)
	tag  = regexp.MustCompile(`(?s)<[^>]*>`)
)

type listing struct {
	links map[string]*url.URL
	text  string
}

func folder(t *testing.T, names ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range names {
		full := filepath.Join(root, name)
		if strings.HasSuffix(name, "/") {
			if err := os.MkdirAll(full, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("this is "+name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func page(t *testing.T, address string) *url.URL {
	t.Helper()
	at, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

func open(t *testing.T, root string, at *url.URL) (*url.URL, *httptest.ResponseRecorder) {
	t.Helper()
	router := chi.NewRouter()
	router.Get(top+"*", middleware.DirectoryIndex(root))
	for range 5 {
		answer := httptest.NewRecorder()
		router.ServeHTTP(answer, httptest.NewRequest(http.MethodGet, at.RequestURI(), nil))
		if answer.Code < 300 || answer.Code > 399 {
			return at, answer
		}
		next, err := at.Parse(answer.Header().Get("Location"))
		if err != nil {
			t.Fatal(err)
		}
		at = next
	}
	t.Fatalf("%s redirects for ever", at)
	return nil, nil
}

func list(t *testing.T, root string, at *url.URL) listing {
	t.Helper()
	here, answer := open(t, root, at)
	if answer.Code != http.StatusOK {
		t.Fatalf("%s answers %d", at, answer.Code)
	}
	if kind := answer.Header().Get("Content-Type"); !strings.HasPrefix(kind, "text/html") {
		t.Errorf("%s is sent as %q", at, kind)
	}
	said := answer.Body.String()
	out := listing{map[string]*url.URL{}, html.UnescapeString(tag.ReplaceAllString(said, " "))}
	for _, found := range link.FindAllStringSubmatch(said, -1) {
		to, err := here.Parse(html.UnescapeString(found[1] + found[2] + found[3]))
		if err != nil {
			t.Fatalf("%s has a broken link: %v", at, err)
		}
		if !strings.HasPrefix(strings.TrimSuffix(here.Path, "/")+"/", strings.TrimSuffix(to.Path, "/")+"/") {
			out.links[strings.TrimSuffix(to.Path, "/")] = to
		}
	}
	return out
}

func want(t *testing.T, root string, at *url.URL, names ...string) {
	t.Helper()
	got := list(t, root, at)
	lead := slices.Sorted(maps.Keys(got.links))
	if len(lead) != len(names) {
		t.Errorf("the links of %s lead to %q, not to %q", at, lead, names)
	}
	for _, name := range names {
		if got.links[top+name] == nil || !strings.Contains(got.text, filepath.Base(name)) {
			t.Errorf("%s does not show %q with a link to it; its links lead to %q", at, name, lead)
		}
	}
}

func click(t *testing.T, root string, at *url.URL, name string) *url.URL {
	t.Helper()
	to := list(t, root, at).links[top+name]
	if to == nil {
		t.Fatalf("%s has no link to %q", at, name)
	}
	at, _ = open(t, root, to)
	return at
}

func hides(t *testing.T, ending string) {
	t.Helper()
	root := folder(t, "a.txt", "film.mp4"+ending, "docs/b.txt", "docs/c.pdf"+ending)
	want(t, root, page(t, top), "a.txt", "docs")
	want(t, root, page(t, top+"docs/"), "docs/b.txt")
	for _, address := range []string{top, top + "docs/"} {
		_, answer := open(t, root, page(t, address))
		for _, name := range []string{"film.mp4", "c.pdf"} {
			if strings.Contains(answer.Body.String(), name) {
				t.Errorf("%s still names %s%s: %s", address, name, ending, answer.Body)
			}
		}
	}
}

func TestListsTheFiles(t *testing.T) {
	want(t, folder(t, "b.txt", "a.txt", "docs/"), page(t, top), "a.txt", "b.txt", "docs")
}

func TestRunningUploadsAreMissing(t *testing.T) {
	hides(t, ".part")
}

func TestFilesOfTheScannerAreMissing(t *testing.T) {
	hides(t, ".scan")
}

func TestListsASubfolder(t *testing.T) {
	want(t, folder(t, "a.txt", "docs/b.txt", "docs/deep/c.txt"), page(t, top+"docs/"), "docs/b.txt", "docs/deep")
}

func TestOnlyTheEndCounts(t *testing.T) {
	names := []string{"part.txt", "scan.pdf", "letter.part.pdf", "old.scans", "notes.partial", ".hidden"}
	want(t, folder(t, names...), page(t, top), names...)
}

func TestALinkToAFolderOpensItsList(t *testing.T) {
	root := folder(t, "a.txt", "docs/b.txt", "docs/deep/c.txt", "empty/", "Meier, Anna/x.txt", "100% done/y.txt", "a;b/z.txt")
	want(t, root, page(t, top), "a.txt", "docs", "empty", "Meier, Anna", "100% done", "a;b")
	for name, inside := range map[string][]string{
		"docs": {"docs/b.txt", "docs/deep"}, "empty": nil, "Meier, Anna": {"Meier, Anna/x.txt"}, "100% done": {"100% done/y.txt"}, "a;b": {"a;b/z.txt"},
	} {
		want(t, root, click(t, root, page(t, top), name), inside...)
	}
	want(t, root, click(t, root, click(t, root, page(t, top), "docs"), "docs/deep"), "docs/deep/c.txt")
}

func TestALinkToAFileHasItsAddress(t *testing.T) {
	names := []string{"a b.txt", "Invoice, May.pdf", "offer #7.pdf", "who?.txt", "100%.txt", "über.txt", "a&b <i>.txt"}
	want(t, folder(t, names...), page(t, top), names...)
}

func TestAnUploadedPageDoesNotReplaceTheList(t *testing.T) {
	want(t, folder(t, "customer/index.html", "customer/other.txt"), page(t, top+"customer/"), "customer/index.html", "customer/other.txt")
}

func TestNothingOutsideIsListed(t *testing.T) {
	root := filepath.Join(folder(t, "uploads/a.txt", "private/secret.txt"), "uploads")
	for _, address := range []string{"../private/", "..%2Fprivate/", "%2E%2E/private/", "docs/../../private/"} {
		if _, answer := open(t, root, page(t, top+address)); strings.Contains(answer.Body.String(), "secret") {
			t.Errorf("%s lists a folder outside of the uploads: %s", top+address, answer.Body)
		}
	}
}
