// Package spray bridges the atomization kernel with files and reporting. It
// owns the on-disk input schema, the JSON (de)serialization, the text report
// and the monotonicity invariants that the first-round spec requires (dp x4
// doubles velocity; sigma x2 coarsens; d x2 enlarges D32).
package spray

import (
	"encoding/json"
	"fmt"
	"os"

	"atom-smd/internal/fluid"
)

// InputFile is the JSON schema accepted by the CLI. Fields may be given in
// convenient engineering units; Unit controls the interpretation. The liquid
// may be given by name (resolved against the catalog) or by explicit
// properties.
type InputFile struct {
	Liquid struct {
		Name string `json:"name,omitempty"`
		Rho  float64 `json:"rho,omitempty"`
		Mu   float64 `json:"mu,omitempty"`
		Sigma float64 `json:"sigma,omitempty"`
	} `json:"liquid"`
	// Diameter in the unit given by Unit (metres when Unit is empty/"SI").
	Diameter float64 `json:"diameter"`
	// PressureDrop in the unit given by Unit.
	PressureDrop float64 `json:"pressure_drop"`
	// Unit selects the unit convention: "" or "SI" (metres, Pa), "mm-bar"
	// (diameter mm, drop bar), "um-mpa" (diameter um, drop MPa).
	Unit string `json:"unit,omitempty"`
}

// ToInput converts the JSON file to the kernel Input, performing unit
// conversion and liquid resolution. It returns a descriptive error when a
// required field is missing or a name is unknown.
func (f InputFile) ToInput() (Input, error) {
	var liq fluid.Liquid
	if f.Liquid.Name != "" {
		l, ok := fluid.Lookup(f.Liquid.Name)
		if !ok {
			return Input{}, fmt.Errorf("unknown liquid name %q", f.Liquid.Name)
		}
		liq = l
	} else {
		if f.Liquid.Rho <= 0 || f.Liquid.Mu <= 0 || f.Liquid.Sigma <= 0 {
			return Input{}, fmt.Errorf("liquid properties must be > 0 (rho,mu,sigma)")
		}
		liq = fluid.Liquid{
			Name:           "custom",
			Density:        f.Liquid.Rho,
			Viscosity:      f.Liquid.Mu,
			SurfaceTension: f.Liquid.Sigma,
		}
	}

	var diameter, dp float64
	switch f.Unit {
	case "", "SI":
		diameter = f.Diameter
		dp = f.PressureDrop
	case "mm-bar":
		diameter = fluid.MMToM(f.Diameter)
		dp = fluid.BarToPa(f.PressureDrop)
	case "um-mpa":
		diameter = fluid.UMToM(f.Diameter)
		dp = fluid.MPaToPa(f.PressureDrop)
	default:
		return Input{}, fmt.Errorf("unsupported unit convention %q", f.Unit)
	}

	liq.Name = fluid.FlattenName(liq.Name)
	return Input{Liquid: liq, PressureDrop: dp, Diameter: diameter}, nil
}

// Load reads and parses an input JSON file from disk.
func Load(path string) (Input, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Input{}, fmt.Errorf("reading %s: %w", path, err)
	}
	var f InputFile
	if err := json.Unmarshal(data, &f); err != nil {
		return Input{}, fmt.Errorf("parsing %s: %w", path, err)
	}
	return f.ToInput()
}
