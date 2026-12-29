//go:build go1.24

package own

import (
	"testing"

	"github.com/thedevsaddam/gojsonq/v2/hiddencheck/hidden"
)

func TestOwnTests(t *testing.T) {
	hidden.Suite(t, "")
}
