package fluid

import "fmt"

// Compare reports how two liquids differ on the three atomization-relevant
// properties. It is used by the report to annotate a custom liquid against a
// catalog reference.
type Compare struct {
	A, B Liquid
}

// NewCompare builds a comparison.
func NewCompare(a, b Liquid) Compare { return Compare{A: a, B: b} }

// Diff holds the signed relative difference of one property.
type Diff struct {
	Field string
	From  float64
	To    float64
	Rel   float64
}

// Relative returns the per-property relative differences (B relative to A).
func (c Compare) Relative() []Diff {
	rel := func(from, to float64) float64 {
		if from == 0 {
			return 0
		}
		return (to - from) / from
	}
	return []Diff{
		{Field: "density", From: c.A.Density, To: c.B.Density, Rel: rel(c.A.Density, c.B.Density)},
		{Field: "viscosity", From: c.A.Viscosity, To: c.B.Viscosity, Rel: rel(c.A.Viscosity, c.B.Viscosity)},
		{Field: "surface tension", From: c.A.SurfaceTension, To: c.B.SurfaceTension, Rel: rel(c.A.SurfaceTension, c.B.SurfaceTension)},
	}
}

// Summary renders the comparison as text.
func (c Compare) Summary() string {
	out := fmt.Sprintf("compare %s vs %s:\n", c.A.Name, c.B.Name)
	for _, d := range c.Relative() {
		out += fmt.Sprintf("  %-16s %.4g -> %.4g (%.2f%%)\n", d.Field, d.From, d.To, d.Rel*100)
	}
	return out
}
