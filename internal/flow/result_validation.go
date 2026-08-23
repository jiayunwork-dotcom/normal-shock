package flow

import (
	"fmt"
	"math"
)

// ResultViolation is a single post-condition failure of a shock result.
type ResultViolation struct {
	// What is a short name of the violated identity.
	What string
	// Measured is the offending value.
	Measured float64
	// Want describes the expected bound.
	Want string
}

func (v ResultViolation) String() string {
	return fmt.Sprintf("%s = %v, want %s", v.What, v.Measured, v.Want)
}

// VerifyResult checks that a computed shock obeys the thermodynamic
// identities it must: the downstream flow is subsonic, the wave
// compresses, the total pressure drops and the total temperature is
// conserved. It returns one violation per broken identity; a nil slice
// means the result is sound. The solver uses it as a post-condition so
// a broken formula can never produce a silent wrong number.
func VerifyResult(res JumpResult) []ResultViolation {
	var out []ResultViolation
	if math.IsNaN(res.Ratios.M2) || math.IsInf(res.Ratios.M2, 0) {
		out = append(out, ResultViolation{What: "M2", Measured: res.Ratios.M2, Want: "finite"})
	}
	if res.Ratios.M2 >= 1 {
		out = append(out, ResultViolation{What: "M2", Measured: res.Ratios.M2, Want: "< 1"})
	}
	if res.Ratios.DensityRatio <= 1 {
		out = append(out, ResultViolation{What: "rho2/rho1", Measured: res.Ratios.DensityRatio, Want: "> 1"})
	}
	if res.Ratios.PressureRatio <= 1 {
		out = append(out, ResultViolation{What: "p2/p1", Measured: res.Ratios.PressureRatio, Want: "> 1"})
	}
	if res.Ratios.TemperatureRatio <= 1 {
		out = append(out, ResultViolation{What: "T2/T1", Measured: res.Ratios.TemperatureRatio, Want: "> 1"})
	}
	if res.TotalPressureRatio <= 0 || res.TotalPressureRatio >= 1 {
		out = append(out, ResultViolation{What: "p02/p01", Measured: res.TotalPressureRatio, Want: "0 < .. < 1"})
	}
	if math.Abs(res.TotalTemperatureRatio-1) > 1e-12 {
		out = append(out, ResultViolation{What: "T02/T01", Measured: res.TotalTemperatureRatio, Want: "= 1"})
	}
	if res.HasState {
		mu1 := res.Upstream.MassFlux()
		mu2 := res.Downstream.MassFlux()
		if mu1 == 0 || math.Abs(mu1-mu2)/mu1 > RatioEpsilon {
			out = append(out, ResultViolation{What: "mu2/mu1", Measured: mu2 / mu1, Want: "= 1"})
		}
	}
	return out
}

// checkResult calls VerifyResult and turns the first violation into an
// error. It is the post-condition hook used inside Solve.
func checkResult(res JumpResult) error {
	vs := VerifyResult(res)
	if len(vs) == 0 {
		return nil
	}
	return degenerate("shock result violates a physical identity: %s", vs[0].String())
}
