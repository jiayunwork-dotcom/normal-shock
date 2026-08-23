package flow

import (
	"math"
	"strconv"
	"testing"
)

// closeEnough is the relative tolerance used across the physics tests.
// The closed forms are exact arithmetic, so the solver output should
// agree with the hand-computed table values to floating point noise.
const closeEnough = 1e-9

// assertClose fails the test when got differs from want by more than
// tol in absolute value. The message names both sides.
func assertClose(t *testing.T, got, want, tol float64, what string) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %.12f, want %.12f (diff %.3e > %.0e)", what, got, want, math.Abs(got-want), tol)
	}
}

// TestDownstreamMachClosedForm checks the M2 formula against the
// closed-form value for M1 = 2, gamma = 1.4. The exact answer is
// 1/sqrt(3).
func TestDownstreamMachClosedForm(t *testing.T) {
	got := DownstreamMach(2.0, 1.4)
	want := 1 / math.Sqrt(3)
	assertClose(t, got, want, closeEnough, "M2 at M1=2, gamma=1.4")
}

// TestDownstreamMachSubsonicAcrossRange checks that M2 stays below one
// for a sweep of supersonic upstream Mach numbers.
func TestDownstreamMachSubsonicAcrossRange(t *testing.T) {
	for _, m1 := range []float64{1.01, 1.2, 1.5, 2.0, 3.0, 5.0, 10.0} {
		m2 := DownstreamMach(m1, 1.4)
		if m2 >= 1 {
			t.Errorf("M2 at M1=%g = %g, want < 1", m1, m2)
		}
	}
}

// TestDensityRatioClosedForm checks the density ratio against the
// table value rho2/rho1 = 8/3 for M1 = 2, gamma = 1.4.
func TestDensityRatioClosedForm(t *testing.T) {
	got := DensityRatio(2.0, 1.4)
	want := 8.0 / 3.0
	assertClose(t, got, want, closeEnough, "rho2/rho1 at M1=2, gamma=1.4")
}

// TestPressureRatioClosedForm checks the pressure ratio against the
// table value p2/p1 = 4.5 for M1 = 2, gamma = 1.4.
func TestPressureRatioClosedForm(t *testing.T) {
	got := PressureRatio(2.0, 1.4)
	want := 4.5
	assertClose(t, got, want, closeEnough, "p2/p1 at M1=2, gamma=1.4")
}

// TestTemperatureRatioClosedForm checks the temperature ratio against
// the table value T2/T1 = 1.6875 for M1 = 2, gamma = 1.4.
func TestTemperatureRatioClosedForm(t *testing.T) {
	got := TemperatureRatio(2.0, 1.4)
	want := 1.6875
	assertClose(t, got, want, closeEnough, "T2/T1 at M1=2, gamma=1.4")
}

// TestVelocityRatioInverseDensity checks that u2/u1 equals the inverse
// of the density ratio, i.e. that continuity holds.
func TestVelocityRatioInverseDensity(t *testing.T) {
	m1 := 2.5
	gamma := 1.3
	vr := VelocityRatio(m1, gamma)
	dr := DensityRatio(m1, gamma)
	assertClose(t, vr*dr, 1, closeEnough, "u2/u1 * rho2/rho1")
}

// TestTotalPressureRatioAcrossShock checks p02/p01 for M1 = 2, gamma =
// 1.4 against the value implied by the table ratios.
func TestTotalPressureRatioAcrossShock(t *testing.T) {
	got := TotalPressureRatioAcrossShock(2.0, 1.4)
	// p02/p01 = (p2/p1) * (p02/p2) / (p01/p1)
	p01OverP1 := TotalPressureRatio(2.0, 1.4)
	p02OverP2 := TotalPressureRatio(DownstreamMach(2.0, 1.4), 1.4)
	want := 4.5 * p02OverP2 / p01OverP1
	assertClose(t, got, want, closeEnough, "p02/p01 at M1=2")
	if got >= 1 {
		t.Errorf("p02/p01 = %g, want < 1", got)
	}
}

// TestTotalTemperatureInvariant checks that the total temperature is
// conserved across the shock: T02/T1 must equal T01/T1, or equivalently
// T2/T1 * (T0/T2) = T0/T1.
func TestTotalTemperatureInvariant(t *testing.T) {
	for _, m1 := range []float64{1.2, 2.0, 3.5} {
		tr := TemperatureRatio(m1, 1.4)
		t02OverT1 := tr * TotalTemperatureRatio(DownstreamMach(m1, 1.4), 1.4)
		t01OverT1 := TotalTemperatureRatio(m1, 1.4)
		assertClose(t, t02OverT1/t01OverT1, 1, 1e-12, "T02/T01 at M1="+strconv.FormatFloat(m1, 'f', -1, 64))
	}
}

// TestEntropyRisePositive checks that the entropy rise is positive and
// that both evaluation routes agree.
func TestEntropyRisePositive(t *testing.T) {
	for _, m1 := range []float64{1.1, 2.0, 4.0} {
		pr := TotalPressureRatioAcrossShock(m1, 1.4)
		ds := EntropyRise(pr)
		if ds <= 0 {
			t.Errorf("entropy rise at M1=%g = %g, want > 0", m1, ds)
		}
		alt := EntropyRiseFromRatios(m1, 1.4)
		assertClose(t, ds, alt, 1e-9, "(s2-s1)/R at M1="+strconv.FormatFloat(m1, 'f', -1, 64))
	}
}

// TestStagnationRelationsAir checks the isentropic stagnation ratios
// for air at M1 = 2: T0/T = 1.8 and p0/p = 1.8^3.5.
func TestStagnationRelationsAir(t *testing.T) {
	assertClose(t, TotalTemperatureRatio(2.0, 1.4), 1.8, closeEnough, "T0/T at M1=2")
	assertClose(t, TotalPressureRatio(2.0, 1.4), math.Pow(1.8, 3.5), 1e-9, "p0/p at M1=2")
}

// TestSoundSpeedAir checks a = sqrt(gamma R T) for air at 288.15 K.
func TestSoundSpeedAir(t *testing.T) {
	a := SoundSpeed(1.4, 287.05, 288.15)
	want := math.Sqrt(1.4 * 287.05 * 288.15)
	assertClose(t, a, want, closeEnough, "a at 288.15 K")
}

// TestDimensionalMassFluxConservation checks the dimensional mass flux
// computed from FlowState on both sides of the shock for a case with a
// static state.
func TestDimensionalMassFluxConservation(t *testing.T) {
	res, err := Solve(2.0, 1.4, Options{Pressure: 101325, Temperature: 288.15, R: 287.05, UseState: true})
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	mu1 := res.Upstream.MassFlux()
	mu2 := res.Downstream.MassFlux()
	if math.Abs(mu1-mu2)/mu1 > 1e-9 {
		t.Errorf("mass flux mu1 = %g, mu2 = %g, want equal", mu1, mu2)
	}
}
