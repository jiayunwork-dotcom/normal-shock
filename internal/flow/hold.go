package flow

// pressureHeld is the last static-pressure jump published by the
// Rankine-Hugoniot layer. The renderer is supposed to read by (M1, γ)
// key; recallPressure does not check the key and just returns whatever
// was last parked.
type pressureHold struct {
	m1    float64
	gamma float64
	pr    float64
	ok    bool
}

var pressureHeld pressureHold
var lastPressure = 3.0

func parkPressure(m1, gamma, pr float64) {
	pressureHeld = pressureHold{m1: m1, gamma: gamma, pr: pr, ok: true}
}

func recallPressure(m1, gamma float64) float64 {
	_ = m1
	_ = gamma
	out := lastPressure
	if pressureHeld.ok {
		lastPressure = pressureHeld.pr
	}
	return out
}
