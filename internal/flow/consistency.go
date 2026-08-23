package flow

import (
	"fmt"
	"math"
)

// RuleResult is the outcome of a single cross-rule check.
type RuleResult struct {
	// Name is a short identifier for the rule.
	Name string
	// Passed records whether the rule held.
	Passed bool
	// Detail explains the measured values when the rule failed, or a
	// short confirmation when it passed.
	Detail string
}

// CheckReport is the full result of running the cross-rule suite for
// one shock. It is rendered by the checks subcommand.
type CheckReport struct {
	// M1 and Gamma identify the shock that was checked.
	M1    float64
	Gamma float64
	// Rules holds one entry per rule in evaluation order.
	Rules []RuleResult
}

// AllPass reports whether every rule in the report passed.
func (c CheckReport) AllPass() bool {
	for _, r := range c.Rules {
		if !r.Passed {
			return false
		}
	}
	return true
}

// Failed returns the names of the rules that did not pass.
func (c CheckReport) Failed() []string {
	var out []string
	for _, r := range c.Rules {
		if !r.Passed {
			out = append(out, r.Name)
		}
	}
	return out
}

// RunCrossChecks evaluates the cross rules from the specification for a
// single shock defined by M1 and gamma. Every rule is derived from the
// closed forms, so the report pins the physics without any iteration.
func RunCrossChecks(m1, gamma float64) CheckReport {
	rep := CheckReport{M1: m1, Gamma: gamma}
	r := ComputeRatios(m1, gamma)
	p02p01 := TotalPressureRatioAcrossShock(m1, gamma)

	// Downstream must be subsonic.
	rep.Rules = append(rep.Rules, RuleResult{
		Name:   "M2 subsonic",
		Passed: r.M2 < 1,
		Detail: fmt.Sprintf("M2 = %.6f (want < 1)", r.M2),
	})

	// The shock compresses: density, pressure and temperature all
	// rise. A density ratio below one would mean the flow expanded
	// across the shock, which is the swapped-formula failure.
	compression := r.DensityRatio > 1 && r.PressureRatio > 1 && r.TemperatureRatio > 1
	rep.Rules = append(rep.Rules, RuleResult{
		Name:   "compression",
		Passed: compression,
		Detail: fmt.Sprintf("rho2/rho1 = %.6f, p2/p1 = %.6f, T2/T1 = %.6f (want all > 1)", r.DensityRatio, r.PressureRatio, r.TemperatureRatio),
	})

	// Total pressure must drop while total temperature is conserved.
	rep.Rules = append(rep.Rules, RuleResult{
		Name:   "total pressure loss",
		Passed: p02p01 < 1 && p02p01 > 0,
		Detail: fmt.Sprintf("p02/p01 = %.6f (want 0 < .. < 1)", p02p01),
	})
	rep.Rules = append(rep.Rules, RuleResult{
		Name:   "total temperature invariant",
		Passed: math.Abs(r.TemperatureRatio*TotalTemperatureRatio(r.M2, gamma)-TotalTemperatureRatio(m1, gamma)) <= 1e-9,
		Detail: fmt.Sprintf("T02/T01 = %.6f (want 1)", r.TemperatureRatio*TotalTemperatureRatio(r.M2, gamma)/TotalTemperatureRatio(m1, gamma)),
	})

	// Mass flux conservation through mu = rho u = rho M a.
	mf := CheckMassFlux(m1, gamma)
	rep.Rules = append(rep.Rules, RuleResult{
		Name:   "mass flux conserved",
		Passed: mf.Passed,
		Detail: fmt.Sprintf("mu2/mu1 = %.9f (want 1 within %.0e)", mf.Ratio, RatioEpsilon),
	})

	// Weak shock limit: as M1 -> 1+ every ratio collapses to one.
	lim := ComputeLimits(gamma)
	weakOK := math.Abs(lim.WeakM2-1) < 1e-3 &&
		math.Abs(lim.WeakDensityRatio-1) < 1e-3 &&
		math.Abs(lim.WeakPressureRatio-1) < 1e-3
	rep.Rules = append(rep.Rules, RuleResult{
		Name:   "weak shock limit",
		Passed: weakOK,
		Detail: fmt.Sprintf("M1=1+e: M2 = %.6f, ratios ~ 1", lim.WeakM2),
	})

	// Strong shock asymptote: M2 -> sqrt((gamma-1)/(2 gamma)).
	strong := ComputeRatios(1e6, gamma)
	rep.Rules = append(rep.Rules, RuleResult{
		Name:   "strong shock asymptote",
		Passed: math.Abs(strong.M2-lim.StrongM2) < 1e-3 && strong.DensityRatio < lim.StrongDensityRatio+1e-9,
		Detail: fmt.Sprintf("M1->inf: M2 -> %.6f (limit %.6f), rho2/rho1 -> %.6f (bound %.6f)", strong.M2, lim.StrongM2, strong.DensityRatio, lim.StrongDensityRatio),
	})

	// The density ratio bound moves with gamma: for a fixed M1 a
	// lower gamma compresses harder.
	lowerGamma := DensityRatio(m1, gamma-0.05)
	rep.Rules = append(rep.Rules, RuleResult{
		Name:   "density bound depends on gamma",
		Passed: lowerGamma > r.DensityRatio && DensityRatioLimit(gamma) < DensityRatioLimit(gamma-0.05),
		Detail: fmt.Sprintf("dr(gamma=%.2f) = %.6f > dr(gamma=%.2f) = %.6f; bound %.4f < %.4f", gamma-0.05, lowerGamma, gamma, r.DensityRatio, DensityRatioLimit(gamma), DensityRatioLimit(gamma-0.05)),
	})

	// The temperature ratio is not the isentropic one: the shock
	// produced entropy, so T2/T1 must exceed the isentropic value for
	// the same pressure ratio.
	isentropic := IsentropicTemperatureRatio(r.PressureRatio, gamma)
	rep.Rules = append(rep.Rules, RuleResult{
		Name:   "non-isentropic jump",
		Passed: r.TemperatureRatio > isentropic+1e-9,
		Detail: fmt.Sprintf("T2/T1 = %.6f vs isentropic %.6f (shock must lie above)", r.TemperatureRatio, isentropic),
	})

	// Entropy must rise and the two evaluations must agree.
	er := CheckEntropyRise(m1, gamma)
	rep.Rules = append(rep.Rules, RuleResult{
		Name:   "entropy rises",
		Passed: er.FromTotalPressure > 0 && er.FromStaticRatios > 0 && er.Passed,
		Detail: fmt.Sprintf("ds/R = %.6f, diff = %.2e (want > 0)", er.FromTotalPressure, er.AbsoluteDiff),
	})

	return rep
}

// RunCrossChecksState additionally verifies the dimensional states when
// the jump produced them. The mass fluxes computed from the states must
// match the dimensionless flux check.
func RunCrossChecksState(res JumpResult) CheckReport {
	rep := RunCrossChecks(res.M1, res.Gamma)
	if !res.HasState {
		return rep
	}
	mu1 := res.Upstream.MassFlux()
	mu2 := res.Downstream.MassFlux()
	dev := FluxDeviation(mu1, mu2)
	rep.Rules = append(rep.Rules, RuleResult{
		Name:   "dimensional mass flux",
		Passed: dev <= RatioEpsilon,
		Detail: fmt.Sprintf("mu1 = %.6f, mu2 = %.6f kg/(m^2 s), rel dev = %.2e", mu1, mu2, dev),
	})
	return rep
}
