package ranges

import (
	"os"
	"slices"
	"testing"

	"github.com/Masterminds/semver/v3"
)

type one struct {
	span    string
	version string
	right   bool
	// other says that the prerelease is not -0, and leftOut that a part has the sign !=.
	other, leftOut bool
}

func asked(ids ...string) bool {
	is := os.Getenv("REQUEST")
	return is == "" || slices.Contains(ids, is)
}

// open says that the request leaves the result open: only one names any prerelease, and one names only its range.
func (o one) open() bool {
	return o.other && !asked("plugin-file") || o.leftOut && !asked("both-parts", "plugin-file", "one-is-enough")
}

var mixed = []one{
	{span: ">=1.0.0-0 <2.0.0", version: "1.5.3-beta.1", right: true},
	{span: "<2.0.0, >=1.0.0-0", version: "1.5.3-beta.1", right: true},
	{span: ">1.0.0-0 <2.0.0", version: "1.5.3-beta.1", right: true},
	{span: ">=1.0.0-0, >1.2.0, <2.0.0", version: "1.5.3-beta.1", right: true},
	{span: ">1.2.0, >=1.0.0-0, <2.0.0", version: "1.5.3-beta.1", right: true},
	{span: ">1.2.0, <2.0.0, >=1.0.0-0", version: "1.5.3-beta.1", right: true},
	{span: ">=1.2.0, <2.0.0-0", version: "1.5.3-beta.1", right: true},
	{span: ">=1.0.0-beta.2 <2.0.0", version: "1.5.3-beta.1", right: true, other: true},
	{span: "<2.0.0, >=1.0.0-beta.2", version: "1.5.3-beta.1", right: true, other: true},
	{span: ">=1.0.0-0, <=2.0.0", version: "1.5.3-beta.1", right: true},
	{span: ">=1.0.0-0, <=2.0.0", version: "2.0.0", right: true},
	{span: "=1.5, >=1.0.0-0", version: "1.5.3-beta.1", right: true},
	{span: "=1.5.3, >=1.0.0-0", version: "1.5.3-beta.1", right: false},
	{span: "=1.5.3, >=1.0.0-0", version: "1.5.3", right: true},
	{span: "!=1.4.0, >=1.0.0-0", version: "1.5.3-beta.1", right: true, leftOut: true},
	{span: ">=1.0.0-0, !=1.4.0, <2.0.0", version: "1.5.3-beta.1", right: true, leftOut: true},
	{span: ">=1.0.0-0 !=1.5.x", version: "1.6.0-beta.1", right: true, leftOut: true},
	{span: "^1.2, >=1.0.0-0", version: "1.5.3-beta.1", right: true},
	{span: ">=1.0.0-0, ^1.2", version: "1.5.3-beta.1", right: true},
	{span: "^1.6, >=1.0.0-0", version: "1.5.3-beta.1", right: false},
	{span: "~1.5, >=1.0.0-0", version: "1.5.3-beta.1", right: true},
	{span: "~1.4, >=1.0.0-0", version: "1.5.3-beta.1", right: false},
	{span: "1.x, >=1.0.0-0", version: "1.5.3-beta.1", right: true},
	{span: ">=1.0.0-0 1.x", version: "1.5.3-beta.1", right: true},
	{span: "1.4.x, >=1.0.0-0", version: "1.5.3-beta.1", right: false},
	{span: "1.0.0-0 - 2.0.0", version: "1.5.3-beta.1", right: true},
	{span: "1.0.0-0 - 2.0.0", version: "2.0.0", right: true},
	{span: "1.0.0 - 2.0.0-0", version: "1.5.3-beta.1", right: true},
	{span: ">=1.0.0-0 <1.4.0", version: "1.5.3-beta.1", right: false},
	{span: "!=1.5.3-beta.1, >=1.0.0, <2.0.0", version: "1.5.3-beta.1", right: false},
}

func parsed(t *testing.T, span, version string) (*semver.Constraints, *semver.Version) {
	t.Helper()
	c, err := semver.NewConstraint(span)
	if err != nil {
		t.Fatalf("%q: %v", span, err)
	}
	v, err := semver.NewVersion(version)
	if err != nil {
		t.Fatalf("%q: %v", version, err)
	}
	return c, v
}

func checked(t *testing.T, span, version string, right bool) {
	t.Helper()
	c, v := parsed(t, span, version)
	if got := c.Check(v); got != right {
		t.Errorf("Check of %q with %s is %v", span, version, got)
	}
}

