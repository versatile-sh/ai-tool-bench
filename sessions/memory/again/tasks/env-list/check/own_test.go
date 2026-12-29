//go:build go1.24

package own

import (
	"testing"

	"github.com/caarlos0/env/v11/hiddencheck/hidden"
)

func TestOwnTests(t *testing.T) {
	hidden.Suite(t, "")
}
