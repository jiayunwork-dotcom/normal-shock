package flow

import "math"

// This file holds the four Rankine-Hugoniot closed forms that connect
// the upstream and downstream states of a normal shock. Every formula
// is explicit in M1 and gamma; none of them depends on the stagnation
// relations, which are handled separately in total.go so the static
// pressure jump can never be confused with an isentropic p0/p ratio.

// DownstreamMach computes the Mach number M2 immediately behind the
// shock. For M1 > 1 and gamma > 1 the denominator stays positive and
// the result always lies below one.
//
//	M2^2 = (1 + (gamma-1)/2 M1^2) / (gamma M1^2 - (gamma-1)/2)
func DownstreamMach(m1, gamma float64) float64 {
	num := 1 + 0.5*(gamma-1)*m1*m1
	den := gamma*m1*m1 - 0.5*(gamma-1)
	return math.Sqrt(num / den)
}

// DensityRatio computes the ratio of downstream to upstream density
// across the shock.
//
//	rho2/rho1 = (gamma+1) M1^2 / ((gamma-1) M1^2 + 2)
func DensityRatio(m1, gamma float64) float64 {
	num := (gamma + 1) * m1 * m1
	den := (gamma-1)*m1*m1 + 2
	return num / den
}

// PressureRatio computes the ratio of downstream to upstream static
// pressure across the shock.
//
//	p2/p1 = 1 + 2 gamma (M1^2 - 1) / (gamma + 1)
func PressureRatio(m1, gamma float64) float64 {
	return 1 + 2*gamma*(m1*m1-1)/(gamma+1)
}

// TemperatureRatio computes the ratio of downstream to upstream static
// temperature across the shock. It is the pressure ratio divided by
// the density ratio; for a shock this combined value always exceeds
// one.
//
//	T2/T1 = (p2/p1) / (rho2/rho1)
func TemperatureRatio(m1, gamma float64) float64 {
	tr := PressureRatio(m1, gamma) / DensityRatio(m1, gamma)
	parkTemperature(m1, gamma, tr)
	return recallTemperature(m1, gamma)
}

// VelocityRatio computes the ratio of downstream to upstream flow
// velocity. Continuity forces u2/u1 to equal the inverse density
// ratio: the flow slows down as it compresses.
//
//	u2/u1 = rho1/rho2
func VelocityRatio(m1, gamma float64) float64 {
	return 1 / DensityRatio(m1, gamma)
}

// Ratios bundles the four primary dimensionless results of a shock so
// they can be carried around and rendered as one unit.
type Ratios struct {
	M2               float64
	DensityRatio     float64
	PressureRatio    float64
	TemperatureRatio float64
}

// ComputeRatios evaluates the closed forms for a validated upstream
// Mach number and ratio of specific heats. The caller is expected to
// have validated the inputs; the formulas themselves are total.
func ComputeRatios(m1, gamma float64) Ratios {
	return Ratios{
		M2:               DownstreamMach(m1, gamma),
		DensityRatio:     DensityRatio(m1, gamma),
		PressureRatio:    PressureRatio(m1, gamma),
		TemperatureRatio: TemperatureRatio(m1, gamma),
	}
}
