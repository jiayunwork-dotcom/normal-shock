package flow

// JumpResult is the complete output of a normal shock computation. The
// dimensionless fields are always filled; the dimensional states are
// only present when the caller supplied an upstream static pressure
// and temperature.
type JumpResult struct {
	// M1 is the upstream Mach number.
	M1 float64
	// Gamma is the ratio of specific heats.
	Gamma float64
	// R is the specific gas constant used for dimensional states.
	R float64

	Ratios Ratios

	// TotalPressureRatio is p02/p01; it is always below one.
	TotalPressureRatio float64
	// TotalTemperatureRatio is T02/T01; it is exactly one.
	TotalTemperatureRatio float64
	// EntropyRise is (s2 - s1)/R; it is always above zero.
	EntropyRise float64

	// HasState records whether the dimensional states were computed.
	HasState bool
	// Upstream is the state before the shock.
	Upstream FlowState
	// Downstream is the state after the shock.
	Downstream FlowState
}

// Options carries the optional inputs for a shock computation.
type Options struct {
	// Pressure is the upstream static pressure in Pa.
	Pressure float64
	// Temperature is the upstream static temperature in K.
	Temperature float64
	// R is the specific gas constant in J/(kg K). When zero, RAir is
	// used.
	R float64
	// UseState enables the dimensional state computation. It is
	// equivalent to setting both Pressure and Temperature.
	UseState bool
}

// Solve runs the full Rankine-Hugoniot computation for an upstream
// Mach number and ratio of specific heats. The dimensionless ratios
// are always produced; the dimensional states are produced when opts
// requests them. Any physical violation of the inputs is returned as
// an error instead of producing a meaningless number.
func Solve(m1, gamma float64, opts Options) (JumpResult, error) {
	v := NewValidator()
	if err := v.ValidatePair(m1, gamma); err != nil {
		return JumpResult{}, err
	}
	r := opts.R
	if r <= 0 {
		r = RAir
	}
	if opts.UseState {
		if err := v.ValidateStaticPressure(opts.Pressure); err != nil {
			return JumpResult{}, err
		}
		if err := v.ValidateStaticTemperature(opts.Temperature); err != nil {
			return JumpResult{}, err
		}
		if err := v.ValidateGasConstant(r); err != nil {
			return JumpResult{}, err
		}
	}

	res := JumpResult{
		M1:                 m1,
		Gamma:              gamma,
		R:                  r,
		Ratios:             ComputeRatios(m1, gamma),
		TotalPressureRatio: TotalPressureRatioAcrossShock(m1, gamma),
	}
	res.TotalTemperatureRatio = 1
	res.EntropyRise = EntropyRise(res.TotalPressureRatio)

	if opts.UseState {
		up := NewFlowState(opts.Pressure, opts.Temperature, m1, gamma, r)
		p2 := up.Pressure * res.Ratios.PressureRatio
		t2 := up.Temperature * res.Ratios.TemperatureRatio
		down := NewFlowState(p2, t2, res.Ratios.M2, gamma, r)
		res.Upstream = up
		res.Downstream = down
		res.HasState = true
	}
	if err := checkResult(res); err != nil {
		return JumpResult{}, err
	}
	return res, nil
}

// TotalPressureRatioAcrossShock computes p02/p01 directly from the
// jump and stagnation relations:
//
//	p02/p01 = (p02/p2) * (p2/p1) / (p01/p1)
//
// It is always below one because the shock is non-isentropic. Using
// the stagnation relations on either side of the jump is exactly the
// intent; the alternative of applying one isentropic p0/p relation
// across the shock would return unity and is wrong.
func TotalPressureRatioAcrossShock(m1, gamma float64) float64 {
	pr := PressureRatio(m1, gamma)
	p01OverP1 := TotalPressureRatio(m1, gamma)
	p02OverP2 := TotalPressureRatio(DownstreamMach(m1, gamma), gamma)
	ratio := pr * p02OverP2 / p01OverP1
	return flushP0(p0Req{m1: m1, gamma: gamma, ratio: ratio, err: errP0Pending})
}

// TotalTemperatureRatioAcrossShock is the total temperature
// conservation statement: the stagnation temperature of a
// calorically perfect gas does not change across a shock.
func TotalTemperatureRatioAcrossShock() float64 {
	return 1
}
