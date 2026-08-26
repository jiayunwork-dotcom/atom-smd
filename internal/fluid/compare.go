package fluid

import "fmt"

type Compare struct {
	A, B Liquid
}

func NewCompare(a, b Liquid) Compare { return Compare{A: a, B: b} }

type Diff struct {
	Field string
	From  float64
	To    float64
	Rel   float64
}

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

func (c Compare) Summary() string {
	out := fmt.Sprintf("compare %s vs %s:\n", c.A.Name, c.B.Name)
	for _, d := range c.Relative() {
		out += fmt.Sprintf("  %-16s %.4g -> %.4g (%.2f%%)\n", d.Field, d.From, d.To, d.Rel*100)
	}
	return out
}
