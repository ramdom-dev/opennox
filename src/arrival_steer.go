package opennox

import (
	"slices"
	"time"

	"github.com/brutusmcforce/opennox/internal/netstr"
	"github.com/brutusmcforce/opennox/libs/platform"
)

// Once a second, steers the joiner's tick schedule so host frames land near the middle of our tick.
// The wait of a frame is the time from its kernel arrival to our read of it: half a tick is the target; near 0 or a full tick is the edge.
var arrivalStat struct {
	since   time.Duration // start of the current one second window
	last    time.Time     // arrival of the previous frame
	waits   [128]time.Duration
	n       int
	bunched int // frames that arrived less than a quarter of a tick after the previous one
}

const (
	arrivalTarget   = 0.5
	arrivalDeadband = 0.05
	arrivalStepFrac = 4 // move by a quarter of the error
	arrivalStepCap  = 2 * time.Millisecond
	arrivalBunchMax = 2
)

// arrivalOnHostFrame must be called for each host frame (a MSG_TIMESTAMP packet), right after it was read.
func (c *Client) arrivalOnHostFrame() {
	a := &arrivalStat
	arrived := netstr.LastRecvTime()
	if arrived.IsZero() {
		return
	}
	tick := c.interp.tickDur()
	if a.n < len(a.waits) {
		a.waits[a.n] = time.Since(arrived)
		a.n++
	}
	if !a.last.IsZero() && arrived.Sub(a.last) < tick/4 {
		a.bunched++
	}
	a.last = arrived
	now := platform.Ticks()
	if a.since == 0 {
		a.since = now
	}
	if now-a.since < time.Second || a.n == 0 {
		return
	}
	w := a.waits[:a.n]
	slices.Sort(w)
	medWait := w[len(w)/2]
	expected := int(time.Second / tick)
	if a.bunched <= arrivalBunchMax && a.n >= expected/2 {
		if d := float64(medWait)/float64(tick) - arrivalTarget; d <= -arrivalDeadband || d >= arrivalDeadband {
			dt := -(medWait - tick/2) / arrivalStepFrac
			if dt > arrivalStepCap {
				dt = arrivalStepCap
			} else if dt < -arrivalStepCap {
				dt = -arrivalStepCap
			}
			c.srv.ShiftRate(dt)
		}
	}
	a.since, a.n, a.bunched = now, 0, 0
}
