package flow

import "math"

// This file collects the secondary flow relations that are used to
// present the shock result and to cross-check the jump. They are all
// derived from the primary ratios in rh.go and the state helpers in
// state.go.

// DynamicPressure returns the dynamic pressure 0.5 rho u^2 of a
// state.
func DynamicPressure(s FlowState) float64 {
	return 0.5 * s.Density * s.Velocity * s.Velocity
}

// VelocityHead is the ratio of dynamic pressure to static pressure,
// which by definition equals (gamma/2) M^2 for a calorically perfect
// gas. It offers an independent route to the Mach number.
func VelocityHead(s FlowState) float64 {
	return DynamicPressure(s) / s.Pressure
}

// MachFromVelocityHead recovers the Mach number from the dynamic
// pressure ratio: M = sqrt(2 (q/p) / gamma).
func MachFromVelocityHead(s FlowState) float64 {
	return math.Sqrt(2 * VelocityHead(s) / s.Gamma)
}

// StagnationEnthalpy returns the total enthalpy per unit mass
// cp T0 = (gamma R/(gamma-1)) T0. It is conserved across a shock.
func StagnationEnthalpy(s FlowState) float64 {
	return s.Gamma * s.R * s.StagnationTemperature / (s.Gamma - 1)
}

// StaticEnthalpy returns the static enthalpy per unit mass
// cp T = (gamma R/(gamma-1)) T.
func StaticEnthalpy(s FlowState) float64 {
	return s.Gamma * s.R * s.Temperature / (s.Gamma - 1)
}

// KineticEnergy returns the specific kinetic energy 0.5 u^2 of a
// state.
func KineticEnergy(s FlowState) float64 {
	return 0.5 * s.Velocity * s.Velocity
}

// EnergyBalance is the sum of static enthalpy and kinetic energy,
// which equals the stagnation enthalpy and is therefore conserved
// across the shock.
func EnergyBalance(s FlowState) float64 {
	return StaticEnthalpy(s) + KineticEnergy(s)
}

// SpecificVolume returns 1/rho of a state.
func SpecificVolume(s FlowState) float64 {
	return 1 / s.Density
}

// IsentropicTemperatureRatio returns T2/T1 for an isentropic
// compression between two pressures. It is included so the checks
// subcommand can prove that the shock temperature ratio is NOT the
// isentropic one, i.e. that entropy rose.
func IsentropicTemperatureRatio(p2OverP1, gamma float64) float64 {
	return math.Pow(p2OverP1, (gamma-1)/gamma)
}
