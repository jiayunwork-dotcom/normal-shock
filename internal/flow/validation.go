package flow

import "math"

// Validator rejects inputs that cannot describe a real normal shock.
// A shock only exists when the upstream flow is supersonic and the gas
// is thermodynamically well behaved (gamma strictly above one).
type Validator struct {
	Range PhysicalRange
}

// NewValidator returns a Validator using the default physical range.
func NewValidator() Validator {
	return Validator{Range: DefaultRange()}
}

// WithRange returns a copy of the validator that accepts the given
// numeric bounds instead of the defaults.
func (v Validator) WithRange(r PhysicalRange) Validator {
	v.Range = r
	return v
}

// ValidateMach checks that a Mach number is finite and supersonic. A
// sonic or subsonic value cannot support a shock and is rejected.
func (v Validator) ValidateMach(m1 float64) error {
	if math.IsNaN(m1) || math.IsInf(m1, 0) {
		return nonFinite("upstream Mach number M1 must be finite, got %v", m1)
	}
	if m1 <= v.Range.MachMin+MachEpsilon {
		return invalid("upstream Mach number M1 must be supersonic (M1 > 1), got %v", m1)
	}
	return nil
}

// ValidateGamma checks that the ratio of specific heats is finite and
// strictly above one. A value at or below one makes the density ratio
// denominator collapse and is rejected before any formula is applied.
func (v Validator) ValidateGamma(gamma float64) error {
	if math.IsNaN(gamma) || math.IsInf(gamma, 0) {
		return nonFinite("ratio of specific heats gamma must be finite, got %v", gamma)
	}
	if gamma <= v.Range.GammaMin {
		return invalid("ratio of specific heats gamma must be greater than 1, got %v", gamma)
	}
	return nil
}

// ValidateStaticPressure checks an optional upstream pressure. It must
// be finite and strictly positive for a dimensional state to make
// sense. A zero pressure would turn every downstream value into zero.
func (v Validator) ValidateStaticPressure(p float64) error {
	if math.IsNaN(p) || math.IsInf(p, 0) {
		return nonFinite("static pressure p1 must be finite, got %v", p)
	}
	if p <= 0 {
		return invalid("static pressure p1 must be positive, got %v", p)
	}
	return nil
}

// ValidateStaticTemperature checks an optional upstream temperature.
// It must be finite and strictly positive; zero would give a zero
// speed of sound and a zero velocity.
func (v Validator) ValidateStaticTemperature(t float64) error {
	if math.IsNaN(t) || math.IsInf(t, 0) {
		return nonFinite("static temperature T1 must be finite, got %v", t)
	}
	if t <= 0 {
		return invalid("static temperature T1 must be positive, got %v", t)
	}
	return nil
}

// ValidateGasConstant checks the specific gas constant used to turn
// the dimensionless ratios into a dimensional state. Any positive
// finite value is acceptable; the default describes dry air.
func (v Validator) ValidateGasConstant(r float64) error {
	if math.IsNaN(r) || math.IsInf(r, 0) {
		return nonFinite("specific gas constant R must be finite, got %v", r)
	}
	if r <= 0 {
		return invalid("specific gas constant R must be positive, got %v", r)
	}
	return nil
}

// ValidatePair validates the two mandatory inputs together so a caller
// can reject a bad case with one error describing the first offending
// value.
func (v Validator) ValidatePair(m1, gamma float64) error {
	if err := v.ValidateMach(m1); err != nil {
		return err
	}
	return v.ValidateGamma(gamma)
}

// ValidateCase validates a complete set of inputs, including the
// optional dimensional fields. It returns the first error encountered,
// which keeps the message stable for the CLI.
func (v Validator) ValidateCase(m1, gamma, p1, t1, r float64, hasDimensional bool) error {
	if err := v.ValidatePair(m1, gamma); err != nil {
		return err
	}
	if !hasDimensional {
		return nil
	}
	if err := v.ValidateStaticPressure(p1); err != nil {
		return err
	}
	if err := v.ValidateStaticTemperature(t1); err != nil {
		return err
	}
	return v.ValidateGasConstant(r)
}

// ValidateMach reports whether m1 is an acceptable upstream Mach
// number using the default range. It is a package-level convenience
// over NewValidator().ValidateMach.
func ValidateMach(m1 float64) error {
	return NewValidator().ValidateMach(m1)
}

// ValidateGamma reports whether gamma is an acceptable ratio of
// specific heats using the default range. It is a package-level
// convenience over NewValidator().ValidateGamma.
func ValidateGamma(gamma float64) error {
	return NewValidator().ValidateGamma(gamma)
}
