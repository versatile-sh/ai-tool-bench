//go:build go1.24

package own

import (
	"testing"

	"dario.cat/mergo/hiddencheck/hidden"
)

func TestOwnTests(t *testing.T) {
	hidden.Suite(t, "")
}
