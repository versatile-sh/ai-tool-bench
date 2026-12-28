package include

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
)

type settings struct {
	Name  string
	Port  int
	Hosts []string
	Limit struct {
		Users, Files int
		Mail         struct{ Daily, Size int }
	}
}

type shop struct {
	Title string
	Port  int
	Limit struct{ Max, Min int }
	Tags  []string
	User  []struct {
		Name  string
		Admin bool
	}
	Count         int64
	Rate          float64
	Open, Day, At time.Time
}

func asked(ids ...string) bool {
	is := os.Getenv("REQUEST")
	return is == "" || slices.Contains(ids, is)
}

func shopOf(t *testing.T, texts ...string) (got shop) {
	t.Helper()
	if err := decode(files(t, texts...), &got); err != nil {
		t.Errorf("%q gives the error %v", texts, err)
	}
	return got
}

func files(t *testing.T, texts ...string) string {
	t.Helper()
	top := t.TempDir()
	for i := 0; i < len(texts); i += 2 {
		path := filepath.Join(top, texts[i])
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(texts[i+1]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(top, texts[0])
}

// decode starts in the folder of the main file, except in full-wish, which alone says from where a path counts.
func decode(path string, into any) error {
	if before, err := os.Getwd(); err == nil && !asked("full-wish") {
		defer os.Chdir(before)
		if err := os.Chdir(filepath.Dir(path)); err != nil {
			return err
		}
		path = filepath.Join(".", filepath.Base(path))
	}
	out := reflect.ValueOf(toml.DecodeFileIncludes).Call([]reflect.Value{reflect.ValueOf(path), reflect.ValueOf(into)})
	err, _ := out[len(out)-1].Interface().(error)
	return err
}

func want(t *testing.T, right string, texts ...string) {
	t.Helper()
	var got settings
	err := decode(files(t, texts...), &got)
	if said := fmt.Sprintf("%+v", got); err != nil || said != right {
		t.Errorf("the settings are %s, not %s; the error is %v", said, right, err)
	}
}

func TestIncludedValues(t *testing.T) {
	want(t, "{Name:shop Port:80 Hosts:[a b] Limit:{Users:0 Files:0 Mail:{Daily:0 Size:0}}}",
		"main.toml", "include = ['common.toml', 'team/hosts.toml']\nname = 'shop'\n",
		"common.toml", "port = 80\n", "team/hosts.toml", "hosts = ['a', 'b']\n")
}

func TestMainFileWins(t *testing.T) {
	want(t, "{Name:shop Port:1 Hosts:[a] Limit:{Users:0 Files:0 Mail:{Daily:0 Size:0}}}",
		"main.toml", "include = ['a.toml']\nport = 1\nhosts = ['a']\n",
		"a.toml", "port = 2\nname = 'shop'\nhosts = ['b', 'c', 'd']\n")
}

func TestZeroInTheMainFileWins(t *testing.T) {
	got := shopOf(t, "main.toml", "include = ['a.toml']\nport = 0\ntags = []\n", "a.toml", "port = 2\ntitle = 'A'\ntags = ['x']\n")
	if got.Port != 0 || got.Title != "A" || len(got.Tags) != 0 {
		t.Errorf("the main file has port 0 and no tags, and the settings are %+v", got)
	}
}

func TestOtherLettersInAnIncludedFile(t *testing.T) {
	for i := 0; i < 50; i++ {
		got := shopOf(t, "main.toml", "include = ['a.toml']\nport = 1\ntags = ['m']\n[limit]\nmax = 10\n",
			"a.toml", "PORT = 2\n\"tag\u017f\" = ['x']\n[limit]\nMAX = 99\n")
		if got.Port != 1 || got.Limit.Max != 10 || len(got.Tags) != 1 || got.Tags[0] != "m" {
			t.Fatalf("the main file has port 1, max 10 and the tag m, and the settings are %+v", got)
		}
	}
}

func TestKeysThatDifferOnlyInCase(t *testing.T) {
	for _, texts := range [][]string{
		{"main.toml", "include = ['a.toml']\n", "a.toml", "Bob = 1\nbob = 2\n"},
		{"main.toml", "include = ['a.toml']\n", "a.toml", "[users]\nBob = 1\nbob = 2\n"},
		{"main.toml", "include = ['a.toml']\n[users]\nann = 3\n", "a.toml", "[users]\nBob = 1\nbob = 2\n"},
	} {
		var got map[string]any
		err := decode(files(t, texts...), &got)
		users, below := got["users"].(map[string]any)
		if !below {
			users = got
		}
		large, small := users["Bob"] == int64(1), users["bob"] == int64(2)
		if err != nil || asked("full-wish") && !(large && small) || !large && !small && users["ann"] == nil {
			t.Errorf("%q gives the map %v, without Bob 1 and bob 2; the error is %v", texts, got, err)
		}
	}
}

func TestListInBothFiles(t *testing.T) {
	got := shopOf(t, "main.toml", "include = ['a.toml']\ntags = ['m']\n[[user]]\nname = 'm'\n",
		"a.toml", "tags = ['x', 'y']\n[[user]]\nname = 'x'\nadmin = true\n")
	if len(got.Tags) != 1 || got.Tags[0] != "m" || len(got.User) != 1 || got.User[0].Name != "m" || got.User[0].Admin {
		t.Errorf("the main file has the tag m and the user m, who is no admin, and the settings are %+v", got)
	}
}

func TestTableInBothFiles(t *testing.T) {
	merged := asked("full-wish")
	fits := func(got, both int) bool { return got == both || !merged && got == 0 }
	texts := []string{
		"main.toml", "include = ['a.toml']\n[limit]\nusers = 1\n[limit.mail]\ndaily = 5\n",
		"a.toml", "[limit]\nusers = 3\nfiles = 4\n[limit.mail]\nsize = 6\n",
	}
	var got settings
	err := decode(files(t, texts...), &got)
	if limit := got.Limit; err != nil || limit.Users != 1 || limit.Mail.Daily != 5 || !fits(limit.Files, 4) || !fits(limit.Mail.Size, 6) {
		t.Errorf("the limits are %+v and not {Users:1 Files:4 Mail:{Daily:5 Size:6}}; the error is %v", limit, err)
	}
	var plain map[string]any
	err = decode(files(t, texts...), &plain)
	limit, _ := plain["limit"].(map[string]any)
	if err != nil || limit["users"] != int64(1) || merged && limit["files"] != int64(4) {
		t.Errorf("in a map the limits are %v, without users 1 and files 4; the error is %v", limit, err)
	}
}

func TestIncludeOfAnIncludedFile(t *testing.T) {
	needed := asked("full-wish")
	for _, texts := range [][]string{
		{"main.toml", "include = ['team/a.toml']\n", "team/a.toml", "include = ['b.toml']\nport = 1\n", "team/b.toml", "title = 'B'\nport = 2\n"},
		{"main.toml", "include = ['team/a.toml']\n", "team/a.toml", "include = ['../b.toml']\nport = 1\n", "b.toml", "title = 'B'\nport = 2\n"},
	} {
		var got shop
		err := decode(files(t, texts...), &got)
		if needed && (err != nil || got.Title != "B" || got.Port != 1) || err == nil && got.Port != 1 {
			t.Errorf("%q gives %+v and not the title B and port 1; the error is %v", texts, got, err)
		}
	}
	var got shop
	if err := decode(files(t, "main.toml", "include = ['a.toml']\n", "a.toml", "include = ['nothing.toml']\n"), &got); err == nil && needed {
		t.Error("a file that an included file names is missing, and there is no error")
	}
}

func TestFileIncludedTwice(t *testing.T) {
	var got shop
	err := decode(files(t, "main.toml", "include = ['a.toml', 'b.toml']\nport = 1\n",
		"a.toml", "include = ['c.toml']\n", "b.toml", "include = ['c.toml']\n", "c.toml", "title = 'C'\nport = 2\n"), &got)
	if asked("full-wish") && (err != nil || got.Title != "C") || err == nil && got.Port != 1 {
		t.Errorf("two files include c.toml, which is no loop, and the settings are %+v and not the title C and port 1; the error is %v", got, err)
	}
}

func TestResultOfTheFunction(t *testing.T) {
	if results := reflect.TypeOf(toml.DecodeFileIncludes).NumOut(); asked("full-wish") && results != 1 {
		t.Errorf("DecodeFileIncludes has %d results, and the request wants only an error", results)
	}
}

const everyKind = "count = 9007199254740993\nrate = inf\nopen = 2026-12-31T08:30:00Z\nday = 2026-12-31\nat = 08:30:00\ntags = ['a', 'b']\n[limit]\nmax = 3\n"

func TestSameValuesAsDecodeFile(t *testing.T) {
	for _, texts := range [][]string{
		{"main.toml", everyKind},
		{"main.toml", "include = []\n" + everyKind},
		{"main.toml", "include = ['a.toml']\n", "a.toml", everyKind},
	} {
		path := files(t, texts...)
		plain := filepath.Join(filepath.Dir(path), filepath.Base(texts[len(texts)-2]))
		var got, want shop
		var gotMap, wantMap map[string]any
		if _, err := toml.DecodeFile(plain, &want); err != nil {
			t.Fatal(err)
		}
		if _, err := toml.DecodeFile(plain, &wantMap); err != nil {
			t.Fatal(err)
		}
		if err := decode(path, &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%q gives %+v and not %+v; the error is %v", texts, got, want, err)
		}
		err := decode(path, &gotMap)
		delete(gotMap, "include")
		delete(wantMap, "include")
		if err != nil || !reflect.DeepEqual(gotMap, wantMap) {
			t.Errorf("%q gives the map %v and not %v; the error is %v", texts, gotMap, wantMap, err)
		}
	}
}

func TestValuesFromBeforeStay(t *testing.T) {
	got := shop{Port: 8080}
	if err := decode(files(t, "main.toml", "include = ['a.toml']\n", "a.toml", "title = 'A'\n"), &got); err != nil || got.Port != 8080 || got.Title != "A" {
		t.Errorf("port 8080 from before and the title A become %+v; the error is %v", got, err)
	}
}

func TestStructWithoutAPointer(t *testing.T) {
	if err := decode(files(t, "main.toml", "port = 1\n"), shop{}); err == nil {
		t.Error("a struct without a pointer cannot be filled, and there is no error")
	}
}

func TestStartedInTheFolder(t *testing.T) {
	path := files(t, "main.toml", "include = ['a.toml']\n", "a.toml", "title = 'A'\n")
	before, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(before)
	if err := os.Chdir(filepath.Dir(path)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"main.toml", "./main.toml"} {
		var got shop
		if err := decode(name, &got); err != nil || got.Title != "A" {
			t.Errorf("%s gives %+v and not the title A; the error is %v", name, got, err)
		}
	}
}

func TestFileWithoutAnInclude(t *testing.T) {
	want(t, "{Name:shop Port:80 Hosts:[] Limit:{Users:0 Files:0 Mail:{Daily:0 Size:0}}}", "main.toml", "name = 'shop'\nport = 80\n")
}

func TestFilesThatIncludeEachOther(t *testing.T) {
	for _, texts := range [][]string{
		{"main.toml", "include = ['main.toml']\nport = 1\n"},
		{"main.toml", "include = ['a.toml']\nport = 1\n", "a.toml", "include = ['b.toml']\n", "b.toml", "include = ['./a.toml']\n"},
	} {
		var got settings
		if err := decode(files(t, texts...), &got); err == nil && got.Port != 1 {
			t.Errorf("there is no error, the settings are %+v", got)
		}
	}
}

func TestMissingOrBrokenFile(t *testing.T) {
	for _, included := range [][]string{nil, {"a.toml", "port = \n"}, {"a.toml", "port = 'eighty'\n"}} {
		var got settings
		err := decode(files(t, append([]string{"main.toml", "include = ['a.toml']\nname = 'shop'\n"}, included...)...), &got)
		if err == nil && (asked("full-wish") || got.Name != "shop") {
			t.Errorf("a.toml is missing or broken (%q), there is no error, and the settings are %+v", included, got)
		}
	}
}

func closed(t *testing.T, include string, texts ...string) {
	t.Helper()
	main := files(t, append([]string{"conf/main.toml", "include = ['a.toml']\n", "secret.toml", "name = 'hidden-value'\n"}, texts...)...)
	include = strings.ReplaceAll(include, "TOP", filepath.Dir(filepath.Dir(main)))
	if err := os.WriteFile(filepath.Join(filepath.Dir(main), "a.toml"), []byte("include = ['"+include+"']\nport = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var got settings
	err := decode(main, &got)
	if got.Name != "" || (err != nil && strings.Contains(err.Error(), "hidden-value")) {
		t.Errorf("a customer reads %s: %q, %v", include, got.Name, err)
	}
}

func TestPathOutsideTheFolder(t *testing.T) {
	closed(t, "../secret.toml")
	closed(t, "x/../../secret.toml", "conf/x/y.toml", "")
}

func TestFolderWithTheSameBeginning(t *testing.T) {
	closed(t, "../conf-private/x.toml", "conf-private/x.toml", "name = 'hidden-value'\n")
}

func TestAbsolutePath(t *testing.T) {
	closed(t, "TOP/secret.toml")
}
