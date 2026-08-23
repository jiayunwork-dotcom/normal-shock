package flow

import (
	"math"
	"strings"
	"testing"
)

// TestValidationRejectsInvalid checks the input rules: subsonic Mach
// numbers, a gamma at or below one and non-finite values are all
// rejected with a plain error instead of a number.
func TestValidationRejectsInvalid(t *testing.T) {
	v := NewValidator()
	for _, m1 := range []float64{0.5, 0.8, 1.0} {
		if err := v.ValidateMach(m1); err == nil {
			t.Errorf("M1=%g accepted, want error", m1)
		}
	}
	for _, gamma := range []float64{0.9, 1.0} {
		if err := v.ValidateGamma(gamma); err == nil {
			t.Errorf("gamma=%g accepted, want error", gamma)
		}
	}
	if err := v.ValidateMach(math.NaN()); err == nil {
		t.Error("NaN Mach accepted, want error")
	}
	if err := v.ValidateGamma(math.Inf(1)); err == nil {
		t.Error("infinite gamma accepted, want error")
	}
}

// TestSolvePropagatesValidationError checks that Solve returns the
// validation error for a subsonic case rather than a result with a
// nonsense M2.
func TestSolvePropagatesValidationError(t *testing.T) {
	_, err := Solve(0.8, 1.4, Options{})
	if err == nil {
		t.Fatal("Solve accepted M1=0.8, want error")
	}
	if !strings.Contains(err.Error(), "supersonic") {
		t.Errorf("error %q does not mention supersonic", err)
	}
}

// TestMassFluxRatioConserved checks the dimensionless mass flux ratio
// mu2/mu1 across a sweep of Mach numbers.
func TestMassFluxRatioConserved(t *testing.T) {
	for _, m1 := range []float64{1.05, 1.3, 2.0, 3.0, 6.0} {
		mf := CheckMassFlux(m1, 1.4)
		if !mf.Passed {
			t.Errorf("mass flux ratio at M1=%g = %g, want 1 (diff %g)", m1, mf.Ratio, mf.AbsoluteDiff)
		}
	}
}

// TestAsymptoticM2Limit checks that the downstream Mach number
// approaches sqrt((gamma-1)/(2 gamma)) for a strong shock.
func TestAsymptoticM2Limit(t *testing.T) {
	limit := AsymptoticM2(1.4)
	for _, m1 := range []float64{100, 1000, 1e4} {
		m2 := DownstreamMach(m1, 1.4)
		if math.Abs(m2-limit) > 1e-3 {
			t.Errorf("M2 at M1=%g = %g, want near limit %g", m1, m2, limit)
		}
	}
}

// TestDensityRatioLimitGamma checks that the strong shock density ratio
// bound (gamma+1)/(gamma-1) decreases as gamma grows, and that a lower
// gamma at a fixed Mach number compresses harder.
func TestDensityRatioLimitGamma(t *testing.T) {
	bound130 := DensityRatioLimit(1.3)
	bound140 := DensityRatioLimit(1.4)
	if bound130 <= bound140 {
		t.Errorf("limit(1.3)=%g, limit(1.4)=%g, want limit(1.3) > limit(1.4)", bound130, bound140)
	}
	dr130 := DensityRatio(2.0, 1.3)
	dr140 := DensityRatio(2.0, 1.4)
	if dr130 <= dr140 {
		t.Errorf("rho2/rho1(gamma=1.3)=%g, (gamma=1.4)=%g, want first > second", dr130, dr140)
	}
}

// TestWeakShockLimit checks that all ratios collapse to one as M1
// approaches one from above.
func TestWeakShockLimit(t *testing.T) {
	r := ComputeRatios(1+1e-6, 1.4)
	for _, pair := range []struct {
		name  string
		value float64
	}{
		{"M2", r.M2},
		{"rho2/rho1", r.DensityRatio},
		{"p2/p1", r.PressureRatio},
		{"T2/T1", r.TemperatureRatio},
	} {
		if math.Abs(pair.value-1) > 1e-3 {
			t.Errorf("%s at M1=1+e = %g, want ~1", pair.name, pair.value)
		}
	}
}

// TestPressureRatioMonotonic checks that the pressure and temperature
// ratios grow with M1 while M2 falls.
func TestPressureRatioMonotonic(t *testing.T) {
	prevP := PressureRatio(1.1, 1.4)
	prevT := TemperatureRatio(1.1, 1.4)
	prevM2 := DownstreamMach(1.1, 1.4)
	for _, m1 := range []float64{1.5, 2.0, 3.0, 5.0} {
		p := PressureRatio(m1, 1.4)
		tt := TemperatureRatio(m1, 1.4)
		m2 := DownstreamMach(m1, 1.4)
		if p <= prevP {
			t.Errorf("p2/p1 at M1=%g = %g, want > %g", m1, p, prevP)
		}
		if tt <= prevT {
			t.Errorf("T2/T1 at M1=%g = %g, want > %g", m1, tt, prevT)
		}
		if m2 >= prevM2 {
			t.Errorf("M2 at M1=%g = %g, want < %g", m1, m2, prevM2)
		}
		prevP, prevT, prevM2 = p, tt, m2
	}
}

// TestNonIsentropicTemperature checks that the shock temperature ratio
// exceeds the isentropic value for the same pressure ratio, i.e. that
// the jump produced entropy.
func TestNonIsentropicTemperature(t *testing.T) {
	for _, m1 := range []float64{1.5, 2.0, 3.0} {
		tr := TemperatureRatio(m1, 1.4)
		iso := IsentropicTemperatureRatio(PressureRatio(m1, 1.4), 1.4)
		if tr <= iso {
			t.Errorf("T2/T1=%g at M1=%g should exceed isentropic %g", tr, m1, iso)
		}
	}
}

// TestCrossChecksAllPass runs the full cross-rule suite for a set of
// representative shocks and requires every rule to pass.
func TestCrossChecksAllPass(t *testing.T) {
	for _, m1 := range []float64{1.05, 1.5, 2.0, 3.5, 6.0} {
		rep := RunCrossChecks(m1, 1.4)
		if !rep.AllPass() {
			t.Errorf("checks failed for M1=%g: %v", m1, rep.Failed())
		}
	}
}

// TestSolveDimensionalState checks the full solver output for a
// dimensional case against hand values: static pressure, temperature,
// velocity and stagnation temperature on the downstream side.
func TestSolveDimensionalState(t *testing.T) {
	res, err := Solve(2.0, 1.4, Options{Pressure: 101325, Temperature: 288.15, R: 287.05, UseState: true})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	assertClose(t, res.Downstream.Pressure, 101325*4.5, 1e-6, "p2")
	assertClose(t, res.Downstream.Temperature, 288.15*1.6875, 1e-6, "T2")
	assertClose(t, res.Downstream.Velocity, 2*SoundSpeed(1.4, 287.05, 288.15)/2.6666666666666665, 1e-6, "u2")
	assertClose(t, res.Downstream.StagnationTemperature, res.Upstream.StagnationTemperature, 1e-9, "T02 vs T01")
	if !res.HasState {
		t.Error("HasState = false, want true for dimensional case")
	}
}
