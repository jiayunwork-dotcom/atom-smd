package atom

import "atom-smd/internal/fluid"

// ScaledInput returns a copy of in with one liquid property multiplied by a
// factor. It is a building block for the cross-rule families and avoids
// mutating caller state.
func ScaledInput(in Input, key fluid.PropertyKey, factor float64) Input {
	out := in
	out.Liquid = in.Liquid.Clone()
	out.Liquid.Scale(key, factor)
	return out
}

// ScaledPressureDrop returns a copy of in with the pressure drop multiplied.
func ScaledPressureDrop(in Input, factor float64) Input {
	out := in
	out.PressureDrop = in.PressureDrop * factor
	return out
}

// ScaledDiameter returns a copy of in with the orifice diameter multiplied.
func ScaledDiameter(in Input, factor float64) Input {
	out := in
	out.Diameter = in.Diameter * factor
	return out
}

// Family is a sequence of inputs derived from a base by scaling one axis.
type Family struct {
	Base   Input
	Key    ScaleAxis
	Factor []float64
}

// ScaleAxis selects which axis the family varies.
type ScaleAxis int

const (
	// AxisPressureDrop scales the pressure drop.
	AxisPressureDrop ScaleAxis = iota
	// AxisDiameter scales the orifice diameter.
	AxisDiameter
	// AxisSurfaceTension scales the surface tension.
	AxisSurfaceTension
	// AxisViscosity scales the viscosity.
	AxisViscosity
	// AxisDensity scales the density.
	AxisDensity
)

// Member returns the i-th member of the family. It panics on out-of-range i so
// it is safe only for pre-validated indices.
func (f Family) Member(i int) Input {
	if i < 0 || i >= len(f.Factor) {
		panic("family index out of range")
	}
	k := f.Factor[i]
	switch f.Key {
	case AxisPressureDrop:
		return ScaledPressureDrop(f.Base, k)
	case AxisDiameter:
		return ScaledDiameter(f.Base, k)
	case AxisSurfaceTension:
		return ScaledInput(f.Base, fluid.KeySurfaceTension, k)
	case AxisViscosity:
		return ScaledInput(f.Base, fluid.KeyViscosity, k)
	case AxisDensity:
		return ScaledInput(f.Base, fluid.KeyDensity, k)
	default:
		return f.Base
	}
}

// Series evaluates D32 across the family, returning the diameters in the same
// order as Factor. It returns an error if any member is invalid.
func (f Family) Series() ([]float64, error) {
	out := make([]float64, 0, len(f.Factor))
	for i := range f.Factor {
		m := f.Member(i)
		r, err := Solve(m)
		if err != nil {
			return nil, err
		}
		out = append(out, r.D32)
	}
	return out, nil
}
