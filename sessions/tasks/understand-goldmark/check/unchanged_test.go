package unchanged

import (
	"testing"

	"github.com/yuin/goldmark/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
