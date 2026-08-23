package cli

import (
	"fmt"
	"io"
	"strings"

	"normal-shock/internal/flow"
	"normal-shock/internal/model"
)

// RunJump executes the jump subcommand: it loads a case file, applies
// the command line overrides, solves the Rankine-Hugoniot relations and
// writes the report. Any failure is returned as an error so the process
// exits non-zero with a plain message on stderr.
func RunJump(out, errOut io.Writer, args []string) error {
	fl, path, err := parseJumpArgs(args)
	if err != nil {
		if IsHelpRequested(err) {
			fmt.Fprint(out, jumpUsage)
			return nil
		}
		return err
	}
	c, err := model.LoadCase(path)
	if err != nil {
		return err
	}
	ov := fl.overrides()
	c = ApplyOverrides(c, ov)
	if err := model.Validate(c); err != nil {
		return err
	}
	rep, err := NewReport(c)
	if err != nil {
		return err
	}
	rep.Overrides = ov
	return rep.Write(out, fl.asJSON)
}

// RunChecks executes the checks subcommand: it loads a case file and
// runs the cross-rule suite from the specification against it. When any
// rule fails the command returns an error (and therefore exits non-zero)
// so the failure is visible instead of being silently ignored.
func RunChecks(out, errOut io.Writer, args []string) error {
	path, err := parseChecksArgs(args)
	if err != nil {
		if IsHelpRequested(err) {
			fmt.Fprint(out, checksUsage)
			return nil
		}
		return err
	}
	c, err := model.LoadCase(path)
	if err != nil {
		return err
	}
	res, err := flow.Solve(c.M1, c.Gamma, c.FlowOptions())
	if err != nil {
		return err
	}
	rep := flow.RunCrossChecksState(res)
	rep = flushCheckReport(rep)
	if _, err := io.WriteString(out, RenderChecks(rep, c)); err != nil {
		return err
	}
	if !rep.AllPass() {
		return fmt.Errorf("cross-rule checks failed: %s", strings.Join(rep.Failed(), ", "))
	}
	return nil
}
