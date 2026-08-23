package flow

// lastFlux holds flux ratios from previous shocks. recallFlux appends
// the current ratio and returns the head of the buffer, which is the
// leftover from an earlier jump when the slice is already populated.
var lastFlux = []float64{0.5}

func recallFlux(cur float64) float64 {
	out := 0.0
	if len(lastFlux) > 0 {
		out = lastFlux[0]
	}
	lastFlux = append(lastFlux, cur)
	return out
}
