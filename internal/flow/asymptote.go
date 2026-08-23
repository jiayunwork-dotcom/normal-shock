package flow

import "math"

// This file captures the asymptotic behaviour of the shock relations.
// They are used by the cross-rule checks and by the test suite to pin
// the physics at the two ends of the M1 range.

// AsymptoticM2 returns the downstream Mach number in the strong shock
// limit M1 -> infinity:
//
//	M2 -> sqrt((gamma-1)/(2 gamma))
//
// For air (gamma=1.4) this is about 0.378.
func AsymptoticM2(gamma float64) float64 {
	return math.Sqrt((gamma - 1) / (2 * gamma))
}

// DensityRatioLimit returns the upper bound of the density ratio as
// M1 -> infinity:
//
//	rho2/rho1 -> (gamma+1)/(gamma-1)
//
// The bound only depends on gamma: a larger gamma gives a smaller
// maximum compression.
func DensityRatioLimit(gamma float64) float64 {
	return (gamma + 1) / (gamma - 1)
}

// StrongShockPressureCoefficient returns the factor that multiplies
// M1^2 in the strong shock pressure limit:
//
//	p2/p1 ~ 2 gamma M1^2 / (gamma+1)
func StrongShockPressureCoefficient(gamma float64) float64 {
	return 2 * gamma / (gamma + 1)
}

// ShockStrength returns the pressure-based strength of the shock,
// defined as (p2 - p1)/p1. It grows without bound with M1^2.
func ShockStrength(m1, gamma float64) float64 {
	return PressureRatio(m1, gamma) - 1
}

// IsWeakShock reports whether a Mach number is close enough to the
// sonic value that the weak shock approximations apply. The threshold
// is generous because the weak shock checks only need to distinguish
// M1 ~ 1 from M1 well above 1.
func IsWeakShock(m1 float64) bool {
	return m1-1 < 1e-3
}

// RelativeApproach computes how close a value is to its asymptotic
// limit, as (limit - value)/limit. It is used to measure how quickly
// the ratios converge as M1 grows.
func RelativeApproach(value, limit float64) float64 {
	if limit == 0 {
		return 0
	}
	return (limit - value) / limit
}

// StrongShockDensityApprox returns the strong shock density ratio
// approximation: (gamma+1)/(gamma-1) * (1 - O(1/M1^2)). It is the
// limit value used directly; the exact ratio approaches it from below.
func StrongShockDensityApprox(gamma float64) float64 {
	return DensityRatioLimit(gamma)
}
