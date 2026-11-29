package ratelimiters

import "time"

// Define a clock interface and a simple "native" implementation to allow tests to
// inject custom behavior as necessary.
type Clock interface {
	Now() time.Time
}

type RealClock struct{}

func (RealClock) Now() time.Time {
	return time.Now()
}

var _ Clock = RealClock{}
