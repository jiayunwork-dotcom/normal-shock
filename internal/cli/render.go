package cli

import (
	"fmt"
	"strings"

	"normal-shock/internal/flow"
)

// RenderText formats the jump report as a text table. The first block
// lists the dimensionless ratios; when the case is dimensional a second
// block lists the static and stagnation values on both sides of the
// shock.
func RenderText(r Report) string {
	var b strings.Builder
	b.WriteString(r.Case.Summary())
	b.WriteString("\n")
	if len(r.Overrides) > 0 {
		b.WriteString("overrides: ")
		for i, o := range r.Overrides {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%s = %g", o.Field, o.Value)
		}
		b.WriteString("\n")
	}
	b.WriteString("normal shock (Rankine-Hugoniot)\n")
	res := r.Result
	fmt.Fprintf(&b, "  %-24s %.9f\n", "M2", res.Ratios.M2)
	fmt.Fprintf(&b, "  %-24s %.9f\n", "rho2/rho1", res.Ratios.DensityRatio)
	fmt.Fprintf(&b, "  %-24s %.9f\n", "p2/p1", res.Ratios.PressureRatio)
	fmt.Fprintf(&b, "  %-24s %.9f\n", "T2/T1", res.Ratios.TemperatureRatio)
	fmt.Fprintf(&b, "  %-24s %.9f\n", "p02/p01", res.TotalPressureRatio)
	fmt.Fprintf(&b, "  %-24s %.9f\n", "T02/T01", res.TotalTemperatureRatio)
	fmt.Fprintf(&b, "  %-24s %.9f\n", "(s2-s1)/R", res.EntropyRise)
	if !res.HasState {
		b.WriteString("(dimensionless case: no static state given)\n")
		return b.String()
	}
	renderStateBlock(&b, res.Upstream, res.Downstream)
	return b.String()
}

// renderStateBlock prints the dimensional state on both sides of the
// shock as side by side columns.
func renderStateBlock(b *strings.Builder, up, down flow.FlowState) {
	fmt.Fprintf(b, "dimensional state (station 1 -> station 2)\n")
	fmt.Fprintf(b, "  %-24s %12.4f %12.4f %s\n", "static pressure p", up.Pressure, down.Pressure, "Pa")
	fmt.Fprintf(b, "  %-24s %12.4f %12.4f %s\n", "static temperature T", up.Temperature, down.Temperature, "K")
	fmt.Fprintf(b, "  %-24s %12.4f %12.4f %s\n", "sound speed a", up.SoundSpeed, down.SoundSpeed, "m/s")
	fmt.Fprintf(b, "  %-24s %12.4f %12.4f %s\n", "velocity u", up.Velocity, down.Velocity, "m/s")
	fmt.Fprintf(b, "  %-24s %12.6f %12.6f %s\n", "density rho", up.Density, down.Density, "kg/m^3")
	fmt.Fprintf(b, "  %-24s %12.4f %12.4f %s\n", "stagnation pressure p0", up.StagnationPressure, down.StagnationPressure, "Pa")
	fmt.Fprintf(b, "  %-24s %12.4f %12.4f %s\n", "stagnation temperature T0", up.StagnationTemperature, down.StagnationTemperature, "K")
	fmt.Fprintf(b, "  %-24s %12.6f %12.6f %s\n", "stagnation density rho0", up.StagnationDensity, down.StagnationDensity, "kg/m^3")
	fmt.Fprintf(b, "  %-24s %12.4f %12.4f %s\n", "mass flux rho*u", up.MassFlux(), down.MassFlux(), "kg/(m^2 s)")
	fmt.Fprintf(b, "  %-24s %12.4f %12.4f %s\n", "dynamic pressure q", flow.DynamicPressure(up), flow.DynamicPressure(down), "Pa")
}
