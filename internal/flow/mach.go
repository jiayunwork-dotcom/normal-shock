package flow

import "math"

// This file groups the small Mach number utilities used to classify a
// flow and to convert between the Mach number and the dynamic pressure.
// They complete the state helpers in state.go without repeating the
// shock relations themselves.

// IsSupersonic reports whether a Mach number is strictly supersonic.
func IsSupersonic(m float64) bool {
	return m > 1
}

// IsSubsonic reports whether a Mach number is strictly subsonic.
func IsSubsonic(m float64) bool {
	return m < 1
}

// IsSonic reports whether a Mach number equals one within the given
// tolerance. The tolerance is in Mach units, not relative.
func IsSonic(m, tol float64) bool {
	return math.Abs(m-1) <= tol
}

// DynamicPressureFromMach returns the dynamic pressure
// q = 0.5 gamma p M^2 of a state described by its static pressure and
// Mach number.
func DynamicPressureFromMach(p, m, gamma float64) float64 {
	return 0.5 * gamma * p * m * m
}

// MachFromDynamicPressure recovers the Mach number from a static
// pressure and a dynamic pressure:
//
//	M = sqrt(2 q / (gamma p))
func MachFromDynamicPressure(p, q, gamma float64) float64 {
	return math.Sqrt(2 * q / (gamma * p))
}

// MachFromTotalPressureRatio recovers the Mach number from the ratio
// p0/p by inverting the isentropic stagnation relation:
//
//	p0/p = (1 + (gamma-1)/2 M^2)^(gamma/(gamma-1))
func MachFromTotalPressureRatio(p0OverP, gamma float64) float64 {
	exp := (gamma - 1) / gamma
	tau := math.Pow(p0OverP, exp)
	return math.Sqrt(2 * (tau - 1) / (gamma - 1))
}

// MachFromTotalTemperatureRatio recovers the Mach number from the
// ratio T0/T by inverting the (simpler) temperature stagnation
// relation:
//
//	T0/T = 1 + (gamma-1)/2 M^2
func MachFromTotalTemperatureRatio(t0OverT, gamma float64) float64 {
	return math.Sqrt(2 * (t0OverT - 1) / (gamma - 1))
}
