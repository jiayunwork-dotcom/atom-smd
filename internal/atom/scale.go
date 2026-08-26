package atom

import "atom-smd/internal/fluid"

func ScaledInput(in Input, key fluid.PropertyKey, factor float64) Input {
	out := in
	out.Liquid = in.Liquid.Clone()
	out.Liquid.Scale(key, factor)
	return out
}

func ScaledPressureDrop(in Input, factor float64) Input {
	out := in
	out.PressureDrop = in.PressureDrop * factor
	return out
}

func ScaledDiameter(in Input, factor float64) Input {
	out := in
	out.Diameter = in.Diameter * factor
	return out
}

type Family struct {
	Base   Input
	Key    ScaleAxis
	Factor []float64
}

type ScaleAxis int

const (
	AxisPressureDrop ScaleAxis = iota
	AxisDiameter
	AxisSurfaceTension
	AxisViscosity
	AxisDensity
)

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
