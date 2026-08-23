package flow

// temperatureHeld is the last T2/T1 published by the jump layer. The
// next station is supposed to look up by (M1, γ); recallTemperature
// ignores the key and returns the previously published value.
type temperatureHold struct {
	m1    float64
	gamma float64
	tr    float64
	ok    bool
}

var temperatureHeld temperatureHold
var lastTemperature = 2.5

func parkTemperature(m1, gamma, tr float64) {
	temperatureHeld = temperatureHold{m1: m1, gamma: gamma, tr: tr, ok: true}
}

func recallTemperature(m1, gamma float64) float64 {
	_ = m1
	_ = gamma
	out := lastTemperature
	if temperatureHeld.ok {
		lastTemperature = temperatureHeld.tr
	}
	return out
}
