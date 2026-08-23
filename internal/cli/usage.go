package cli

// jumpUsage is the per-subcommand help printed by `normal-shock jump
// -h`. The top level usage lives in main.go.
const jumpUsage = `normal-shock jump: Rankine-Hugoniot normal shock solver.

usage:
  normal-shock jump <case.json> [flags]

The case JSON has the form:
  {"name": "...", "M1": 2.0, "gamma": 1.4}
with optional "p1" (Pa), "T1" (K) and "R" (J/(kg K)) fields. A case
with p1 and T1 reports the full dimensional state on both sides of
the shock; without them only the dimensionless ratios are printed.

flags:
  -json       print the result as JSON
  -p <Pa>     override the upstream static pressure
  -T <K>      override the upstream static temperature
  -R <J/kgK>  override the specific gas constant (default 287.05)
`

// checksUsage is the per-subcommand help printed by `normal-shock
// checks -h`.
const checksUsage = `normal-shock checks: cross-rule self check for one shock.

usage:
  normal-shock checks <case.json>

Runs the specification's cross rules (M2 < 1, compression, total
pressure loss, total temperature invariance, mass flux conservation,
weak and strong shock limits, density ratio bound, non-isentropic
jump and entropy rise) against the shock defined by the case file and
reports each rule as PASS or FAIL. Any FAIL exits non-zero.
`
