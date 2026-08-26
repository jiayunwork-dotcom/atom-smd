package atom

import "math"

type Sensitivity struct {
	WrtPressureDrop   float64
	WrtDiameter       float64
	WrtSurfaceTension float64
}

func AnalyticSensitivity() Sensitivity {
	return Sensitivity{
		WrtPressureDrop:   -0.2,
		WrtDiameter:       0.6,
		WrtSurfaceTension: 0.4,
	}
}

func NumericalSensitivity(in Input, key SensKey, rel float64) (float64, error) {
	base, err := D32(in.Liquid.Density, in.Liquid.Viscosity, in.Liquid.SurfaceTension, in.PressureDrop, in.Diameter)
	if err != nil {
		return 0, err
	}
	hi := in
	lo := in
	switch key {
	case SensPressureDrop:
		hi.PressureDrop *= 1 + rel
		lo.PressureDrop *= 1 - rel
	case SensDiameter:
		hi.Diameter *= 1 + rel
		lo.Diameter *= 1 - rel
	case SensSurfaceTension:
		hi.Liquid.SurfaceTension *= 1 + rel
		lo.Liquid.SurfaceTension *= 1 - rel
	case SensViscosity:
		hi.Liquid.Viscosity *= 1 + rel
		lo.Liquid.Viscosity *= 1 - rel
	}
	hiD, err := D32(hi.Liquid.Density, hi.Liquid.Viscosity, hi.Liquid.SurfaceTension, hi.PressureDrop, hi.Diameter)
	if err != nil {
		return 0, err
	}
	loD, err := D32(lo.Liquid.Density, lo.Liquid.Viscosity, lo.Liquid.SurfaceTension, lo.PressureDrop, lo.Diameter)
	if err != nil {
		return 0, err
	}
	if base <= 0 || hiD <= 0 || loD <= 0 {
		return 0, nil
	}
	return (math.Log(hiD) - math.Log(loD)) / (2 * rel), nil
}

type SensKey int

const (
	SensPressureDrop SensKey = iota
	SensDiameter
	SensSurfaceTension
	SensViscosity
)
