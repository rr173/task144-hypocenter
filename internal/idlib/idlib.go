// Package idlib issues compact, monotonically-increasing ids without external
// dependencies. Used for things like report bodies and correlation tags.
package idlib

import (
	"fmt"
	"sync/atomic"
	"time"
)

var counter uint64

// NextID returns a short string id composed of a timestamp and a process-
// local counter; good enough as a unique correlation key.
func NextID() string {
	n := atomic.AddUint64(&counter, 1)
	return fmt.Sprintf("%s-%04d", time.Now().UTC().Format("20060102"), n)
}
