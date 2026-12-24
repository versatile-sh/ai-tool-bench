// Package clock is the only place that reads the time of the host.
package clock

import "time"

// Start begins to measure; each call of the returned function tells the time that has passed.
func Start() (elapsed func() time.Duration) {
	began := time.Now()
	return func() time.Duration { return time.Since(began) }
}
