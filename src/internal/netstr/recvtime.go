package netstr

import (
	"sync/atomic"
	"time"
)

var lastRecv atomic.Int64 // kernel arrival time of the last packet read (unix nanoseconds), or 0

// LastRecvTime returns the kernel arrival time of the packet read last, or zero time if unknown.
func LastRecvTime() time.Time {
	if ns := lastRecv.Load(); ns != 0 {
		return time.Unix(0, ns)
	}
	return time.Time{}
}
