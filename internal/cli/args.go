package cli

import (
	"fmt"
	"strconv"
)

// jumpFlags holds the parsed command line options for the jump
// subcommand. Every field is optional; the case file decides what the
// solver computes unless a flag overrides it.
type jumpFlags struct {
	// asJSON switches the report to JSON.
	asJSON bool
	// p1 overrides the upstream static pressure.
	p1 *float64
	// t1 overrides the upstream static temperature.
	t1 *float64
	// r overrides the specific gas constant.
	r *float64
}

// parseJumpArgs parses the argument list of the jump subcommand. Flags
// may appear before or after the case file path. Exactly one positional
// argument (the case file) is required.
func parseJumpArgs(args []string) (jumpFlags, string, error) {
	var fl jumpFlags
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "-json", "--json":
			fl.asJSON = true
		case "-p", "--p1":
			v, err := flagValue(args, &i, a)
			if err != nil {
				return fl, "", err
			}
			fl.p1 = &v
		case "-T", "--T1":
			v, err := flagValue(args, &i, a)
			if err != nil {
				return fl, "", err
			}
			fl.t1 = &v
		case "-R", "--R":
			v, err := flagValue(args, &i, a)
			if err != nil {
				return fl, "", err
			}
			fl.r = &v
		case "-h", "--help":
			return fl, "", errHelpRequested
		default:
			if len(a) > 0 && a[0] == '-' {
				return fl, "", invalidArgs(fmt.Sprintf("unknown flag %q", a))
			}
			pos = append(pos, a)
		}
	}
	if len(pos) != 1 {
		return fl, "", invalidArgs("jump needs exactly one case JSON file")
	}
	return fl, pos[0], nil
}

// flagValue consumes the value of a numeric flag. It advances the
// argument index past the consumed token so the loop does not treat
// the value as a positional argument.
func flagValue(args []string, i *int, name string) (float64, error) {
	if *i+1 >= len(args) {
		return 0, invalidArgs(fmt.Sprintf("flag %s needs a numeric value", name))
	}
	*i++
	v, err := strconv.ParseFloat(args[*i], 64)
	if err != nil {
		return 0, invalidArgs(fmt.Sprintf("flag %s: value %q is not a number", name, args[*i]))
	}
	return v, nil
}

// overrides converts the parsed flags into the override list used to
// amend the case before solving. The order of the list matches the
// order the flags were defined, which keeps the rendered report stable.
func (f jumpFlags) overrides() []Override {
	var ov []Override
	if f.p1 != nil {
		ov = append(ov, Override{Field: "p1", Value: *f.p1})
	}
	if f.t1 != nil {
		ov = append(ov, Override{Field: "T1", Value: *f.t1})
	}
	if f.r != nil {
		ov = append(ov, Override{Field: "R", Value: *f.r})
	}
	return ov
}
