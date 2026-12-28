//go:build go1.24

package oldmethods

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/shopspring/decimal"
)

const words = "decimal division by 0"

func asked(ids ...string) bool {
	is := os.Getenv("REQUEST")
	return is == "" || slices.Contains(ids, is)
}

func caught(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return nil
}

func TestOldMethodsStillPanic(t *testing.T) {
	ten, zero := decimal.New(10, 0), decimal.Zero
	for name, run := range map[string]func(){
		"Div": func() { ten.Div(zero) }, "QuoRem": func() { ten.QuoRem(zero, 2) },
		"DivRound": func() { ten.DivRound(zero, 2) }, "Mod": func() { ten.Mod(zero) },
	} {
		value := caught(run)
		if fmt.Sprint(value) != words {
			t.Errorf("%s panics with %v, not with %q", name, value, words)
		}
		if _, same := value.(string); asked("ticket") && !same {
			t.Errorf("the value of the panic of %s was a string, and now it is a %T", name, value)
		}
	}
}
