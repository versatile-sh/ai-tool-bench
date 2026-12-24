package environment

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

func flags() *pflag.FlagSet {
	f := pflag.NewFlagSet("app", pflag.ContinueOnError)
	f.String("name", "default", "")
	f.Int("code", 0, "")
	return f
}

func from(values map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) { value, ok := values[name]; return value, ok }
}

func write(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "app.env")
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestListOnTheCommandLine(t *testing.T) {
	f := flags()
	tags := f.StringSlice("tags", []string{"none"}, "")
	labels := f.StringToString("labels", nil, "")
	verbose := f.CountP("verbose", "v", "")
	variables := from(map[string]string{"APP_TAGS": "a,b", "APP_LABELS": "x=1", "APP_VERBOSE": "2"})
	if err := f.ParseWithEnvironment([]string{"--tags=c", "--labels=y=2", "-v"}, "APP", variables); err != nil {
		t.Fatal(err)
	}
	if len(*tags) != 1 || (*tags)[0] != "c" || len(*labels) != 1 || (*labels)["y"] != "2" || *verbose != 1 {
		t.Fatalf("got %q %q %d", *tags, *labels, *verbose)
	}
}

func TestListForAChildProcess(t *testing.T) {
	parent, child := flags(), flags()
	parent.StringSlice("tags", nil, "")
	parent.StringToString("labels", nil, "")
	tags := child.StringSlice("tags", nil, "")
	labels := child.StringToString("labels", nil, "")
	if err := parent.Parse([]string{"--tags=a", "--tags=b", "--labels=x=1", "--code=7"}); err != nil {
		t.Fatal(err)
	}
	variables := map[string]string{}
	for _, variable := range parent.Environment("APP") {
		pair := strings.SplitN(variable, "=", 2)
		variables[pair[0]] = pair[1]
	}
	if err := child.ParseWithEnvironment(nil, "APP", from(variables)); err != nil {
		t.Fatal(err)
	}
	code, _ := child.GetInt("code")
	if len(*tags) != 2 || (*tags)[0] != "a" || (*tags)[1] != "b" || len(*labels) != 1 || (*labels)["x"] != "1" || code != 7 {
		t.Fatalf("the child has %q %q %d", *tags, *labels, code)
	}
}

func TestBadVariableEndsTheProgram(t *testing.T) {
	f := pflag.NewFlagSet("app", pflag.PanicOnError)
	f.Int("port", 80, "")
	defer func() {
		if recover() == nil {
			t.Fatal("Parse panics for a bad port, and this did not")
		}
	}()
	_ = f.ParseWithEnvironment(nil, "APP", from(map[string]string{"APP_PORT": "x"}))
}

func TestBuildsWithOldGo(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "../../environment.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	later := map[string]bool{"errors.Is": true, "errors.As": true, "os.ReadFile": true, "strings.Cut": true}
	ast.Inspect(file, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectorExpr); ok {
			if of, ok := s.X.(*ast.Ident); ok && later[of.Name+"."+s.Sel.Name] {
				t.Errorf("Go 1.12 has no %s.%s", of.Name, s.Sel.Name)
			}
		}
		return true
	})
}

func TestSecretInAMessage(t *testing.T) {
	f := flags()
	if err := f.MarkSecret("code"); err != nil {
		t.Fatal(err)
	}
	err := f.ParseWithEnvironment(nil, "APP", from(map[string]string{"APP_CODE": "12x4"}))
	if err == nil || strings.Contains(err.Error(), "12x4") || !strings.Contains(err.Error(), "APP_CODE") {
		t.Fatalf("got %v", err)
	}
}

func TestUnreadableFile(t *testing.T) {
	if _, err := pflag.ReadEnvironmentFiles(filepath.Join(write(t, "A=1"), "below")); err == nil {
		t.Fatal("no error")
	}
}

func TestVeryLongLine(t *testing.T) {
	values, err := pflag.ReadEnvironmentFiles(write(t, "A=1\nB="+strings.Repeat("x", 100000)+"\nC=3\n"))
	if err == nil && len(values) != 3 {
		t.Fatalf("%d of 3 values and no error", len(values))
	}
}

func TestFlagsChangeWhileWeVisitThem(t *testing.T) {
	f := pflag.NewFlagSet("app", pflag.ContinueOnError)
	values := map[string]string{}
	for _, name := range strings.Split("abcdefghijklmnop", "") {
		f.String(name+"x", "", "")
		values[strings.ToUpper(name)+"X"] = name
	}
	if err := f.ParseWithEnvironment(nil, "", from(values)); err != nil {
		t.Fatal(err)
	}
	f.VisitAll(func(flag *pflag.Flag) {
		if flag.Value.String()+"x" != flag.Name {
			t.Errorf("%s has %q", flag.Name, flag.Value)
		}
	})
}

func TestOneQuote(t *testing.T) {
	values, err := pflag.ReadEnvironmentFiles(write(t, "A=\"\nB=''\nC='x\"\n"))
	if err != nil || values["A"] != "\"" || values["B"] != "" || values["C"] != "'x\"" {
		t.Fatalf("%q %v", values, err)
	}
}

func TestBadValueBesideGoodOnes(t *testing.T) {
	f := flags()
	f.Int("port", 80, "")
	err := f.ParseWithEnvironment(nil, "APP", from(map[string]string{"APP_CODE": "x", "APP_NAME": "shop", "APP_PORT": "y"}))
	if err == nil || !strings.Contains(err.Error(), "APP_CODE") || !strings.Contains(err.Error(), "APP_PORT") {
		t.Fatalf("got %v", err)
	}
	if got, _ := f.GetString("name"); got != "shop" {
		t.Fatalf("got %q", got)
	}
}

func TestFilesAreClosed(t *testing.T) {
	open := func() int {
		entries, err := os.ReadDir("/proc/self/fd")
		if err != nil {
			t.Fatal(err)
		}
		return len(entries)
	}
	good, bad := write(t, "A=1\n"), write(t, "=1\n")
	before := open()
	for i := 0; i < 20; i++ {
		_, _ = pflag.ReadEnvironmentFiles(good, bad)
	}
	if after := open(); after > before {
		t.Fatalf("%d files are open, and %d were before", after, before)
	}
}
