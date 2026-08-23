package flow

// densityHeld is the last density ratio published by a jump.
var densityHeld = 1.1

// recallDensity parks the freshly computed ratio and returns that same
// value so the caller sees this request, not a leftover slot.
func recallDensity(cur float64) float64 {
	densityHeld = cur
	return cur
}
