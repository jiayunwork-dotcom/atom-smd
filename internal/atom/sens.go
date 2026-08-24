package atom

import "math"

// Sensitivity holds the relative change of D32 per relative change of one
// parameter, evaluated at a reference point. Because D32 is a power-law in the
// primitives, the sensitivity is constant and equals the exponent of that
// parameter.
type Sensitivity struct {
	// WrtPressureDrop is d ln D32 / d ln dp = -0.4 * 0.5 = -0.2.
	WrtPressureDrop float64
	// WrtDiameter is d ln D32 / d ln d = 1 - 0.4 = 0.6 (before the weak Oh
	// correction).
	WrtDiameter float64
	// WrtSurfaceTension is d ln D32 / d ln sigma = 0.4.
	WrtSurfaceTension float64
}

// AnalyticSensitivity returns the exponents from the closed form, ignoring the
// small Ohnesorge correction (valid for low-viscosity liquids like water).
func AnalyticSensitivity() Sensitivity {
	return Sensitivity{
		WrtPressureDrop: -0.2,
		WrtDiameter:     0.6,
		WrtSurfaceTension: 0.4,
	}
}

// NumericalSensitivity estimates the partial log-derivative by finite
// differences around a reference input for a chosen parameter. It is used as a
// cross-check against the analytic exponents and to expose the viscosity
// contribution through the Ohnesorge term.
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
	// central difference of ln(D32) over 2*rel change of ln(param).
	if base <= 0 || hiD <= 0 || loD <= 0 {
		return 0, nil
	}
	return (math.Log(hiD) - math.Log(loD)) / (2 * rel), nil
}

// SensKey selects the parameter for a sensitivity estimate.
type SensKey int

const (
	// SensPressureDrop differentiates wrt pressure drop.
	SensPressureDrop SensKey = iota
	// SensDiameter differentiates wrt orifice diameter.
	SensDiameter
	// SensSurfaceTension differentiates wrt surface tension.
	SensSurfaceTension
	// SensViscosity differentiates wrt viscosity.
	SensViscosity
)
