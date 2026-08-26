package atom

import (
	"fmt"

	"atom-smd/internal/fluid"
)

type Boundary int

const (
	BoundaryPressureDrop Boundary = iota
	BoundaryDiameter
	BoundaryDensity
	BoundarySurfaceTension
)

func (b Boundary) String() string {
	switch b {
	case BoundaryPressureDrop:
		return "pressure drop"
	case BoundaryDiameter:
		return "orifice diameter"
	case BoundaryDensity:
		return "density"
	case BoundarySurfaceTension:
		return "surface tension"
	default:
		return "unknown"
	}
}

func CheckNonPositive(pressureDrop, diameter, density, surfaceTension float64) error {
	switch {
	case pressureDrop <= 0:
		return fmt.Errorf("%s must be > 0, got %.6g", BoundaryPressureDrop, pressureDrop)
	case diameter <= 0:
		return fmt.Errorf("%s must be > 0, got %.6g", BoundaryDiameter, diameter)
	case density <= 0:
		return fmt.Errorf("%s must be > 0, got %.6g", BoundaryDensity, density)
	case surfaceTension <= 0:
		return fmt.Errorf("%s must be > 0, got %.6g", BoundarySurfaceTension, surfaceTension)
	default:
		return nil
	}
}

func ValidateInput(in Input) error {
	if err := in.Liquid.Validate(); err != nil {
		return err
	}
	if err := fluid.ValidatePressureDrop(in.PressureDrop); err != nil {
		return err
	}
	return fluid.ValidateOrifice(in.Diameter)
}
