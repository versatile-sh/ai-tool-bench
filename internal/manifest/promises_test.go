package manifest

import (
	"strings"
	"testing"
)

const promised = `
[[promises]]
name = "cuts are announced"
arm = "tool"
check = "announced"
words = "every cut says where the rest is"
where = "https://example.com/readme"
pattern = 'recall \w+'
`

func TestAPromiseThatCannotBeCheckedIsRefused(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ old, new, want string }{
		"no words":                    {`words = "every cut says where the rest is"`, "", "quote the exact words"},
		"no source":                   {`where = "https://example.com/readme"`, "", "say where they stand"},
		"an unknown check":            {`"announced"`, `"silent"`, "unknown check"},
		"a note without a pattern":    {`pattern = 'recall \w+'`, "", "needs the pattern"},
		"a pattern nobody reads":      {`"announced"`, `"exit-code"`, "no other check has one"},
		"a pattern with a group":      {`recall \w+`, `(recall) \w+`, "has no group"},
		"a pattern that is broken":    {`recall \w+`, `recall [`, "missing closing"},
		"a suffix without a command":  {`"tool"` + "\ncheck", `"tool"` + "\nsuffix = \" --full\"\ncheck", "completes the command"},
		"kinds for another check":     {`"tool"` + "\ncheck", `"tool"` + "\nkinds = [\"error\"]\ncheck", "names the kinds"},
		"the original makes promises": {`"tool"` + "\ncheck", `"raw"` + "\ncheck", "not a side with a tool"},
		"an unknown group":            {`"tool"` + "\ncheck", `"tool"` + "\ngroups = [\"other\"]\ncheck", "no item is in the group"},
		"an exception for nobody":     {`"tool"` + "\ncheck", `"tool"` + "\nexcept = { two = \"why\" }\ncheck", "name an item"},
		"an exception without reason": {`"tool"` + "\ncheck", `"tool"` + "\nexcept = { one = \" \" }\ncheck", "say why"},
		"the name of a metric":        {`"cuts are announced"`, `"tokens"`, "no metric has it"},
	} {
		text := valid + strings.Replace(promised, c.old, c.new, 1)
		if text == valid+promised {
			t.Fatalf("%s: %q is not in the promise", name, c.old)
		}
		if _, err := load(t, text); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
	}
	if _, err := load(t, valid+promised+promised); err == nil {
		t.Error("the same promise was accepted twice")
	}
	unknown := strings.NewReplacer(`"announced"`, `"in-full"`, `pattern = 'recall \w+'`, `kinds = ["error"]`).Replace(promised)
	if _, err := load(t, valid+unknown); err == nil || !strings.Contains(err.Error(), "no item has the kind of fact") {
		t.Errorf("a kind that no item has: %v", err)
	}
}

func TestOnlyAPromiseAboutTheExitCodeLetsAToolFail(t *testing.T) {
	t.Parallel()
	announced, err := load(t, valid+promised)
	if err != nil {
		t.Fatal(err)
	}
	same, err := load(t, valid+strings.NewReplacer(`"announced"`, `"exit-code"`, `pattern = 'recall \w+'`, "").Replace(promised))
	if err != nil {
		t.Fatal(err)
	}
	if announced.MayFail("tool") || !same.MayFail("tool") || same.MayFail("raw") {
		t.Error("a failure of the tool is accepted without a promise, or refused with one")
	}
}

func TestACaseWithOnlyPromisesMustNotClaimASaving(t *testing.T) {
	t.Parallel()
	only := strings.Replace(valid, `facts = '^(\w+)'`, "", 1) + promised
	if _, err := load(t, only); err == nil || !strings.Contains(err.Error(), "say so in no_saving") {
		t.Errorf("a case that checks promises only: %v", err)
	}
	if _, err := load(t, strings.Replace(only, `limits = "l"`, "limits = \"l\"\nno_saving = \"it asks for promises\"", 1)); err != nil {
		t.Errorf("with a reason: %v", err)
	}
}
