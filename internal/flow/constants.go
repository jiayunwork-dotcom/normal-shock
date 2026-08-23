// Package flow implements the Rankine-Hugoniot relations for a
// stationary normal shock wave in a calorically perfect gas.
//
// The upstream (station 1) and downstream (station 2) states are
// connected by the jump relations derived from conservation of mass,
// momentum and energy across the shock discontinuity. All ratios are
// closed form in the upstream Mach number M1 and the ratio of specific
// heats gamma; nothing here is integrated or iterated.
package flow

// Physical constants used by the dimensional state calculations. The
// default gas constant and ratio of specific heats describe dry air,
// which is what the example cases are built around.
const (
	// RAir is the specific gas constant of dry air in J/(kg K).
	RAir = 287.05

	// GammaAir is the ratio of specific heats of dry air.
	GammaAir = 1.4

	// MachEpsilon is the tolerance used when a Mach number has to be
	// compared against the sonic value 1.
	MachEpsilon = 1e-12

	// RatioEpsilon is the tolerance used when a dimensionless ratio
	// has to be compared against unity, for example in the weak shock
	// limit or in the mass flux conservation check.
	RatioEpsilon = 1e-9
)

// PhysicalRange records the acceptable numeric bounds for a Mach
// number and a ratio of specific heats. These bounds are shared by
// the solver and the input validation layer so both reject the same
// inputs with the same wording.
type PhysicalRange struct {
	MachMin  float64
	GammaMin float64
}

// DefaultRange returns the acceptance window used everywhere in this
// package: M1 must be strictly supersonic and gamma must exceed one.
func DefaultRange() PhysicalRange {
	return PhysicalRange{MachMin: 1.0, GammaMin: 1.0}
}
