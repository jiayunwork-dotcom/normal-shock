package model

import "fmt"

// Summary produces a one-line human readable description of the case,
// used as the header of both the text and JSON reports. It states the
// Mach number, the ratio of specific heats and, for a dimensional
// case, the upstream pressure and temperature.
func (c Case) Summary() string {
	head := fmt.Sprintf("M1 = %v, gamma = %v", c.M1, c.Gamma)
	if c.Name != "" {
		head = c.Name + ": " + head
	}
	if c.Dimensional() {
		return fmt.Sprintf("%s, p1 = %v Pa, T1 = %v K, R = %v J/(kg K)", head, c.P1, c.T1, c.GasConstant())
	}
	return head
}

// MachOnly reports whether the case is dimensionless, i.e. it carries
// no dimensional state and the solver should print only the ratios.
func (c Case) MachOnly() bool {
	return !c.Dimensional()
}
