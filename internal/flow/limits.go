package flow

// Limits collects the two ends of the shock behaviour for a fixed
// ratio of specific heats: the weak shock limit as M1 -> 1+ and the
// strong shock limit as M1 -> infinity. The cross-rule checks and the
// test suite both lean on these values to pin the physics.
type Limits struct {
	// Gamma is the ratio of specific heats the limits are for.
	Gamma float64

	// WeakM2 is the downstream Mach number as M1 -> 1+; it is one.
	WeakM2 float64
	// WeakDensityRatio is rho2/rho1 as M1 -> 1+; it is one.
	WeakDensityRatio float64
	// WeakPressureRatio is p2/p1 as M1 -> 1+; it is one.
	WeakPressureRatio float64
	// WeakTemperatureRatio is T2/T1 as M1 -> 1+; it is one.
	WeakTemperatureRatio float64

	// StrongM2 is the downstream Mach number as M1 -> infinity:
	// sqrt((gamma-1)/(2 gamma)).
	StrongM2 float64
	// StrongDensityRatio is the upper bound (gamma+1)/(gamma-1).
	StrongDensityRatio float64
	// StrongPressureCoefficient is the factor in front of M1^2 in the
	// strong shock pressure ratio: 2 gamma/(gamma+1).
	StrongPressureCoefficient float64
}

// ComputeLimits evaluates the weak and strong shock limits for a
// ratio of specific heats. The gamma value is assumed valid (greater
// than one), so the density bound is finite and positive.
func ComputeLimits(gamma float64) Limits {
	weak := ComputeRatios(1+MachEpsilon, gamma)
	return Limits{
		Gamma:                     gamma,
		WeakM2:                    weak.M2,
		WeakDensityRatio:          weak.DensityRatio,
		WeakPressureRatio:         weak.PressureRatio,
		WeakTemperatureRatio:      weak.TemperatureRatio,
		StrongM2:                  AsymptoticM2(gamma),
		StrongDensityRatio:        DensityRatioLimit(gamma),
		StrongPressureCoefficient: StrongShockPressureCoefficient(gamma),
	}
}

// StrongPressureRatioApprox returns the strong shock pressure ratio
// approximation 2 gamma M1^2 / (gamma+1) valid for large M1.
func (l Limits) StrongPressureRatioApprox(m1 float64) float64 {
	return l.StrongPressureCoefficient * m1 * m1
}

// CheckStrongPressureApprox reports how close the exact pressure ratio
// is to the strong shock approximation at a given Mach number, as a
// relative deviation. It is used to demonstrate the asymptote is
// approached from above.
func (l Limits) CheckStrongPressureApprox(m1 float64) (exact, approx, relDev float64) {
	exact = PressureRatio(m1, l.Gamma)
	approx = l.StrongPressureRatioApprox(m1)
	relDev = (exact - approx) / exact
	if relDev < 0 {
		relDev = -relDev
	}
	return exact, approx, relDev
}
