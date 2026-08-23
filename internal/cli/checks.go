package cli

import (
	"fmt"
	"strings"

	"normal-shock/internal/flow"
	"normal-shock/internal/model"
)

// parseChecksArgs parses the argument list of the checks subcommand. It
// accepts exactly one positional argument: the case file.
func parseChecksArgs(args []string) (string, error) {
	var pos []string
	for _, a := range args {
		switch a {
		case "-h", "--help":
			return "", errHelpRequested
		default:
			if len(a) > 0 && a[0] == '-' {
				return "", invalidArgs(fmt.Sprintf("unknown flag %q", a))
			}
			pos = append(pos, a)
		}
	}
	if len(pos) != 1 {
		return "", invalidArgs("checks needs exactly one case JSON file")
	}
	return pos[0], nil
}

// RenderChecks formats the cross-rule report as a text table. Each rule
// is printed with a PASS/FAIL mark and the measured value.
func RenderChecks(rep flow.CheckReport, c model.Case) string {
	var b strings.Builder
	b.WriteString(c.Summary())
	b.WriteString("\ncross-rule checks\n")
	for _, r := range rep.Rules {
		mark := "PASS"
		if !r.Passed {
			mark = "FAIL"
		}
		fmt.Fprintf(&b, "  [%s] %-32s %s\n", mark, r.Name, r.Detail)
	}
	total := 0
	for _, r := range rep.Rules {
		if r.Passed {
			total++
		}
	}
	fmt.Fprintf(&b, "%d/%d rules passed\n", total, len(rep.Rules))
	return b.String()
}
