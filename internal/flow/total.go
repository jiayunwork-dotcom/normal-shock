package flow

import "math"

// This file implements the isentropic stagnation relations used to lift
// a static state to its stagnation values. They apply separately to the
// upstream and downstream states of a shock; they must never be used to
// jump across the shock itself, because the shock is non-isentropic.
//
// The three ratios share the same isentropic factor
//
//	tau = 1 + (gamma-1)/2 M^2
//
// with the exponent depending on the quantity: (gamma)/(gamma-1) for
// pressure, 1/(gamma-1) for density and 1 for temperature.

// IsentropicFactor returns tau = 1 + (gamma-1)/2 M^2.
func IsentropicFactor(m, gamma float64) float64 {
	return 1 + 0.5*(gamma-1)*m*m
}

// TotalTemperatureRatio returns T0/T for a given Mach number.
func TotalTemperatureRatio(m, gamma float64) float64 {
	return IsentropicFactor(m, gamma)
}

// TotalPressureRatio returns p0/p for a given Mach number and ratio of
// specific heats.
func TotalPressureRatio(m, gamma float64) float64 {
	return math.Pow(IsentropicFactor(m, gamma), gamma/(gamma-1))
}

// TotalDensityRatio returns rho0/rho for a given Mach number and ratio
// of specific heats.
func TotalDensityRatio(m, gamma float64) float64 {
	return math.Pow(IsentropicFactor(m, gamma), 1/(gamma-1))
}

// StaticFromStagnationPressure inverts the pressure stagnation
// relation: given the stagnation pressure and the Mach number it
// returns the static pressure p = p0 / (p0/p).
func StaticFromStagnationPressure(p0, m, gamma float64) float64 {
	return p0 / TotalPressureRatio(m, gamma)
}

// StagnationState computes the full stagnation state for a static
// state. The returned FlowState carries the same Mach number, gamma
// and R as the input but its pressure and temperature are the
// stagnation values. It is used when a case provides only p1 and T1
// and the solver still wants p01 and T01 without inventing a static
// state.
func StagnationState(s FlowState) FlowState {
	out := s
	out.Pressure = s.StagnationPressure
	out.Temperature = s.StagnationTemperature
	out.Density = s.StagnationDensity
	out.SoundSpeed = SoundSpeed(out.Gamma, out.R, out.Temperature)
	out.Velocity = out.Mach * out.SoundSpeed
	return out
}
