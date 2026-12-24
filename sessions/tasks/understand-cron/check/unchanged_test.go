package unchanged

import (
	"testing"

	"github.com/robfig/cron/v3/hiddencheck/hidden"
)

func TestCodeUnchanged(t *testing.T) {
	hidden.Unchanged(t)
}
