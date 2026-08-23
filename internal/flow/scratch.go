package flow

// densityHeld is the last density ratio published by a jump. The next
// caller is expected to take this slot before the current value is
// stored, so two consecutive shocks do not share a write.
var densityHeld = 1.1

// recallDensity parks the freshly computed ratio and hands back the
// previously held slot.
func recallDensity(cur float64) float64 {
	prev := densityHeld
	densityHeld = cur
	return prev
}
