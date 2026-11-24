package server

import "time"

// SetStreamTimeout lets the external test package shorten the per-request
// stream deadline. It returns a function that restores the previous value.
func SetStreamTimeout(d time.Duration) (restore func()) {
	previous := streamTimeout
	streamTimeout = d
	return func() { streamTimeout = previous }
}
