package atom

import (
	"atom-smd/internal/fluid"
)

// Input bundles every primitive the kernel needs.
type Input struct {
	Liquid        fluid.Liquid
	PressureDrop  float64 // Pa
	Diameter      float64 // m
}

// Result carries the four quantities printed by the CLI: the Sauter mean
// diameter, the Weber number, the Ohnesorge number and the exit velocity.
type Result struct {
	D32           float64
	Weber         float64
	Ohnesorge     float64
	Velocity      float64
	Diameter      float64
	PressureDrop  float64
	Coefficients  Coefficients
}

// Solve runs the full kernel for one input and returns the result. It performs
// all validity checks and returns a descriptive error on any non-positive
// primitive.
func Solve(in Input) (Result, error) {
	if err := in.Liquid.Validate(); err != nil {
		return Result{}, err
	}
	if err := fluid.ValidatePressureDrop(in.PressureDrop); err != nil {
		return Result{}, err
	}
	if err := fluid.ValidateOrifice(in.Diameter); err != nil {
		return Result{}, err
	}

	v, err := Velocity(in.PressureDrop, in.Liquid.Density)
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

	return Result{
		D32:          ratio * in.Diameter,
		Weber:        we,
		Ohnesorge:    oh,
		Velocity:     v,
		Diameter:     in.Diameter,
		PressureDrop: in.PressureDrop,
		Coefficients: c,
	}, nil
}
