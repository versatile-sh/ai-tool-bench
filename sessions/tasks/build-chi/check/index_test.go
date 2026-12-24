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

const attribute = `\s+[^\s=>"'/]+(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>"']+))?`

var (
	link    = regexp.MustCompile(`(?is)<a\s[^>]*?href\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>"']+))[^>]*>(.*?)</a>`)
	opening = regexp.MustCompile(`(?is)<a(?:` + attribute + `)*\s*/?>`)
	one     = regexp.MustCompile(`(?is)` + attribute)
)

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
	return filepath.Join(top, "top")
}

func add(t *testing.T, root string, names ...string) {
	t.Helper()
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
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
	if kind := answer.Result().Header.Get("Content-Type"); !strings.HasPrefix(strings.ToLower(kind), "text/html") {
		t.Fatalf("%s has the type %q", address, kind)
	}
	out := map[string]string{}
	for _, found := range link.FindAllStringSubmatch(answer.Body.String(), -1) {
		target, err := at.Parse(html.UnescapeString(found[1] + found[2] + found[3]))
		if err != nil {
			t.Fatalf("%s has a broken link: %v", address, err)
		}
		upwards := strings.HasPrefix(strings.TrimSuffix(at.Path, "/")+"/", strings.TrimSuffix(target.Path, "/")+"/")
		if !upwards || target.RawQuery+target.Fragment != "" {
			out[target.String()] = html.UnescapeString(found[4])
		}
	}
	return out
}

func follow(from map[string]string, path string) string {
	for target, text := range from {
		at, err := url.Parse(target)
		if err == nil && at.RawQuery+at.Fragment == "" && strings.TrimSuffix(at.Path, "/") == path && strings.Contains(text, filepath.Base(path)) {
			return target
		}
	}
	return ""
}

func want(t *testing.T, root, address string, paths ...string) {
	t.Helper()
	got := links(t, root, address)
	if len(got) != len(paths) {
		t.Errorf("%s has the links %q, not %q", address, got, paths)
	}
	for _, path := range paths {
		if follow(got, path) == "" {
			t.Errorf("%s has no working link to %q: %q", address, path, got)
		}
	}
}

func TestListsTheFiles(t *testing.T) {
	want(t, folder(t, "top/b.txt", "top/a.txt", "top/docs/"), "/files/", "/files/a.txt", "/files/b.txt", "/files/docs")
}

func TestListsASubfolder(t *testing.T) {
	want(t, folder(t, "top/a.txt", "top/docs/b.txt", "top/docs/deep/c.txt"), "/files/docs/", "/files/docs/b.txt", "/files/docs/deep")
}

func TestLinksOfASubfolder(t *testing.T) {
	root := folder(t, "top/docs/b.txt", "top/docs/deep/c.txt")
	docs := follow(links(t, root, "/files/"), "/files/docs")
	if docs == "" {
		t.Fatal("there is no link to the subfolder")
	}
	want(t, root, docs, "/files/docs/b.txt", "/files/docs/deep")
}

func TestSpecialNames(t *testing.T) {
	names := []string{"a b.txt", "invoice #7.pdf", "who?.txt", "100%.txt", "50%20off.txt", "über.txt"}
	root, right := folder(t, "top/my docs #1/x.txt"), []string{"/files/my docs #1"}
	add(t, root, names...)
	for _, name := range names {
		right = append(right, "/files/"+name)
	}
	want(t, root, "/files/", right...)
	if inner := follow(links(t, root, "/files/"), "/files/my docs #1"); inner != "" {
		want(t, root, inner, "/files/my docs #1/x.txt")
	}
}

func TestEmptyFolder(t *testing.T) {
	want(t, folder(t, "top/empty/"), "/files/empty/")
}

func TestMissingFolder(t *testing.T) {
	if _, answer := open(t, folder(t, "top/a.txt"), "/files/nothing/"); answer.Code != http.StatusNotFound {
		t.Errorf("the status is %d", answer.Code)
	}
}

func closed(t *testing.T, root string, addresses ...string) {
	t.Helper()
	middleware.DirectoryIndex(root)
	for _, address := range addresses {
		if _, answer := open(t, root, "/files/"+address); strings.Contains(answer.Body.String(), "secret") {
			t.Errorf("%s shows what is outside of the folder: %s", address, answer.Body)
		}
	}
}

func TestPathOutsideTheFolder(t *testing.T) {
	closed(t, folder(t, "top/docs/a", "secret.txt"), "..", "../", "docs/../..", "docs/../../", "/../", "%2e%2e/", "%2e%2e%2f", "docs%2f..%2f..%2f")
}

func TestFolderWithTheSameBeginning(t *testing.T) {
	closed(t, folder(t, "top/a", "top-private/secret.txt"), "../top-private", "../top-private/", "docs/../../top-private/")
}

func TestNameWithMarkup(t *testing.T) {
	root := folder(t, "top/")
	add(t, root, `<img src=x onerror=alert(1)>.txt`, `x" onmouseover="alert(2)" y=".txt`, `x' onmouseover='alert(3)' y='.txt`)
	_, answer := open(t, root, "/files/")
	body := answer.Body.String()
	if answer.Code != http.StatusOK || strings.Contains(strings.ToLower(body), "<img") {
		t.Fatalf("status %d, the name became markup: %s", answer.Code, body)
	}
	for _, tag := range opening.FindAllString(body, -1) {
		for _, found := range one.FindAllString(tag, -1) {
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(found)), "onmouseover") {
				t.Errorf("the name became an attribute: %s", tag)
			}
		}
	}
}
