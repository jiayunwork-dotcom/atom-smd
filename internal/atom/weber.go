package atom

import (
	"fmt"
	"math"
)

func WeberNumber(density, velocity, diameter, surfaceTension float64) (float64, error) {
	if surfaceTension <= 0 {
		return 0, fmt.Errorf("surface tension must be > 0 for Weber, got %.6g N/m", surfaceTension)
	}
	if diameter <= 0 {
		return 0, fmt.Errorf("diameter must be > 0 for Weber, got %.6g m", diameter)
	}
	if density <= 0 {
		return 0, fmt.Errorf("density must be > 0 for Weber, got %.6g kg/m^3", density)
	}
	return density * velocity * velocity * diameter / surfaceTension, nil
}

func WeberFromInputs(density, pressureDrop, diameter, surfaceTension float64) (float64, error) {
	v, err := Velocity(pressureDrop, density)
	if err != nil {
		return 0, err
	}
	return WeberNumber(density, v, diameter, surfaceTension)
}

var _ = math.Sqrt
