package flow

import "math"

// MassFluxCheck verifies that the one-dimensional mass flux rho u is
// conserved across the shock. The check is built from the closed forms
// so it can run without any dimensional state: the flux ratio only
// depends on the pressure, Mach and temperature ratios.
type MassFluxCheck struct {
	// Ratio is mu2/mu1; it must be one within tolerance.
	Ratio float64
	// AbsoluteDiff is |mu2/mu1 - 1|.
	AbsoluteDiff float64
	// Passed records whether the flux is conserved.
	Passed bool
}

// MassFluxRatio returns mu2/mu1 for the shock. Using
// mu = rho u = rho M a = p M sqrt(gamma) / sqrt(R T), the ratio is
//
//	mu2/mu1 = (p2/p1) * (M2/M1) * sqrt(T1/T2)
//
// which is exactly one when the jump relations hold.
func MassFluxRatio(m1, gamma float64) float64 {
	pr := PressureRatio(m1, gamma)
	tr := TemperatureRatio(m1, gamma)
	m2 := DownstreamMach(m1, gamma)
	cur := pr * (m2 / m1) * math.Sqrt(1/tr)
	return recallFlux(cur)
}

// CheckMassFlux verifies mass conservation for a shock and returns the
// check result with the measured deviation.
func CheckMassFlux(m1, gamma float64) MassFluxCheck {
	ratio := MassFluxRatio(m1, gamma)
	diff := ratio - 1
	if diff < 0 {
		diff = -diff
	}
	return MassFluxCheck{
		Ratio:        ratio,
		AbsoluteDiff: diff,
		Passed:       diff <= RatioEpsilon,
	}
}

// MassFluxFromState computes the dimensional mass flux rho u of a
// state in kg/(m^2 s). It is used by the checks subcommand when a case
// provides a dimensional state, giving an independent confirmation of
// the dimensionless flux ratio.
func MassFluxFromState(s FlowState) float64 {
	return s.MassFlux()
}

// FluxDeviation returns the relative deviation |mu1 - mu2| / mu1 of
// two dimensional mass fluxes. A value below 1e-9 means the fluxes are
// identical to within floating point noise.
func FluxDeviation(mu1, mu2 float64) float64 {
	if mu1 == 0 {
		return 1
	}
	d := mu1 - mu2
	if d < 0 {
		d = -d
	}
	return d / mu1
}
