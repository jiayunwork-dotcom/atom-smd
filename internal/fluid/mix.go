package fluid

import "fmt"

type Mixture struct {
	A        Liquid
	B        Liquid
	Fraction float64
}

func NewMixture(a, b Liquid, fraction float64) Mixture {
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	return Mixture{A: a, B: b, Fraction: fraction}
}

func (m Mixture) Blend() (Liquid, error) {
	if err := m.A.Validate(); err != nil {
		return Liquid{}, fmt.Errorf("component A: %w", err)
	}
	if err := m.B.Validate(); err != nil {
		return Liquid{}, fmt.Errorf("component B: %w", err)
	}
	f := m.Fraction
	g := 1 - f
	name := fmt.Sprintf("mix(%.0f%%%s)", f*100, m.B.Name)
	return Liquid{
		Name:           name,
		Density:        g*m.A.Density + f*m.B.Density,
		Viscosity:      g*m.A.Viscosity + f*m.B.Viscosity,
		SurfaceTension: g*m.A.SurfaceTension + f*m.B.SurfaceTension,
	}, nil
}

func (m Mixture) FractionForDensity(target float64) (float64, error) {
	denom := m.B.Density - m.A.Density
	if denom == 0 {
		return 0, fmt.Errorf("components have equal density, no unique fraction")
	}
	f := (target - m.A.Density) / denom
	if f < 0 || f > 1 {
		return f, fmt.Errorf("target density %.6g outside blendable range", target)
	}
	return f, nil
}