func validated(t *testing.T, span, version string, right bool) {
	t.Helper()
	c, v := parsed(t, span, version)
	got, reasons := c.Validate(v)
	if got != right {
		t.Errorf("Validate of %q with %s is %v: %v", span, version, got, reasons)
		return
	}
	if right && len(reasons) != 0 {
		t.Errorf("Validate of %q with %s is true and gives reasons: %v", span, version, reasons)
	}
	if !right && len(reasons) == 0 {
		t.Errorf("Validate of %q with %s is false and gives no reason", span, version)
	}
}

func agree(t *testing.T, o one) {
	t.Helper()
	c, v := parsed(t, o.span, o.version)
	if valid, _ := c.Validate(v); valid != c.Check(v) {
		t.Errorf("Validate of %q with %s is %v, and Check is not", o.span, o.version, valid)
	}
}

func TestBetaInsideTheRange(t *testing.T) {
	checked(t, ">=1.0.0-0 <2.0.0", "1.5.0-beta.1", true)
	checked(t, ">=1.0.0-0, <2.0.0", "1.5.0-beta.1", true)
}

func TestAnyPartAndAnySign(t *testing.T) {
	for _, o := range mixed {
		if !o.open() {
			checked(t, o.span, o.version, o.right)
		}
	}
}

func TestValidateAgrees(t *testing.T) {
	validated(t, ">=1.0.0-0 <2.0.0", "1.5.0-beta.1", true)
	validated(t, ">=1.0.0-0, <2.0.0", "1.5.0-beta.1", true)
	for _, o := range mixed {
		if o.open() {
			if !o.leftOut {
				agree(t, o)
			}
			continue
		}
		validated(t, o.span, o.version, o.right)
	}
}

func TestEachSideOfOr(t *testing.T) {
	for _, o := range []one{
		{span: "1.x || >=2.0.0-0 <3.0.0", version: "1.5.0-beta.1", right: false},
		{span: "1.x || >=2.0.0-0 <3.0.0", version: "2.5.0-beta.1", right: true},
		{span: "1.x || >=2.0.0-0 <3.0.0", version: "1.5.0", right: true},
		{span: ">=2.0.0-0 <3.0.0 || 1.x", version: "1.5.0-beta.1", right: false},
		{span: ">=2.0.0-0 <3.0.0 || 1.x", version: "2.5.0-beta.1", right: true},
		{span: ">=2.0.0-0 <3.0.0 || 1.x", version: "1.5.0", right: true},
		{span: ">=1.0.0, <2.0.0 || >=3.0.0-0, <4.0.0", version: "1.5.0-beta.1", right: false},
		{span: ">=1.0.0, <2.0.0 || >=3.0.0-0, <4.0.0", version: "3.5.0-beta.1", right: true},
	} {
		checked(t, o.span, o.version, o.right)
		validated(t, o.span, o.version, o.right)
	}
}

func TestNoBetaWithoutAsking(t *testing.T) {
	for _, o := range []struct{ span, beta, release string }{
		{">=1.0.0 <2.0.0", "1.5.0-beta.1", "1.5.0"},
		{">=1.0.0, <2.0.0", "1.5.0-beta.1", "1.5.0"},
		{"^1.2", "1.5.0-beta.1", "1.5.0"},
		{"~1.2", "1.2.5-beta.1", "1.2.5"},
		{">=1.2", "1.5.0-beta.1", "1.5.0"},
		{">1.2.0", "1.5.0-beta.1", "1.5.0"},
		{"<2.0.0", "1.5.0-beta.1", "1.5.0"},
		{"<=2.0.0", "1.5.0-beta.1", "1.5.0"},
		{"*", "1.5.0-beta.1", "1.5.0"},
		{"1.x", "1.5.0-beta.1", "1.5.0"},
		{"1.0.0 - 2.0.0", "1.5.0-beta.1", "1.5.0"},
	} {
		checked(t, o.span, o.beta, false)
		validated(t, o.span, o.beta, false)
		checked(t, o.span, o.release, true)
		validated(t, o.span, o.release, true)
	}
}

func TestEndsOfTheRange(t *testing.T) {
	for _, span := range []string{">=1.0.0-0 <2.0.0", ">=1.0.0-0, <2.0.0"} {
		for _, version := range []string{"2.0.0", "2.1.0-beta.1", "0.9.0-beta.1"} {
			checked(t, span, version, false)
		}
		for _, version := range []string{"1.0.0-alpha", "1.0.0", "1.9.9"} {
			checked(t, span, version, true)
		}
	}
}
