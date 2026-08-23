// Command normal-shock computes the Rankine-Hugoniot relations across a
// stationary normal shock wave. Given an upstream Mach number M1 and the
// ratio of specific heats gamma, it prints the downstream Mach number M2,
// the density, pressure and temperature ratios, and the total pressure
// loss. When the input case also carries an upstream static pressure and
// temperature, the full dimensional state on both sides of the shock is
// reported as well.
package main

import (
	"fmt"
	"os"

	"normal-shock/internal/cli"
)

const usage = `normal-shock: Rankine-Hugoniot normal shock solver.

Given an upstream Mach number M1 > 1 and the ratio of specific heats
gamma > 1, print the downstream Mach number M2, the density ratio
rho2/rho1, the static pressure ratio p2/p1, the temperature ratio
T2/T1 and the total pressure ratio p02/p01 across the shock. When the
case file also provides an upstream pressure p1 and temperature T1
(in Pa and K), the dimensional state (sound speed, velocity, density,
stagnation pressure and temperature) on both sides is printed too.

The shock is a discontinuity: M2 < 1, p2 > p1 and T2 > T1, while the
total pressure drops (p02 < p01) and the total temperature is
conserved (T02 = T01). Subsonic or non-positive inputs are rejected.

usage:
  normal-shock jump <case.json> [flags]
  normal-shock checks <case.json>
  normal-shock help

flags for jump:
  -json       print the result as JSON instead of a text table
  -p <Pa>     override the upstream static pressure from the case file
  -T <K>      override the upstream static temperature from the case file
  -R <J/kgK>  override the specific gas constant (default 287.05)

The case JSON has the form {"name": "...", "M1": 2.0, "gamma": 1.4}
with optional "p1", "T1" and "R" fields. Illegal input, missing files
and failed cross-rule checks are reported on stderr and the command
exits non-zero.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "jump":
		err = cli.RunJump(os.Stdout, os.Stderr, os.Args[2:])
	case "checks":
		err = cli.RunChecks(os.Stdout, os.Stderr, os.Args[2:])
	case "help", "-h", "--help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "normal-shock: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "normal-shock: %v\n", err)
		os.Exit(1)
	}
}
