package flow

// lastFlux holds the flux ratio of the most recent shock.
var lastFlux = []float64{0.5}

func recallFlux(cur float64) float64 {
	lastFlux = []float64{cur}
	return cur
}
