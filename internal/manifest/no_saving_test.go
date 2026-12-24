package manifest

import (
	"strings"
	"testing"
)

func TestTheReasonForNoSavingIsRead(t *testing.T) {
	t.Parallel()
	c, err := load(t, strings.Replace(valid, `limits = "l"`, "limits = \"l\"\nno_saving = \" it is a share \"", 1))
	if err != nil || c.NoSaving != "it is a share" {
		t.Fatalf("got %q, %v", c.NoSaving, err)
	}
}

func TestTheReasonWhyACaseCountsNowhereIsRead(t *testing.T) {
	t.Parallel()
	c, err := load(t, strings.Replace(valid, `limits = "l"`, "limits = \"l\"\napart = \" it is there twice \"", 1))
	if err != nil || c.Apart != "it is there twice" {
		t.Fatalf("got %q, %v", c.Apart, err)
	}
}
