package spray

import (
	"fmt"

	"atom-smd/internal/fluid"
)

// LegacyInput is an older JSON shape kept for compatibility. Some downstream
// pipelines still emit "pressure" and "orifice" keys in SI.
type LegacyInput struct {
	Liquid struct {
		Name  string `json:"name,omitempty"`
		Rho   float64 `json:"rho,omitempty"`
		Mu    float64 `json:"mu,omitempty"`
		Sigma float64 `json:"sigma,omitempty"`
	} `json:"liquid"`
	Pressure float64 `json:"pressure"`
	Orifice  float64 `json:"orifice"`
}

// ToInput maps a legacy record onto the current Input in SI.
func (l LegacyInput) ToInput() (Input, error) {
	in, err := (InputFile{
		Diameter:     l.Orifice,
		PressureDrop: l.Pressure,
		Unit:         "SI",
	}).ToInput()
	if err != nil {
		return Input{}, fmt.Errorf("legacy: %w", err)
	}
	if l.Liquid.Name != "" {
		liq, ok := fluid.Lookup(l.Liquid.Name)
		if !ok {
			return Input{}, fmt.Errorf("legacy: unknown liquid %q", l.Liquid.Name)
		}
		in.Liquid = liq
	}
	return in, nil
}
