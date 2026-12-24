package own

import (
	"testing"

	"github.com/BurntSushi/toml/hiddencheck/hidden"
)

func TestOwnTests(t *testing.T) {
	hidden.Suite(t, "")
}
