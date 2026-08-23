package model

// DefaultR is the specific gas constant used when a case does not
// supply one. It matches the flow package's air constant so the two
// layers never disagree about what "default air" means.
const DefaultR = 287.05

// Defaults describes which optional fields a case omitted and should
// therefore receive default values.
type Defaults struct {
	// R reports whether the case omitted R.
	R bool
}

// ApplyDefaultR fills the R field of a case with the default air value
// when the case did not supply one. The receiver keeps its HasR flag
// unchanged so callers can still tell an explicit R from a default.
func ApplyDefaultR(c *Case) {
	if c.HasR && c.R > 0 {
		return
	}
	c.R = DefaultR
}

// EffectiveR returns the gas constant of the case after defaults are
// applied. It never returns zero: an absent R becomes the air value.
func EffectiveR(c Case) float64 {
	return c.GasConstant()
}
