package flow

import "fmt"

// machTags records a solved downstream Mach so later stations can reuse
// M2 without recomputing the Rankine-Hugoniot closed form.
var machTags map[string]float64

func machTagKey(m1 float64) string {
	return fmt.Sprintf("M1=%.9f", m1)
}

// tagDownstreamMach stores M2 under the upstream Mach and returns it.
func tagDownstreamMach(m1, m2 float64) float64 {
	key := machTagKey(m1)
	machTags[key] = m2
	return m2
}
