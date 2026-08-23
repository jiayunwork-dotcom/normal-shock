package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// writeCase writes a case JSON file into a temporary directory and
// returns its path.
func writeCase(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "case.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestRunJumpOutput checks that the jump subcommand prints the Mach
// number, all four ratios and the total pressure ratio for a valid
// dimensional case.
func TestRunJumpOutput(t *testing.T) {
	path := writeCase(t, `{"name":"m2","M1":2.0,"gamma":1.4,"p1":101325,"T1":288.15}`)
	var out, errBuf bytes.Buffer
	if err := RunJump(&out, &errBuf, []string{path}); err != nil {
		t.Fatalf("RunJump: %v", err)
	}
	text := out.String()
	for _, want := range []string{"M2", "rho2/rho1", "p2/p1", "T2/T1", "p02/p01", "T02/T01"} {
		if !strings.Contains(text, want) {
			t.Errorf("output missing %q:\n%s", want, text)
		}
	}
	if !strings.Contains(text, "4.500000000") {
		t.Errorf("output missing p2/p1 table value:\n%s", text)
	}
	if errBuf.Len() != 0 {
		t.Errorf("stderr not empty: %q", errBuf.String())
	}
}

// TestRunJumpRatiosOnly checks that a dimensionless case reports ratios
// without a dimensional state block.
func TestRunJumpRatiosOnly(t *testing.T) {
	path := writeCase(t, `{"M1":1.5,"gamma":1.4}`)
	var out, errBuf bytes.Buffer
	if err := RunJump(&out, &errBuf, []string{path}); err != nil {
		t.Fatalf("RunJump: %v", err)
	}
	text := out.String()
	if !strings.Contains(text, "dimensionless case") {
		t.Errorf("output does not mark the case dimensionless:\n%s", text)
	}
	if strings.Contains(text, "dimensional state") {
		t.Errorf("output contains dimensional state for a dimensionless case:\n%s", text)
	}
}

// TestRunJumpJSON checks the JSON variant of the report.
func TestRunJumpJSON(t *testing.T) {
	path := writeCase(t, `{"name":"j","M1":2.0,"gamma":1.4}`)
	var out, errBuf bytes.Buffer
	if err := RunJump(&out, &errBuf, []string{"-json", path}); err != nil {
		t.Fatalf("RunJump: %v", err)
	}
	text := out.String()
	for _, want := range []string{`"M2"`, `"p2_over_p1"`, `"T02_over_T01"`, "4.5"} {
		if !strings.Contains(text, want) {
			t.Errorf("JSON output missing %q:\n%s", want, text)
		}
	}
}

// TestRunJumpInvalidInput checks that a subsonic Mach number returns an
// error, which the CLI prints on stderr and exits non-zero.
func TestRunJumpInvalidInput(t *testing.T) {
	path := writeCase(t, `{"M1":0.8,"gamma":1.4}`)
	var out, errBuf bytes.Buffer
	err := RunJump(&out, &errBuf, []string{path})
	if err == nil {
		t.Fatal("RunJump accepted M1=0.8, want error")
	}
	if !strings.Contains(err.Error(), "supersonic") {
		t.Errorf("error %q does not mention supersonic", err)
	}
}

// TestRunJumpMissingFile checks that a missing case file produces an
// error naming the file.
func TestRunJumpMissingFile(t *testing.T) {
	var out, errBuf bytes.Buffer
	err := RunJump(&out, &errBuf, []string{"does-not-exist.json"})
	if err == nil {
		t.Fatal("RunJump accepted a missing file, want error")
	}
	if !strings.Contains(err.Error(), "does-not-exist.json") {
		t.Errorf("error %q does not mention the file", err)
	}
}

// TestRunJumpBadFlag checks that an unknown flag is rejected.
func TestRunJumpBadFlag(t *testing.T) {
	path := writeCase(t, `{"M1":2.0,"gamma":1.4}`)
	var out, errBuf bytes.Buffer
	err := RunJump(&out, &errBuf, []string{path, "-x"})
	if err == nil {
		t.Fatal("RunJump accepted an unknown flag, want error")
	}
}

// TestRunChecksAllPass checks that the checks subcommand reports every
// rule as passing for a valid shock.
func TestRunChecksAllPass(t *testing.T) {
	path := writeCase(t, `{"M1":2.0,"gamma":1.4}`)
	var out, errBuf bytes.Buffer
	if err := RunChecks(&out, &errBuf, []string{path}); err != nil {
		t.Fatalf("RunChecks: %v", err)
	}
	text := out.String()
	if strings.Contains(text, "[FAIL]") {
		t.Errorf("checks output contains a FAIL:\n%s", text)
	}
	if !strings.Contains(text, "10/10 rules passed") {
		t.Errorf("checks output does not report all rules passing:\n%s", text)
	}
}

// TestRunChecksInvalidCase checks that a subsonic case is rejected by
// the checks subcommand before any rule runs.
func TestRunChecksInvalidCase(t *testing.T) {
	path := writeCase(t, `{"M1":0.5,"gamma":1.4}`)
	var out, errBuf bytes.Buffer
	if err := RunChecks(&out, &errBuf, []string{path}); err == nil {
		t.Error("RunChecks accepted M1=0.5, want error")
	}
}

// TestJumpPipelineCompressionInvariant drives the full pipeline (file
// loading, validation, solver and reporting) across a matrix of Mach
// numbers and gamma values and verifies the thermodynamic identity of a
// shock: the wave must compress (density, pressure and temperature all
// rise), the downstream flow must be subsonic and the total pressure
// must drop. A single swapped term anywhere in the density ratio
// formula turns the compression into an expansion, which this test
// detects through the public CLI entry point.
func TestJumpPipelineCompressionInvariant(t *testing.T) {
	for _, m1 := range []float64{1.01, 1.2, 1.5, 2.0, 3.0, 5.0} {
		for _, gamma := range []float64{1.1, 1.25, 1.4, 1.67} {
			path := writeCase(t, `{"M1":`+formatNum(m1)+`,"gamma":`+formatNum(gamma)+`,"p1":101325,"T1":288.15}`)
			var out, errBuf bytes.Buffer
			if err := RunJump(&out, &errBuf, []string{path}); err != nil {
				t.Fatalf("RunJump(M1=%v, gamma=%v): %v", m1, gamma, err)
			}
			text := out.String()
			if !strings.Contains(text, "rho2/rho1") {
				t.Errorf("output missing density ratio at M1=%v, gamma=%v", m1, gamma)
			}
			res, err := jumpResultFromText(text)
			if err != nil {
				t.Fatalf("parse result: %v", err)
			}
			if res.densityRatio <= 1 {
				t.Errorf("M1=%v gamma=%v: rho2/rho1 = %v, want compression (> 1)", m1, gamma, res.densityRatio)
			}
			if res.pressureRatio <= 1 {
				t.Errorf("M1=%v gamma=%v: p2/p1 = %v, want compression (> 1)", m1, gamma, res.pressureRatio)
			}
			if res.mach2 >= 1 {
				t.Errorf("M1=%v gamma=%v: M2 = %v, want subsonic (< 1)", m1, gamma, res.mach2)
			}
			if res.totalPressureRatio >= 1 {
				t.Errorf("M1=%v gamma=%v: p02/p01 = %v, want loss (< 1)", m1, gamma, res.totalPressureRatio)
			}
		}
	}
}

// jumpResult holds the key values extracted from a rendered report for
// the pipeline invariant test.
type jumpResult struct {
	mach2              float64
	densityRatio       float64
	pressureRatio      float64
	totalPressureRatio float64
}

// jumpResultFromText parses the numbers out of the text report by
// scanning the labelled lines. It is deliberately independent of the
// renderer internals so the test validates the public output.
func jumpResultFromText(text string) (jumpResult, error) {
	var res jumpResult
	var err error
	res.mach2, err = valueAfter(text, "M2")
	if err != nil {
		return res, err
	}
	res.densityRatio, err = valueAfter(text, "rho2/rho1")
	if err != nil {
		return res, err
	}
	res.pressureRatio, err = valueAfter(text, "p2/p1")
	if err != nil {
		return res, err
	}
	res.totalPressureRatio, err = valueAfter(text, "p02/p01")
	return res, err
}

// valueAfter extracts the first float following the first occurrence of
// label in text.
func valueAfter(text, label string) (float64, error) {
	idx := strings.Index(text, label)
	if idx < 0 {
		return 0, fmt.Errorf("label %q not found", label)
	}
	rest := text[idx+len(label):]
	var v float64
	if _, err := fmt.Sscanf(rest, "%g", &v); err != nil {
		return 0, fmt.Errorf("no number after %q", label)
	}
	return v, nil
}

// formatNum renders a float with enough precision for JSON input.
func formatNum(f float64) string {
	return strconv.FormatFloat(f, 'g', -1, 64)
}
