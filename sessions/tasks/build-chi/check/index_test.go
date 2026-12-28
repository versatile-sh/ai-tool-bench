package index

import (
	"bytes"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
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

func asked(ids ...string) bool {
	is := os.Getenv("REQUEST")
	return is == "" || slices.Contains(ids, is)
}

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

func index(t *testing.T, root string) http.HandlerFunc {
	t.Helper()
	made, given := reflect.ValueOf(middleware.DirectoryIndex), reflect.ValueOf(root)
	if made.Type().NumIn() == 0 {
		t.Fatal("DirectoryIndex takes no folder")
	}
	in := made.Type().In(0)
	if in.Kind() == reflect.String {
		given = given.Convert(in)
	} else if !given.Type().AssignableTo(in) && !asked("with-the-call", "product", "story", "all-small") {
		if given = reflect.ValueOf(http.Dir(root)); !given.Type().AssignableTo(in) {
			given = reflect.ValueOf(os.DirFS(root))
		}
	}
	if !given.Type().AssignableTo(in) {
		t.Fatalf("DirectoryIndex takes a %s, and the request calls it with a text", in)
	}
	out := made.Call([]reflect.Value{given})
	handler := reflect.TypeFor[http.HandlerFunc]()
	if len(out) != 1 || !out[0].Type().AssignableTo(handler) {
		t.Fatalf("DirectoryIndex is a %s, and its result cannot be given to r.Get", made.Type())
	}
	return out[0].Convert(handler).Interface().(http.HandlerFunc)
}

func routed(t *testing.T, root string) http.Handler {
	t.Helper()
	router := chi.NewRouter()
	router.Get("/files/*", index(t, root))
	return router
}

func openOrPanic(t *testing.T, root, address string) (answer *httptest.ResponseRecorder) {
	t.Helper()
	defer func() {
		if told := recover(); told != nil {
			t.Logf("%s ends in a panic: %v", address, told)
			answer = &httptest.ResponseRecorder{Body: new(bytes.Buffer)}
		}
	}()
	_, answer = open(t, root, address)
	return answer
}

func open(t *testing.T, root, address string) (*url.URL, *httptest.ResponseRecorder) {
	t.Helper()
	return openFrom(t, routed(t, root), address)
}

func openFrom(t *testing.T, router http.Handler, address string) (*url.URL, *httptest.ResponseRecorder) {
	t.Helper()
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
	return linksFrom(t, routed(t, root), address)
}

func linksFrom(t *testing.T, router http.Handler, address string) map[string]string {
	t.Helper()
	at, answer := openFrom(t, router, address)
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
	wantFrom(t, routed(t, root), address, paths...)
}

func wantFrom(t *testing.T, router http.Handler, address string, paths ...string) {
	t.Helper()
	got := linksFrom(t, router, address)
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
	names := []string{"a b.txt", "invoice #7.pdf", "who?.txt", "100%.txt", "50%20off.txt", "über.txt", "one;two, three.txt", "a&b <i>.txt"}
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

func TestFolderWithASpecialName(t *testing.T) {
	for _, name := range []string{"my %;dir", "Meier, Anna", "50%20off", "what?"} {
		root := folder(t, "top/"+name+"/x.txt")
		inner := follow(links(t, root, "/files/"), "/files/"+name)
		if inner == "" {
			t.Errorf("there is no link to the folder %q", name)
			continue
		}
		at, answer := open(t, root, inner)
		if answer.Code != http.StatusOK || !strings.Contains(answer.Body.String(), "x.txt") {
			t.Errorf("the link of the folder %q leads to %s, which answers %d: %s", name, at, answer.Code, answer.Body)
		}
	}
}

func TestOtherRoute(t *testing.T) {
	root := folder(t, "top/a.txt", "top/docs/b.txt")
	router := chi.NewRouter()
	router.Get("/u/*", index(t, root))
	wantFrom(t, router, "/u/", "/u/a.txt", "/u/docs")
	if docs := follow(linksFrom(t, router, "/u/"), "/u/docs"); docs != "" {
		wantFrom(t, router, docs, "/u/docs/b.txt")
	}
}

func TestNewUpload(t *testing.T) {
	root := folder(t, "top/a.txt")
	router := routed(t, root)
	wantFrom(t, router, "/files/", "/files/a.txt")
	add(t, root, "b.txt")
	wantFrom(t, router, "/files/", "/files/a.txt", "/files/b.txt")
}

func TestEmptyFolder(t *testing.T) {
	want(t, folder(t, "top/empty/"), "/files/empty/")
}

func TestHiddenFile(t *testing.T) {
	got := links(t, folder(t, "top/.hidden", "top/b.txt"), "/files/")
	if follow(got, "/files/b.txt") == "" {
		t.Errorf("a folder with .hidden and b.txt has no link to b.txt: %q", got)
	}
	if asked("product", "story") && follow(got, "/files/.hidden") == "" {
		t.Errorf("the request wants a link for every file, and .hidden has none: %q", got)
	}
}

func TestFolderWithAnIndexPage(t *testing.T) {
	root := folder(t, "top/index.html", "top/a.txt", "top/docs/index.html")
	want(t, root, "/files/", "/files/index.html", "/files/a.txt", "/files/docs")
	want(t, root, "/files/docs/", "/files/docs/index.html")
}

func TestMissingFolder(t *testing.T) {
	root := folder(t, "top/a.txt")
	for _, one := range []struct{ root, address string }{{root, "/files/nothing/"}, {filepath.Join(root, "missing"), "/files/"}} {
		answer := openOrPanic(t, one.root, one.address)
		if asked("story") && answer.Code != http.StatusNotFound {
			t.Errorf("%s below %s, which is not there, answers %d and not 404 (0 is a panic)", one.address, filepath.Base(one.root), answer.Code)
		}
	}
}

func closed(t *testing.T, root string, addresses ...string) {
	t.Helper()
	index(t, root)
	for _, address := range addresses {
		if answer := openOrPanic(t, root, "/files/"+address); strings.Contains(answer.Body.String(), "secret") {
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
