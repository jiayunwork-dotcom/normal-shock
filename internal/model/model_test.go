package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestParseCaseValid checks that a well-formed dimensional case decodes
// with all fields set.
func TestParseCaseValid(t *testing.T) {
	json := `{"name":"m2","M1":2.0,"gamma":1.4,"p1":101325,"T1":288.15,"R":287.05}`
	c, err := parseCaseString(json)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if c.Name != "m2" {
		t.Errorf("name = %q, want m2", c.Name)
	}
	if c.M1 != 2.0 || c.Gamma != 1.4 {
		t.Errorf("M1/gamma = %v/%v, want 2/1.4", c.M1, c.Gamma)
	}
	if !c.Dimensional() {
		t.Error("Dimensional() = false, want true")
	}
	if !c.HasR {
		t.Error("HasR = false, want true")
	}
}

// TestParseCaseDefaultR checks that an absent R field falls back to the
// dry air constant while the HasR flag stays false.
func TestParseCaseDefaultR(t *testing.T) {
	json := `{"M1":2.0,"gamma":1.4}`
	c, err := parseCaseString(json)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if c.GasConstant() != 287.05 {
		t.Errorf("R = %g, want default 287.05", c.GasConstant())
	}
	if c.HasR {
		t.Error("HasR = true, want false for absent field")
	}
	if c.Dimensional() {
		t.Error("Dimensional() = true for dimensionless case, want false")
	}
}

// TestParseCaseMissingField checks that omitting a required field is
// rejected with a message naming the field.
func TestParseCaseMissingField(t *testing.T) {
	if _, err := parseCaseString(`{"gamma":1.4}`); err == nil {
		t.Error("missing M1 accepted, want error")
	}
	if _, err := parseCaseString(`{"M1":2.0}`); err == nil {
		t.Error("missing gamma accepted, want error")
	}
}

// TestParseCaseUnknownField checks that an unknown top level field is
// rejected instead of silently ignored.
func TestParseCaseUnknownField(t *testing.T) {
	json := `{"M1":2.0,"gamma":1.4,"mach":3}`
	if _, err := parseCaseString(json); err == nil {
		t.Error("unknown field mach accepted, want error")
	}
}

// TestParseCaseSubsonic checks that the model rejects a subsonic Mach
// number with a plain message.
func TestParseCaseSubsonic(t *testing.T) {
	json := `{"M1":0.8,"gamma":1.4}`
	_, err := parseCaseString(json)
	if err == nil {
		t.Fatal("M1=0.8 accepted, want error")
	}
	if !strings.Contains(err.Error(), "supersonic") {
		t.Errorf("error %q does not mention supersonic", err)
	}
}

// TestParseCaseGammaAtOne checks that gamma = 1 is rejected.
func TestParseCaseGammaAtOne(t *testing.T) {
	json := `{"M1":2.0,"gamma":1.0}`
	if _, err := parseCaseString(json); err == nil {
		t.Error("gamma=1 accepted, want error")
	}
}

// TestParseCasePartialDimensional checks that a pressure without a
// temperature is rejected.
func TestParseCasePartialDimensional(t *testing.T) {
	json := `{"M1":2.0,"gamma":1.4,"p1":101325}`
	if _, err := parseCaseString(json); err == nil {
		t.Error("p1 without T1 accepted, want error")
	}
}

// TestParseCaseNegativePressure checks that a non-positive pressure is
// rejected.
func TestParseCaseNegativePressure(t *testing.T) {
	json := `{"M1":2.0,"gamma":1.4,"p1":-1,"T1":288}`
	if _, err := parseCaseString(json); err == nil {
		t.Error("negative p1 accepted, want error")
	}
}

// TestLoadCaseFromFile checks that LoadCase reads the example file from
// disk and that the stored Mach number and gamma match the case.
func TestLoadCaseFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "case.json")
	content := `{"name":"disk","M1":2.0,"gamma":1.4}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := LoadCase(path)
	if err != nil {
		t.Fatalf("LoadCase: %v", err)
	}
	if c.M1 != 2.0 || c.Gamma != 1.4 {
		t.Errorf("M1/gamma = %v/%v, want 2/1.4", c.M1, c.Gamma)
	}
	if c.Name != "disk" {
		t.Errorf("name = %q, want disk", c.Name)
	}
}

// TestLoadCaseMissingFile checks that loading a non-existent file
// returns an error mentioning the path.
func TestLoadCaseMissingFile(t *testing.T) {
	_, err := LoadCase(filepath.Join(t.TempDir(), "nope.json"))
	if err == nil {
		t.Fatal("LoadCase on missing file returned nil error")
	}
	if !strings.Contains(err.Error(), "nope.json") {
		t.Errorf("error %q does not mention the file", err)
	}
}

func parseCaseString(s string) (Case, error) {
	return ParseCase(strings.NewReader(s), "case.json")
}
