package atom

import (
	"fmt"

	"atom-smd/internal/fluid"
)

// Boundary enumerates the four parameters the spec calls out for validation.
type Boundary int

const (
	// BoundaryPressureDrop is the pressure drop axis.
	BoundaryPressureDrop Boundary = iota
	// BoundaryDiameter is the orifice diameter axis.
	BoundaryDiameter
	// BoundaryDensity is the density axis.
	BoundaryDensity
	// BoundarySurfaceTension is the surface tension axis.
	BoundarySurfaceTension
)

// String labels the boundary.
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

// CheckNonPositive returns an error describing which of the four spec
// parameters is non-positive. It centralizes the "error" contract so the CLI
// message matches the first-round spec wording (delta-p zero, negative
// diameter, zero surface tension, etc.).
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

// ValidateInput runs the full liquid validation plus the boundary checks and
// returns the first error found.
func ValidateInput(in Input) error {
	if err := in.Liquid.Validate(); err != nil {
		return err
	}
	if err := fluid.ValidatePressureDrop(in.PressureDrop); err != nil {
		return err
	}
	return fluid.ValidateOrifice(in.Diameter)
}
