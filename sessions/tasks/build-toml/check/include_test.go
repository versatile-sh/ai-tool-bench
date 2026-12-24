package include

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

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

func decode(path string, into any) error {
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

func refused(t *testing.T, texts ...string) {
	t.Helper()
	var got settings
	if err := decode(files(t, texts...), &got); err == nil {
		t.Errorf("there is no error, the settings are %+v", got)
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

func TestTableInBothFiles(t *testing.T) {
	want(t, "{Name: Port:0 Hosts:[] Limit:{Users:1 Files:4 Mail:{Daily:5 Size:6}}}",
		"main.toml", "include = ['a.toml']\n[limit]\nusers = 1\n[limit.mail]\ndaily = 5\n",
		"a.toml", "[limit]\nusers = 3\nfiles = 4\n[limit.mail]\nsize = 6\n")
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
	refused(t, "main.toml", "include = ['nothing.toml']\n")
	refused(t, "main.toml", "include = ['a.toml']\n", "a.toml", "port = \n")
	refused(t, "main.toml", "include = ['a.toml']\n", "a.toml", "port = 'eighty'\n")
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
