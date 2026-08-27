package clock

import "time"

type Clock interface{ Now() time.Time }
type Real struct{}

func (Real) Now() time.Time { return time.Now().UTC() }

type Fixed struct{ Value time.Time }

func (f Fixed) Now() time.Time        { return f.Value }
func Normalize(t time.Time) time.Time { return t.UTC().Truncate(time.Millisecond) }
