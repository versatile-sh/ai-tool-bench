package unchanged

import (
	"testing"

	"github.com/BurntSushi/toml/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
