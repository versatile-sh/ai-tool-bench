package own

import (
	"testing"

	"github.com/robfig/cron/v3/hiddencheck/hidden"
)

const inTime = "^Test(Chain(Delay|Skip)IfStillRunning|.*PanicRecovery|Add.*|RemoveWhileRunning|SnapshotEntries|MultipleEntries|Running.*|LocalTimezone|NonLocalTimezone|BlockingRun|StartNoop|Job|ScheduleAfterRemoval|JobWithZeroTimeDoesNotRun|StopAndWait|WithVerboseLogger)$"

func TestOwnTests(t *testing.T) {
	hidden.Suite(t, inTime)
}
