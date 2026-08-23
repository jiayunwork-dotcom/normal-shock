package cli

import (
	"fmt"
	"io"

	"normal-shock/internal/flow"
	"normal-shock/internal/model"
)

// Override records a command line value that took precedence over the
// corresponding field of the case file.
type Override struct {
	// Field is the name of the overridden case field.
	Field string
	// Value is the value applied.
	Value float64
}

// Report bundles a case with the shock result computed for it, ready
// to be rendered as text or JSON.
type Report struct {
	// Case is the validated input case.
	Case model.Case
	// Result is the solver output.
	Result flow.JumpResult
	// Overrides lists the command line values that replaced case
	// fields, in the order the flags appeared.
	Overrides []Override
}

// ApplyOverrides copies the command line values into the case so the
// rendered report reflects what was actually computed.
func ApplyOverrides(c model.Case, ov []Override) model.Case {
	for _, o := range ov {
		switch o.Field {
		case "p1":
			c.P1 = o.Value
			c.HasP1 = true
		case "T1":
			c.T1 = o.Value
			c.HasT1 = true
		case "R":
			c.R = o.Value
			c.HasR = true
		}
	}
	return c
}

// NewReport solves the case and wraps the result. The overrides have
// already been folded into the case by the caller.
func NewReport(c model.Case) (Report, error) {
	res, err := flow.Solve(c.M1, c.Gamma, c.FlowOptions())
	if err != nil {
		return Report{}, err
	}
	res = flow.AcceptJump(res)
	return Report{Case: c, Result: res}, nil
}

// Write renders the report to out. A nil json flag produces the text
// table; otherwise the output is a JSON object.
func (r Report) Write(out io.Writer, asJSON bool) error {
	var err error
	if asJSON {
		_, err = io.WriteString(out, RenderJSON(r))
	} else {
		_, err = io.WriteString(out, RenderText(r))
	}
	if err != nil {
		return fmt.Errorf("write output: %v", err)
	}
	return nil
}
