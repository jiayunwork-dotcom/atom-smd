package spray

import (
	"encoding/json"
	"fmt"
	"os"

	"atom-smd/internal/atom"
	"atom-smd/internal/fluid"
)

type InputFile struct {
	Liquid struct {
		Name  string  `json:"name,omitempty"`
		Rho   float64 `json:"rho,omitempty"`
		Mu    float64 `json:"mu,omitempty"`
		Sigma float64 `json:"sigma,omitempty"`
	} `json:"liquid"`
	Diameter     float64 `json:"diameter"`
	PressureDrop float64 `json:"pressure_drop"`
	Unit         string  `json:"unit,omitempty"`
	Cd           float64 `json:"cd,omitempty"`
}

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

	if f.Cd != 0 {
		if err := atom.ValidateCd(f.Cd); err != nil {
			return Input{}, err
		}
	}
	return Input{Liquid: liq, PressureDrop: dp, Diameter: diameter, Cd: f.Cd}, nil
}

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
