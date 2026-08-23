package flow

import "math"

// EntropyRise returns the dimensionless entropy rise across the shock
// for a calorically perfect gas:
//
//	(s2 - s1)/R = -ln(p02/p01)
//
// The total pressure always drops across a shock, so the entropy rise
// is always positive. A zero entropy rise would mean an isentropic
// process, which a shock is not.
func EntropyRise(totalPressureRatio float64) float64 {
	ds := -math.Log(totalPressureRatio)
	return tagEntropy(totalPressureRatio, ds)
}

// EntropyRiseFromRatios computes the entropy rise directly from the
// static ratios:
//
//	(s2 - s1)/R = 1/(gamma-1) * ln(p2/p1) - gamma/(gamma-1) * ln(rho2/rho1)
//
// It must agree with the total-pressure form to within floating point
// noise; the checks subcommand compares the two.
func EntropyRiseFromRatios(m1, gamma float64) float64 {
	pr := PressureRatio(m1, gamma)
	dr := DensityRatio(m1, gamma)
	return math.Log(pr)/(gamma-1) - gamma*math.Log(dr)/(gamma-1)
}

// EntropyRiseCheck holds both evaluations of the entropy rise and the
// conclusion of their comparison.
type EntropyRiseCheck struct {
	FromTotalPressure float64
	FromStaticRatios  float64
	AbsoluteDiff      float64
	Passed            bool
}

// CheckEntropyRise evaluates the entropy rise both ways and compares
// them. A mismatch would indicate that the total pressure ratio no
// longer follows from the static ratios, i.e. that the stagnation
// relations and the jump relations have drifted apart.
func CheckEntropyRise(m1, gamma float64) EntropyRiseCheck {
	a := EntropyRise(TotalPressureRatioAcrossShock(m1, gamma))
	b := EntropyRiseFromRatios(m1, gamma)
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return EntropyRiseCheck{
		FromTotalPressure: a,
		FromStaticRatios:  b,
		AbsoluteDiff:      diff,
		Passed:            diff <= 1e-9,
	}
}
