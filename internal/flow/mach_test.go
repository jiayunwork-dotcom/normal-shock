package flow

import (
	"math"
	"testing"
)

// TestMachClassification checks the supersonic/subsonic/sonic
// classifiers.
func TestMachClassification(t *testing.T) {
	if !IsSupersonic(1.2) {
		t.Error("IsSupersonic(1.2) = false, want true")
	}
	if IsSupersonic(0.8) {
		t.Error("IsSupersonic(0.8) = true, want false")
	}
	if !IsSubsonic(0.8) {
		t.Error("IsSubsonic(0.8) = false, want true")
	}
	if IsSonic(1.2, 1e-3) {
		t.Error("IsSonic(1.2, 1e-3) = true, want false")
	}
	if !IsSonic(1.0, 1e-3) {
		t.Error("IsSonic(1.0, 1e-3) = false, want true")
	}
}

// TestDynamicPressureRoundTrip checks that converting from static
// pressure and Mach number to dynamic pressure and back recovers the
// Mach number.
func TestDynamicPressureRoundTrip(t *testing.T) {
	p, m, gamma := 101325.0, 2.0, 1.4
	q := DynamicPressureFromMach(p, m, gamma)
	back := MachFromDynamicPressure(p, q, gamma)
	assertClose(t, back, m, 1e-9, "Mach recovered from dynamic pressure")
}

// TestMachFromTotalRatios checks the inversions of the two stagnation
// relations recover the input Mach number.
func TestMachFromTotalRatios(t *testing.T) {
	m, gamma := 2.0, 1.4
	p0OverP := TotalPressureRatio(m, gamma)
	backP := MachFromTotalPressureRatio(p0OverP, gamma)
	assertClose(t, backP, m, 1e-9, "Mach recovered from p0/p")
	t0OverT := TotalTemperatureRatio(m, gamma)
	backT := MachFromTotalTemperatureRatio(t0OverT, gamma)
	assertClose(t, backT, m, 1e-9, "Mach recovered from T0/T")
}

// TestComputeLimits checks the weak and strong limits computed for a
// given gamma: the weak ratios are one and the strong values match the
// closed forms.
func TestComputeLimits(t *testing.T) {
	lim := ComputeLimits(1.4)
	if math.Abs(lim.WeakM2-1) > 1e-3 {
		t.Errorf("weak M2 = %g, want ~1", lim.WeakM2)
	}
	assertClose(t, lim.StrongM2, AsymptoticM2(1.4), 1e-12, "strong M2")
	assertClose(t, lim.StrongDensityRatio, 6.0, 1e-12, "strong density ratio")
	assertClose(t, lim.StrongPressureCoefficient, 2.8/2.4, 1e-12, "strong pressure coefficient")
}

// TestStrongPressureApprox checks that the strong shock pressure
// approximation approaches the exact value as M1 grows.
func TestStrongPressureApprox(t *testing.T) {
	lim := ComputeLimits(1.4)
	exact10, approx10, dev10 := lim.CheckStrongPressureApprox(10)
	if dev10 >= 1e-1 {
		t.Errorf("deviation at M1=10 = %g, want below 0.1 (exact %g, approx %g)", dev10, exact10, approx10)
	}
	exact100, approx100, dev100 := lim.CheckStrongPressureApprox(100)
	if dev100 >= 1e-3 {
		t.Errorf("deviation at M1=100 = %g, want below 1e-3 (exact %g, approx %g)", dev100, exact100, approx100)
	}
}

// TestVerifyResultPasses checks that a correctly computed shock result
// reports no violations.
func TestVerifyResultPasses(t *testing.T) {
	res, err := Solve(2.0, 1.4, Options{Pressure: 101325, Temperature: 288.15, R: 287.05, UseState: true})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if vs := VerifyResult(res); len(vs) != 0 {
		t.Errorf("VerifyResult found violations: %v", vs)
	}
}

// TestVerifyResultDetectsCompressionViolation checks that the verifier
// flags a result whose density ratio is below one, i.e. a result that
// would describe an expansion instead of a shock.
func TestVerifyResultDetectsCompressionViolation(t *testing.T) {
	res, err := Solve(2.0, 1.4, Options{})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	res.Ratios.DensityRatio = 0.9
	vs := VerifyResult(res)
	found := false
	for _, v := range vs {
		if v.What == "rho2/rho1" {
			found = true
		}
	}
	if !found {
		t.Errorf("VerifyResult did not flag rho2/rho1 = %v, want violation", res.Ratios.DensityRatio)
	}
}
