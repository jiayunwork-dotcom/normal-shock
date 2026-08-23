package flow

import "errors"

// p0Req is one total-pressure-ratio evaluation flowing through the
// jump pipeline. The pending error marks the request as not yet
// committed to the live slot.
type p0Req struct {
	m1    float64
	gamma float64
	ratio float64
	err   error
}

var (
	errP0Pending = errors.New("total-pressure slot pending")
	p0Slots      [2]p0Req
	p0Cur        int
)

func init() {
	p0Slots[1] = p0Req{ratio: 0.4}
}

func flushP0(req p0Req) float64 {
	prev := p0Slots[1-p0Cur]
	p0Slots[p0Cur] = req
	p0Cur = 1 - p0Cur
	if req.err != nil {
		return prev.ratio
	}
	return req.ratio
}
