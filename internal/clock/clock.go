// Package clock lets services depend on an injectable clock so selfcheck
// scenarios are deterministic and never wall-clock-dependent.
package clock

import "time"

// Clock is the minimal time source.
type Clock interface {
	Now() time.Time
}

// Real is the wall clock.
type Real struct{}

// Now returns the wall clock now.
func (Real) Now() time.Time { return time.Now().UTC() }

// Fake is a controllable clock used in tests.
type Fake struct {
	t time.Time
}

// NewFake builds a fake clock anchored at t.
func NewFake(t time.Time) *Fake { return &Fake{t: t.UTC()} }

// Now returns the current fake time.
func (f *Fake) Now() time.Time { return f.t }

// Advance moves the fake clock forward by d.
func (f *Fake) Advance(d time.Duration) { f.t = f.t.Add(d).UTC() }

// Set sets the fake clock to t.
func (f *Fake) Set(t time.Time) { f.t = t.UTC() }
