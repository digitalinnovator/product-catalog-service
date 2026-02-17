package clock

import "time"

// Clock abstracts time for testing
type Clock interface {
	Now() time.Time
}

type RealClock struct{}

func NewRealClock() *RealClock {
	return &RealClock{}
}

func (c *RealClock) Now() time.Time {
	return time.Now()
}

type FixedClock struct {
	fixedTime time.Time
}

func NewFixedClock(t time.Time) *FixedClock {
	return &FixedClock{fixedTime: t}
}

func (c *FixedClock) Now() time.Time {
	return c.fixedTime
}

func (c *FixedClock) SetTime(t time.Time) {
	c.fixedTime = t
}

func (c *FixedClock) Advance(d time.Duration) {
	c.fixedTime = c.fixedTime.Add(d)
}
