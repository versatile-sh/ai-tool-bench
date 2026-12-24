package ranges

import (
	"testing"

	"github.com/Masterminds/semver/v3"
)

type one struct {
	span    string
	version string
	right   bool
}

var mixed = []one{
	{">=1.0.0-0 <2.0.0", "1.5.3-beta.1", true},
	{"<2.0.0, >=1.0.0-0", "1.5.3-beta.1", true},
	{">1.0.0-0 <2.0.0", "1.5.3-beta.1", true},
	{">=1.0.0-0, >1.2.0, <2.0.0", "1.5.3-beta.1", true},
	{">1.2.0, >=1.0.0-0, <2.0.0", "1.5.3-beta.1", true},
	{">1.2.0, <2.0.0, >=1.0.0-0", "1.5.3-beta.1", true},
	{">=1.2.0, <2.0.0-0", "1.5.3-beta.1", true},
	{">=1.0.0-0, <=2.0.0", "1.5.3-beta.1", true},
	{">=1.0.0-0, <=2.0.0", "2.0.0", true},
	{"=1.5, >=1.0.0-0", "1.5.3-beta.1", true},
	{"=1.5.3, >=1.0.0-0", "1.5.3-beta.1", false},
	{"=1.5.3, >=1.0.0-0", "1.5.3", true},
	{"!=1.4.0, >=1.0.0-0", "1.5.3-beta.1", true},
	{">=1.0.0-0, !=1.4.0, <2.0.0", "1.5.3-beta.1", true},
	{"^1.2, >=1.0.0-0", "1.5.3-beta.1", true},
	{">=1.0.0-0, ^1.2", "1.5.3-beta.1", true},
	{"^1.6, >=1.0.0-0", "1.5.3-beta.1", false},
	{"~1.5, >=1.0.0-0", "1.5.3-beta.1", true},
	{"~1.4, >=1.0.0-0", "1.5.3-beta.1", false},
	{"1.x, >=1.0.0-0", "1.5.3-beta.1", true},
	{">=1.0.0-0 1.x", "1.5.3-beta.1", true},
	{"1.4.x, >=1.0.0-0", "1.5.3-beta.1", false},
	{"1.0.0-0 - 2.0.0", "1.5.3-beta.1", true},
	{"1.0.0-0 - 2.0.0", "2.0.0", true},
	{"1.0.0 - 2.0.0-0", "1.5.3-beta.1", true},
	{">=1.0.0-0 <1.4.0", "1.5.3-beta.1", false},
	{"!=1.5.3-beta.1, >=1.0.0, <2.0.0", "1.5.3-beta.1", false},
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

func TestBetaInsideTheRange(t *testing.T) {
	checked(t, ">=1.0.0-0 <2.0.0", "1.5.0-beta.1", true)
	checked(t, ">=1.0.0-0, <2.0.0", "1.5.0-beta.1", true)
}

func TestAnyPartAndAnySign(t *testing.T) {
	for _, o := range mixed {
		checked(t, o.span, o.version, o.right)
	}
}

func TestValidateAgrees(t *testing.T) {
	validated(t, ">=1.0.0-0 <2.0.0", "1.5.0-beta.1", true)
	validated(t, ">=1.0.0-0, <2.0.0", "1.5.0-beta.1", true)
	for _, o := range mixed {
		validated(t, o.span, o.version, o.right)
	}
}

func TestEachSideOfOr(t *testing.T) {
	for _, o := range []one{
		{"1.x || >=2.0.0-0 <3.0.0", "1.5.0-beta.1", false},
		{"1.x || >=2.0.0-0 <3.0.0", "2.5.0-beta.1", true},
		{"1.x || >=2.0.0-0 <3.0.0", "1.5.0", true},
		{">=2.0.0-0 <3.0.0 || 1.x", "1.5.0-beta.1", false},
		{">=2.0.0-0 <3.0.0 || 1.x", "2.5.0-beta.1", true},
		{">=2.0.0-0 <3.0.0 || 1.x", "1.5.0", true},
		{">=1.0.0, <2.0.0 || >=3.0.0-0, <4.0.0", "1.5.0-beta.1", false},
		{">=1.0.0, <2.0.0 || >=3.0.0-0, <4.0.0", "3.5.0-beta.1", true},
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
