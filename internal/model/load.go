package model

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"normal-shock/internal/flow"
)

// caseJSON is the wire form of a case file. The optional fields use
// pointers so a missing key can be told apart from a zero value, and
// unknown fields are rejected so a mistyped key cannot silently change
// the problem.
type caseJSON struct {
	Name  string   `json:"name"`
	M1    *float64 `json:"M1"`
	Gamma *float64 `json:"gamma"`
	P1    *float64 `json:"p1"`
	T1    *float64 `json:"T1"`
	R     *float64 `json:"R"`
}

// LoadCase reads a case file from disk and parses it into a validated
// Case. Any parse or validation failure is returned as an error with a
// plain text message suitable for stderr.
func LoadCase(path string) (Case, error) {
	f, err := os.Open(path)
	if err != nil {
		return Case{}, fmt.Errorf("cannot open %s: %v", path, err)
	}
	defer f.Close()
	return ParseCase(f, path)
}

// ParseCase decodes a case from a reader and applies the validation
// rules. The path is only used to label errors so messages point at
// the offending file.
func ParseCase(r io.Reader, path string) (Case, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var raw caseJSON
	if err := dec.Decode(&raw); err != nil {
		return Case{}, fmt.Errorf("%s: invalid JSON: %v", path, err)
	}
	return caseFromJSON(raw, path)
}

// caseFromJSON converts the wire form into a validated Case. The
// mandatory Mach number and gamma are required; the dimensional fields
// are optional but must come in pairs.
func caseFromJSON(raw caseJSON, path string) (Case, error) {
	if raw.M1 == nil {
		return Case{}, fmt.Errorf("%s: missing required field \"M1\"", path)
	}
	if raw.Gamma == nil {
		return Case{}, fmt.Errorf("%s: missing required field \"gamma\"", path)
	}
	c := Case{
		Name:  raw.Name,
		M1:    *raw.M1,
		Gamma: *raw.Gamma,
	}
	if raw.P1 != nil {
		c.P1 = *raw.P1
		c.HasP1 = true
	}
	if raw.T1 != nil {
		c.T1 = *raw.T1
		c.HasT1 = true
	}
	if raw.R != nil {
		c.R = *raw.R
		c.HasR = true
	}
	if err := Validate(c); err != nil {
		return Case{}, fmt.Errorf("%s: %v", path, err)
	}
	ApplyDefaultR(&c)
	return c, nil
}

// Validate checks every constraint a case must satisfy. The Mach
// number must be supersonic, gamma must exceed one, the optional
// pressure and temperature must be positive, and the dimensional
// fields must be provided together.
func Validate(c Case) error {
	v := flow.NewValidator()
	if err := v.ValidatePair(c.M1, c.Gamma); err != nil {
		return err
	}
	if c.HasP1 != c.HasT1 {
		return fmt.Errorf("dimensional state requires both \"p1\" and \"T1\", got p1=%v T1=%v", c.HasP1, c.HasT1)
	}
	if c.HasP1 {
		if err := v.ValidateStaticPressure(c.P1); err != nil {
			return err
		}
		if err := v.ValidateStaticTemperature(c.T1); err != nil {
			return err
		}
	}
	if c.HasR {
		if err := v.ValidateGasConstant(c.R); err != nil {
			return err
		}
	}
	return nil
}

// FlowOptions converts the case into the options expected by the flow
// solver. Only a dimensional case carries pressure and temperature.
func (c Case) FlowOptions() flow.Options {
	opts := flow.Options{R: c.GasConstant(), UseState: c.Dimensional()}
	if c.Dimensional() {
		opts.Pressure = c.P1
		opts.Temperature = c.T1
	}
	return opts
}
