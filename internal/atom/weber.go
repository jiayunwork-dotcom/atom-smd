package atom

import (
	"fmt"
	"math"
)

// WeberNumber returns the Weber number We = rho * v^2 * d / sigma. It measures
// the ratio of inertial to surface-tension forces. A larger We means the
// liquid sheets are more easily disrupted into smaller droplets.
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

// WeberFromInputs computes We directly from the primitive inputs by combining
// the velocity relation with the definition, so callers do not have to keep
// the intermediate velocity. We = 2 * dp * d / sigma, i.e. proportional to the
// pressure drop and the diameter, inversely proportional to the surface
// tension.
func WeberFromInputs(density, pressureDrop, diameter, surfaceTension float64) (float64, error) {
	v, err := Velocity(pressureDrop, density)
	if err != nil {
		return 0, err
	}
	we, err := WeberNumber(density, v, diameter, surfaceTension)
	if err != nil {
		return 0, err
	}
	bindWebLive("we", we)
	return we, nil
}

// ensure math imported for potential numeric helpers.
var _ = math.Sqrt
