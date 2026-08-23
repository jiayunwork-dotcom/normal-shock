// Package model defines the input case for a normal shock computation
// and the rules that turn a JSON file into a validated, dimensionless
// or dimensional problem statement.
//
// A case always carries the upstream Mach number M1 and the ratio of
// specific heats gamma. It may additionally carry an upstream static
// pressure p1 and temperature T1, in which case the solver reports the
// full dimensional state on both sides of the shock. The package is
// deliberately free of any physics; the validity of the values is
// checked against the flow package's constraints.
package model

// Case is a validated shock problem statement. The dimensionless
// fields M1 and Gamma are always set; the dimensional fields are only
// meaningful when the corresponding Has* flag is set.
type Case struct {
	// Name is an optional human readable label from the file.
	Name string
	// M1 is the upstream Mach number.
	M1 float64
	// Gamma is the ratio of specific heats.
	Gamma float64

	// P1 is the upstream static pressure in Pa.
	P1 float64
	// T1 is the upstream static temperature in K.
	T1 float64
	// R is the specific gas constant in J/(kg K). It defaults to the
	// air value when the case does not provide one.
	R float64

	// HasP1 records that P1 was present in the input.
	HasP1 bool
	// HasT1 records that T1 was present in the input.
	HasT1 bool
	// HasR records that R was present in the input.
	HasR bool
}

// Dimensional reports whether the case describes a dimensional state,
// i.e. both a pressure and a temperature were supplied. A case with
// only one of the two is invalid.
func (c Case) Dimensional() bool {
	return c.HasP1 && c.HasT1
}

// GasConstant returns the specific gas constant to use for this case,
// falling back to the dry air value when none was given.
func (c Case) GasConstant() float64 {
	if c.HasR && c.R > 0 {
		return c.R
	}
	return DefaultR
}
