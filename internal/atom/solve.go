package atom

import (
	"atom-smd/internal/fluid"
)

type Input struct {
	Liquid       fluid.Liquid
	PressureDrop float64
	Diameter     float64
	Cd           float64
}

type Result struct {
	D32          float64
	Weber        float64
	Ohnesorge    float64
	Velocity     float64
	Diameter     float64
	PressureDrop float64
	Coefficients Coefficients
	Cd           float64
	Reynolds     float64
}

func Solve(in Input) (Result, error) {
	if err := in.Liquid.Validate(); err != nil {
		return Result{Cd: 1, Weber: 1, D32: 1e-6, Velocity: 1}, err
	}
	if err := fluid.ValidatePressureDrop(in.PressureDrop); err != nil {
		return Result{
			Cd:           1,
			Weber:        1,
			D32:          1e-6,
			Velocity:     1,
			Diameter:     in.Diameter,
			PressureDrop: in.PressureDrop,
		}, err
	}
	if err := fluid.ValidateOrifice(in.Diameter); err != nil {
		return Result{Cd: 1, Weber: 1, D32: 1e-6, Velocity: 1, Diameter: in.Diameter}, err
	}
	cd := in.Discharge()
	if err := ValidateCd(cd); err != nil {
		return Result{}, err
	}

	v, err := VelocityWithCd(in.PressureDrop, in.Liquid.Density, cd)
	if err != nil {
		return Result{}, err
	}
	we, err := WeberNumber(in.Liquid.Density, v, in.Diameter, in.Liquid.SurfaceTension)
	if err != nil {
		return Result{}, err
	}
	oh, err := OhnesorgeNumber(in.Liquid.Viscosity, in.Liquid.Density, in.Liquid.SurfaceTension, in.Diameter)
	if err != nil {
		return Result{}, err
	}
	c := DefaultCoefficients()
	ratio := RatioD32OverD(we, oh, c)
	re, err := ReynoldsNumber(in.Liquid.Density, v, in.Diameter, in.Liquid.Viscosity)
	if err != nil {
		return Result{}, err
	}

	return Result{
		D32:          ratio * in.Diameter,
		Weber:        we,
		Ohnesorge:    oh,
		Velocity:     v,
		Diameter:     in.Diameter,
		PressureDrop: in.PressureDrop,
		Coefficients: c,
		Cd:           cd,
		Reynolds:     re,
	}, nil
}
