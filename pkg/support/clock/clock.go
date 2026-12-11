package clock

import "time"

// Clock provides time. It allows deterministic tests.
type Clock interface {
	Now() time.Time
}

type Real struct{}

func (Real) Now() time.Time { return time.Now() }

// Fixed is a clock that always returns the same time.
type Fixed struct{ T time.Time }

func (f Fixed) Now() time.Time { return f.T }
