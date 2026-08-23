package cli

import (
	"encoding/json"
	"fmt"
)

// jsonOutput is the JSON shape of the jump report. It mirrors the text
// report: a dimensionless section always present, plus a dimensional
// section when the case carries a static state.
type jsonOutput struct {
	Name                  string     `json:"name,omitempty"`
	M1                    float64    `json:"M1"`
	Gamma                 float64    `json:"gamma"`
	R                     float64    `json:"R"`
	M2                    float64    `json:"M2"`
	DensityRatio          float64    `json:"rho2_over_rho1"`
	PressureRatio         float64    `json:"p2_over_p1"`
	TemperatureRatio      float64    `json:"T2_over_T1"`
	TotalPressureRatio    float64    `json:"p02_over_p01"`
	TotalTemperatureRatio float64    `json:"T02_over_T01"`
	EntropyRise           float64    `json:"entropy_rise_over_R"`
	State                 *jsonState `json:"state,omitempty"`
}

// jsonState carries the dimensional values on both sides of the shock.
type jsonState struct {
	P1   float64 `json:"p1_Pa"`
	T1   float64 `json:"T1_K"`
	P2   float64 `json:"p2_Pa"`
	T2   float64 `json:"T2_K"`
	A1   float64 `json:"a1_m_per_s"`
	A2   float64 `json:"a2_m_per_s"`
	U1   float64 `json:"u1_m_per_s"`
	U2   float64 `json:"u2_m_per_s"`
	Rho1 float64 `json:"rho1_kg_per_m3"`
	Rho2 float64 `json:"rho2_kg_per_m3"`
	P01  float64 `json:"p01_Pa"`
	P02  float64 `json:"p02_Pa"`
	T01  float64 `json:"T01_K"`
	T02  float64 `json:"T02_K"`
	Mu1  float64 `json:"mu1_kg_per_m2_s"`
	Mu2  float64 `json:"mu2_kg_per_m2_s"`
}

// RenderJSON serialises the report as indented JSON followed by a
// newline, suitable for piping into jq.
func RenderJSON(r Report) string {
	out := jsonOutput{
		Name:                  r.Case.Name,
		M1:                    r.Result.M1,
		Gamma:                 r.Result.Gamma,
		R:                     r.Result.R,
		M2:                    r.Result.Ratios.M2,
		DensityRatio:          r.Result.Ratios.DensityRatio,
		PressureRatio:         r.Result.Ratios.PressureRatio,
		TemperatureRatio:      r.Result.Ratios.TemperatureRatio,
		TotalPressureRatio:    r.Result.TotalPressureRatio,
		TotalTemperatureRatio: r.Result.TotalTemperatureRatio,
		EntropyRise:           r.Result.EntropyRise,
	}
	if r.Result.HasState {
		out.State = &jsonState{
			P1:   r.Result.Upstream.Pressure,
			T1:   r.Result.Upstream.Temperature,
			P2:   r.Result.Downstream.Pressure,
			T2:   r.Result.Downstream.Temperature,
			A1:   r.Result.Upstream.SoundSpeed,
			A2:   r.Result.Downstream.SoundSpeed,
			U1:   r.Result.Upstream.Velocity,
			U2:   r.Result.Downstream.Velocity,
			Rho1: r.Result.Upstream.Density,
			Rho2: r.Result.Downstream.Density,
			P01:  r.Result.Upstream.StagnationPressure,
			P02:  r.Result.Downstream.StagnationPressure,
			T01:  r.Result.Upstream.StagnationTemperature,
			T02:  r.Result.Downstream.StagnationTemperature,
			Mu1:  r.Result.Upstream.MassFlux(),
			Mu2:  r.Result.Downstream.MassFlux(),
		}
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return fmt.Sprintf("json error: %v\n", err)
	}
	return string(data) + "\n"
}
