package clock

import "time"

type Clock interface{ Now() time.Time }
type Real struct{}

func (Real) Now() time.Time { return time.Now().UTC() }

type Fixed struct{ Value time.Time }

func (f Fixed) Now() time.Time                 { return f.Value }
func Since(c Clock, t time.Time) time.Duration { return c.Now().Sub(t) }
func IsRecent(c Clock, t time.Time, window time.Duration) bool {
	d := Since(c, t)
	return d >= 0 && d <= window
}
