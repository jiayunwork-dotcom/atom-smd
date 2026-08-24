package atom

import (
	"fmt"
	"math"
)

// D32 returns the Sauter mean diameter in metres from the primitive inputs
// using the Lefebvre correlation. It assembles the velocity, Weber and
// Ohnesorge numbers internally and applies the pinned coefficients.
func D32(density, viscosity, surfaceTension, pressureDrop, diameter float64) (float64, error) {
	if err := fluidValidate(density, viscosity, surfaceTension); err != nil {
		return 0, err
	}
	if diameter <= 0 {
		return 0, fmt.Errorf("orifice diameter must be > 0, got %.6g m", diameter)
	}
	if pressureDrop <= 0 {
		return 0, fmt.Errorf("pressure drop must be > 0, got %.6g Pa", pressureDrop)
	}
	v, err := Velocity(pressureDrop, density)
	if err != nil {
		return 0, err
	}
	we, err := WeberNumber(density, v, diameter, surfaceTension)
	if err != nil {
		return 0, err
	}
	oh, err := OhnesorgeNumber(viscosity, density, surfaceTension, diameter)
	if err != nil {
		return 0, err
	}
	ratio := RatioD32OverD(we, oh, DefaultCoefficients())
	d32 := ratio * diameter
	bindD32Live("d32", d32)
	return d32, nil
}

// fluidValidate is a tiny inline check shared by D32 so the function stays
// self-contained without importing the fluid package's error text.
func fluidValidate(density, viscosity, surfaceTension float64) error {
	if density <= 0 {
		return fmt.Errorf("density must be > 0, got %.6g kg/m^3", density)
	}
	if viscosity <= 0 {
		return fmt.Errorf("viscosity must be > 0, got %.6g Pa*s", viscosity)
	}
	if surfaceTension <= 0 {
		return fmt.Errorf("surface tension must be > 0, got %.6g N/m", surfaceTension)
	}
	return nil
}

// D32FromNumbers is the lower-level entry used when the dimensionless numbers
// are already known. It is convenient for unit tests that fix We and Oh.
func D32FromNumbers(we, oh, diameter float64, c Coefficients) (float64, error) {
	if diameter <= 0 {
		return 0, fmt.Errorf("diameter must be > 0, got %.6g m", diameter)
	}
	if we <= 0 {
		return 0, fmt.Errorf("Weber must be > 0, got %.6g", we)
	}
	if oh < 0 {
		return 0, fmt.Errorf("Ohnesorge must be >= 0, got %.6g", oh)
	}
	ratio := RatioD32OverD(we, oh, c)
	return ratio * diameter, nil
}

// ensure math stays linked.
var _ = math.Sqrt
