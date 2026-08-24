package spray

import (
	"encoding/json"
	"fmt"
	"os"
)

// ExportRow is one serializable result row.
type ExportRow struct {
	Liquid       string  `json:"liquid"`
	DiameterM    float64 `json:"diameter_m"`
	PressureDropPa float64 `json:"pressure_drop_pa"`
	D32M         float64 `json:"d32_m"`
	D32UM        float64 `json:"d32_um"`
	Weber        float64 `json:"weber"`
	Ohnesorge    float64 `json:"ohnesorge"`
	Velocity     float64 `json:"velocity_m_s"`
	Regime       string  `json:"regime"`
}

// ToRow converts a Result to an ExportRow.
func ToRow(r Result) ExportRow {
	k := r.Kernel
	return ExportRow{
		Liquid:        r.Input.Liquid.Name,
		DiameterM:     k.Diameter,
		PressureDropPa: k.PressureDrop,
		D32M:          k.D32,
		D32UM:         k.D32 * 1e6,
		Weber:         k.Weber,
		Ohnesorge:     k.Ohnesorge,
		Velocity:      k.Velocity,
		Regime:        r.Regime.String(),
	}
}

// WriteJSON writes a batch of results as a JSON array to the given path.
func WriteJSON(path string, results []Result) error {
	rows := make([]ExportRow, 0, len(results))
	for _, r := range results {
		rows = append(rows, ToRow(r))
	}
	data, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling rows: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

// Summarize returns a one-line CSV-like header plus one row per result.
func Summarize(results []Result) string {
	out := "liquid,diameter_m,dp_pa,d32_um,weber,ohnesorge,velocity,regime\n"
	for _, r := range results {
		k := r.Kernel
		out += fmt.Sprintf("%s,%.6g,%.6g,%.4f,%.4g,%.4g,%.4f,%s\n",
			r.Input.Liquid.Name, k.Diameter, k.PressureDrop, k.D32*1e6,
			k.Weber, k.Ohnesorge, k.Velocity, r.Regime)
	}
	return out
}
