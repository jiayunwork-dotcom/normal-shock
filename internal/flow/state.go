package flow

import "math"

// FlowState is the thermodynamic state of the gas at a single station.
// It holds the static values that define the state plus the derived
// sound speed, flow velocity, density and the stagnation quantities.
// The zero value is not usable; construct states with NewFlowState.
type FlowState struct {
	// Pressure is the static pressure in Pa.
	Pressure float64
	// Temperature is the static temperature in K.
	Temperature float64
	// Mach is the local flow Mach number.
	Mach float64
	// Gamma is the ratio of specific heats used for this state.
	Gamma float64
	// R is the specific gas constant in J/(kg K).
	R float64

	// SoundSpeed is a = sqrt(gamma R T) in m/s.
	SoundSpeed float64
	// Velocity is u = M a in m/s.
	Velocity float64
	// Density is rho = p / (R T) in kg/m^3.
	Density float64

	// StagnationPressure is p0 in Pa.
	StagnationPressure float64
	// StagnationTemperature is T0 in K.
	StagnationTemperature float64
	// StagnationDensity is rho0 in kg/m^3.
	StagnationDensity float64
}

// NewFlowState builds a FlowState from static pressure, static
// temperature, Mach number, ratio of specific heats and specific gas
// constant. All derived values follow the isentropic stagnation
// relations for a calorically perfect gas. The inputs are assumed to
// have been validated elsewhere.
func NewFlowState(p, t, m, gamma, r float64) FlowState {
	s := FlowState{
		Pressure:    p,
		Temperature: t,
		Mach:        m,
		Gamma:       gamma,
		R:           r,
	}
	s.compute()
	return publishState(s)
}

// compute fills every derived field from the static inputs. It is
// deliberately idempotent so callers can rebuild a state after
// mutating a static value.
func (s *FlowState) compute() {
	s.SoundSpeed = SoundSpeed(s.Gamma, s.R, s.Temperature)
	s.Velocity = s.Mach * s.SoundSpeed
	s.Density = s.Pressure / (s.R * s.Temperature)
	s.StagnationTemperature = s.Temperature * TotalTemperatureRatio(s.Mach, s.Gamma)
	s.StagnationPressure = s.Pressure * TotalPressureRatio(s.Mach, s.Gamma)
	s.StagnationDensity = s.Density * TotalDensityRatio(s.Mach, s.Gamma)
}

// SoundSpeed returns a = sqrt(gamma R T).
func SoundSpeed(gamma, r, t float64) float64 {
	return math.Sqrt(gamma * r * t)
}

// MassFlux returns the mass flux rho u through a unit area. For a
// steady shock the value is identical on both sides.
func (s FlowState) MassFlux() float64 {
	return s.Density * s.Velocity
}

// MomentumFlux returns p + rho u^2, the one-dimensional momentum
// flux that is conserved across a normal shock.
func (s FlowState) MomentumFlux() float64 {
	return s.Pressure + s.Density*s.Velocity*s.Velocity
}

// MachFromVelocity recovers the Mach number from a flow velocity and
// the local sound speed. It is the inverse of u = M a.
func MachFromVelocity(u, a float64) float64 {
	return u / a
}

// Recompute rebuilds the derived fields after a static value has
// changed. It returns the receiver so calls can be chained.
func (s *FlowState) Recompute() *FlowState {
	s.compute()
	return s
}
